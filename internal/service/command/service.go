package command

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/pkg/errors"
	"device-maintenance-server/internal/repository"
)

type Service struct {
	repo        repository.CommandRepository
	logger      *logrus.Logger
	queue       *CommandQueue
	workerPool  *WorkerPool
	eventBus    EventBus
}

type CommandQueue struct {
	commands    chan *domain.Command
	maxSize     int
	logger      *logrus.Logger
}

type WorkerPool struct {
	workers     []*Worker
	queue       *CommandQueue
	repo        repository.CommandRepository
	logger      *logrus.Logger
	quit        chan struct{}
	wg          sync.WaitGroup
}

type Worker struct {
	id          int
	queue       *CommandQueue
	repo        repository.CommandRepository
	logger      *logrus.Logger
	quit        chan struct{}
}

type EventBus interface {
	Publish(ctx context.Context, event string, data interface{}) error
}

func NewService(
	repo repository.CommandRepository,
	logger *logrus.Logger,
	workerCount int,
	queueSize int,
	eventBus EventBus,
) *Service {
	queue := NewCommandQueue(queueSize, logger)
	workerPool := NewWorkerPool(workerCount, queue, repo, logger)

	return &Service{
		repo:       repo,
		logger:     logger,
		queue:      queue,
		workerPool: workerPool,
		eventBus:   eventBus,
	}
}

func NewCommandQueue(maxSize int, logger *logrus.Logger) *CommandQueue {
	return &CommandQueue{
		commands: make(chan *domain.Command, maxSize),
		maxSize:  maxSize,
		logger:   logger,
	}
}

func NewWorkerPool(workerCount int, queue *CommandQueue, repo repository.CommandRepository, logger *logrus.Logger) *WorkerPool {
	pool := &WorkerPool{
		workers: make([]*Worker, workerCount),
		queue:   queue,
		repo:    repo,
		logger:  logger,
		quit:    make(chan struct{}),
	}

	// Start workers
	for i := 0; i < workerCount; i++ {
		pool.workers[i] = NewWorker(i+1, queue, repo, logger, pool.quit)
		go pool.workers[i].Start()
	}

	return pool
}

func NewWorker(id int, queue *CommandQueue, repo repository.CommandRepository, logger *logrus.Logger, quit chan struct{}) *Worker {
	return &Worker{
		id:     id,
		queue:  queue,
		repo:   repo,
		logger: logger,
		quit:   quit,
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.logger.Info("Starting command execution service")
	return nil
}

func (s *Service) Stop() {
	s.logger.Info("Stopping command execution service")
	s.workerPool.Stop()
}

func (s *Service) ExecuteCommand(ctx context.Context, req *domain.ExecuteCommandRequest) (*domain.CommandResult, error) {
	// Create command record
	command := &domain.Command{
		ID:       uuid.New().String(),
		DeviceID: req.DeviceID,
		Command:  req.Command,
		Type:     req.Type,
		Status:   "pending",
		Timeout:  req.Timeout,
		Priority: req.Priority,
	}

	if err := s.repo.Create(ctx, command); err != nil {
		return nil, errors.Wrap(err, "failed to create command record")
	}

	// Add command to queue
	if err := s.queue.Enqueue(command); err != nil {
		// Update command status to failed
		s.repo.UpdateStatus(ctx, command.ID, "failed")
		return nil, errors.Wrap(err, "failed to enqueue command")
	}

	// Publish command queued event
	s.eventBus.Publish(ctx, "command.queued", map[string]interface{}{
		"command_id": command.ID,
		"device_id":  req.DeviceID,
		"command":    req.Command,
		"priority":   req.Priority,
	})

	s.logger.WithFields(logrus.Fields{
		"command_id": command.ID,
		"device_id":  req.DeviceID,
		"command":    req.Command,
	}).Info("Command queued for execution")

	return &domain.CommandResult{
		ID:        command.ID,
		DeviceID:  req.DeviceID,
		Command:   req.Command,
		Status:    "pending",
		Timestamp: time.Now(),
	}, nil
}

func (s *Service) GetCommand(ctx context.Context, id string) (*domain.Command, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListCommands(ctx context.Context, filter repository.CommandFilter) ([]*domain.Command, int64, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) CancelCommand(ctx context.Context, id string) error {
	// Get command to check if it can be cancelled
	command, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errors.Wrap(err, "failed to get command")
	}

	if command.Status == "completed" || command.Status == "failed" {
		return errors.New("command cannot be cancelled")
	}

	// Update command status to cancelled
	if err := s.repo.UpdateStatus(ctx, id, "cancelled"); err != nil {
		return errors.Wrap(err, "failed to cancel command")
	}

	// Publish command cancelled event
	s.eventBus.Publish(ctx, "command.cancelled", map[string]interface{}{
		"command_id": command.ID,
		"device_id":  command.DeviceID,
		"command":    command.Command,
	})

	s.logger.WithField("command_id", id).Info("Command cancelled")
	return nil
}

func (s *Service) GetCommandHistory(ctx context.Context, deviceID string, limit int) ([]*domain.Command, error) {
	return s.repo.GetCommandHistory(ctx, deviceID, limit)
}

func (s *Service) GetRunningCommands(ctx context.Context) ([]*domain.Command, error) {
	return s.repo.GetRunningCommands(ctx)
}

func (s *Service) BatchExecuteCommand(ctx context.Context, req *domain.BatchCommandRequest) (*domain.BatchCommandResponse, error) {
	results := make([]domain.CommandResult, len(req.DeviceIDs))
	success := 0
	failed := 0

	for i, deviceID := range req.DeviceIDs {
		execReq := &domain.ExecuteCommandRequest{
			DeviceID: deviceID,
			Command:  req.Command,
			Timeout:  req.Timeout,
			Type:     req.Type,
			Priority: req.Priority,
		}

		result, err := s.ExecuteCommand(ctx, execReq)
		if err != nil {
			results[i] = domain.CommandResult{
				DeviceID: deviceID,
				Command:  req.Command,
				Error:    err.Error(),
				Status:   "failed",
			}
			failed++
			continue
		}

		results[i] = *result
		success++
	}

	return &domain.BatchCommandResponse{
		BatchID: uuid.New().String(),
		Results: results,
		Total:   len(req.DeviceIDs),
		Success: success,
		Failed:  failed,
	}, nil
}

func (q *CommandQueue) Enqueue(command *domain.Command) error {
	select {
	case q.commands <- command:
		return nil
	default:
		return errors.New("command queue is full")
	}
}

func (q *CommandQueue) Dequeue() (*domain.Command, bool) {
	select {
	case command := <-q.commands:
		return command, true
	default:
		return nil, false
	}
}

func (w *Worker) Start() {
	w.logger.WithField("worker_id", w.id).Info("Starting command worker")

	for {
		select {
		case <-w.quit:
			w.logger.WithField("worker_id", w.id).Info("Worker stopping")
			return
		default:
			command, ok := w.queue.Dequeue()
			if !ok {
				// No commands in queue, wait a bit
				time.Sleep(100 * time.Millisecond)
				continue
			}

			w.processCommand(command)
		}
	}
}

func (w *Worker) processCommand(command *domain.Command) {
	w.logger.WithFields(logrus.Fields{
		"worker_id":  w.id,
		"command_id": command.ID,
		"device_id":  command.DeviceID,
		"command":    command.Command,
	}).Info("Processing command")

	ctx := context.Background()

	// Update command status to running
	if err := w.repo.UpdateStatus(ctx, command.ID, "running"); err != nil {
		w.logger.WithError(err).Error("Failed to update command status")
		return
	}

	// Simulate command execution (in real implementation, this would use the device connection)
	result, err := w.executeCommand(ctx, command)

	// Update command record with results
	if err != nil {
		command.Status = "failed"
		command.Error = err.Error()
	} else {
		command.Status = result.Status
		command.Output = result.Output
		command.ExitCode = result.ExitCode
		command.Duration = result.Duration
	}

	if err := w.repo.Update(ctx, command); err != nil {
		w.logger.WithError(err).Error("Failed to update command record")
	}

	w.logger.WithFields(logrus.Fields{
		"worker_id":  w.id,
		"command_id": command.ID,
		"status":     command.Status,
		"duration":   command.Duration,
	}).Info("Command processing completed")
}

func (w *Worker) executeCommand(ctx context.Context, command *domain.Command) (*domain.CommandResult, error) {
	start := time.Now()

	// Simulate command execution
	// In a real implementation, this would:
	// 1. Get device connection from connection pool
	// 2. Execute the command on the device
	// 3. Capture the output and exit code
	// 4. Return the result

	// Simulate some processing time
	time.Sleep(time.Duration(command.Timeout/4) * time.Second)

	duration := time.Since(start)

	// Simulate different outcomes based on command content
	output := fmt.Sprintf("Command '%s' executed successfully on device %s\n", command.Command, command.DeviceID)
	if command.Command == "error" {
		return &domain.CommandResult{
			Output:    "",
			Error:     "Command execution failed",
			ExitCode:  1,
			Duration:  duration.Milliseconds(),
			Status:    "failed",
			Timestamp: time.Now(),
		}, nil
	}

	return &domain.CommandResult{
		Output:    output,
		Error:     "",
		ExitCode:  0,
		Duration:  duration.Milliseconds(),
		Status:    "completed",
		Timestamp: time.Now(),
	}, nil
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
}