package device

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/pkg/errors"
	"device-maintenance-server/internal/repository"
)

type Service struct {
	repo         repository.DeviceRepository
	logger       *logrus.Logger
	commandRepo  repository.CommandRepository
	connPool     *ConnectionPool
	eventBus     EventBus
}

type ConnectionPool interface {
	GetConnection(ctx context.Context, deviceID string) (*DeviceConnection, error)
	CreateConnection(ctx context.Context, config *domain.ConnectRequest) (*DeviceConnection, error)
	ExecuteCommand(ctx context.Context, conn *DeviceConnection, command string, timeout int) (*CommandResult, error)
	CloseConnection(ctx context.Context, deviceID string) error
}

type DeviceConnection struct {
	ID       string
	DeviceID string
	Type     string
	Host     string
	Port     int
	Username string
	Password string
	IsActive bool
	LastUsed time.Time
}

type CommandResult struct {
	Output    string
	Error     string
	ExitCode  int
	Duration  time.Duration
	Timestamp time.Time
}

type EventBus interface {
	Publish(ctx context.Context, event string, data interface{}) error
}

func NewService(
	repo repository.DeviceRepository,
	commandRepo repository.CommandRepository,
	logger *logrus.Logger,
	connPool ConnectionPool,
	eventBus EventBus,
) *Service {
	return &Service{
		repo:        repo,
		commandRepo: commandRepo,
		logger:      logger,
		connPool:    connPool,
		eventBus:    eventBus,
	}
}

func (s *Service) ConnectDevice(ctx context.Context, req *domain.ConnectRequest) (*domain.Device, error) {
	// Check if device already exists
	device, err := s.repo.GetByIP(ctx, req.IP)
	if err != nil && !errors.IsNotFound(err) {
		return nil, errors.Wrap(err, "failed to check existing device")
	}

	// If device doesn't exist, create it
	if errors.IsNotFound(err) {
		device = &domain.Device{
			ID:             uuid.New().String(),
			IP:             req.IP,
			ConnectionType: req.ConnectionType,
			Port:           req.Port,
			Status:         "connecting",
		}
		if err := s.repo.Create(ctx, device); err != nil {
			return nil, errors.Wrap(err, "failed to create device")
		}
	}

	// Create connection in pool
	conn, err := s.connPool.CreateConnection(ctx, req)
	if err != nil {
		s.repo.UpdateStatus(ctx, device.ID, "error")
		return nil, errors.Wrap(err, "failed to create connection")
	}

	// Save connection credentials
	connection := &domain.DeviceConnection{
		ID:           uuid.New().String(),
		DeviceID:     device.ID,
		Username:     req.Username,
		Password:     req.Password, // Note: This should be encrypted
		PasswordFile: req.PasswordFile,
		IsActive:     true,
		LastUsed:     time.Now(),
	}

	if err := s.repo.SaveConnection(ctx, connection); err != nil {
		s.connPool.CloseConnection(ctx, device.ID)
		return nil, errors.Wrap(err, "failed to save connection")
	}

	// Update device status
	device.Status = "online"
	device.LastSeen = time.Now()
	if err := s.repo.Update(ctx, device); err != nil {
		s.logger.WithError(err).Error("Failed to update device status")
	}

	// Publish device connected event
	s.eventBus.Publish(ctx, "device.connected", map[string]interface{}{
		"device_id": device.ID,
		"ip":        device.IP,
		"status":    device.Status,
	})

	s.logger.WithFields(logrus.Fields{
		"device_id": device.ID,
		"ip":        device.IP,
		"type":      req.ConnectionType,
	}).Info("Device connected successfully")

	return device, nil
}

func (s *Service) DisconnectDevice(ctx context.Context, deviceID string) error {
	// Close connection in pool
	if err := s.connPool.CloseConnection(ctx, deviceID); err != nil {
		s.logger.WithError(err).Error("Failed to close connection pool")
	}

	// Update device status
	if err := s.repo.UpdateStatus(ctx, deviceID, "offline"); err != nil {
		return errors.Wrap(err, "failed to update device status")
	}

	// Deactivate connection credentials
	if err := s.repo.SaveConnection(ctx, &domain.DeviceConnection{
		DeviceID: deviceID,
		IsActive: false,
	}); err != nil {
		s.logger.WithError(err).Error("Failed to deactivate connection")
	}

	// Publish device disconnected event
	s.eventBus.Publish(ctx, "device.disconnected", map[string]interface{}{
		"device_id": deviceID,
		"status":    "offline",
	})

	s.logger.WithField("device_id", deviceID).Info("Device disconnected successfully")
	return nil
}

func (s *Service) ExecuteCommand(ctx context.Context, req *domain.ExecuteCommandRequest) (*domain.CommandResult, error) {
	// Get device to check if it's online
	device, err := s.repo.GetByID(ctx, req.DeviceID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get device")
	}

	if device.Status != "online" {
		return nil, errors.ErrDeviceOffline
	}

	// Get connection from pool
	conn, err := s.connPool.GetConnection(ctx, req.DeviceID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get connection")
	}

	// Create command record
	command := &domain.Command{
		ID:       uuid.New().String(),
		DeviceID: req.DeviceID,
		Command:  req.Command,
		Type:     req.Type,
		Status:   "running",
		Timeout:  req.Timeout,
		Priority: req.Priority,
	}

	if err := s.commandRepo.Create(ctx, command); err != nil {
		return nil, errors.Wrap(err, "failed to create command record")
	}

	// Update command status to running
	s.commandRepo.UpdateStatus(ctx, command.ID, "running")

	// Execute command
	result, err := s.connPool.ExecuteCommand(ctx, conn, req.Command, req.Timeout)
	if err != nil {
		// Update command status to failed
		s.commandRepo.UpdateStatus(ctx, command.ID, "failed")
		return nil, errors.Wrap(err, "failed to execute command")
	}

	// Update command record with results
	command.Status = "completed"
	command.Output = result.Output
	command.Error = result.Error
	command.ExitCode = result.ExitCode
	command.Duration = result.Duration.Milliseconds()
	if err := s.commandRepo.Update(ctx, command); err != nil {
		s.logger.WithError(err).Error("Failed to update command record")
	}

	// Publish command executed event
	s.eventBus.Publish(ctx, "command.executed", map[string]interface{}{
		"command_id": command.ID,
		"device_id":  req.DeviceID,
		"command":    req.Command,
		"exit_code":  result.ExitCode,
		"duration":   result.Duration,
	})

	return &domain.CommandResult{
		ID:        command.ID,
		DeviceID:  req.DeviceID,
		Command:   req.Command,
		Output:    result.Output,
		Error:     result.Error,
		ExitCode:  result.ExitCode,
		Duration:  result.Duration.Milliseconds(),
		Status:    "completed",
		Timestamp: time.Now(),
	}, nil
}

func (s *Service) GetDeviceStatus(ctx context.Context, deviceID string) (*domain.DeviceStatus, error) {
	device, err := s.repo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get device")
	}

	metrics, err := s.repo.GetMetrics(ctx, deviceID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get device metrics")
		metrics = &domain.DeviceMetrics{}
	}

	return &domain.DeviceStatus{
		DeviceID:    device.ID,
		Status:      device.Status,
		Metrics:     metrics,
		LastSeen:    device.LastSeen,
		IsConnected: device.Status == "online",
	}, nil
}

func (s *Service) ListDevices(ctx context.Context, filter repository.DeviceFilter) ([]*domain.Device, int64, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) GetDevice(ctx context.Context, id string) (*domain.Device, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) UpdateDevice(ctx context.Context, device *domain.Device) error {
	return s.repo.Update(ctx, device)
}

func (s *Service) DeleteDevice(ctx context.Context, id string) error {
	// Disconnect device first
	if err := s.DisconnectDevice(ctx, id); err != nil {
		s.logger.WithError(err).Error("Failed to disconnect device")
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) GetCommandHistory(ctx context.Context, deviceID string, limit int) ([]*domain.Command, error) {
	return s.commandRepo.GetCommandHistory(ctx, deviceID, limit)
}

func (s *Service) UpdateDeviceMetrics(ctx context.Context, deviceID string, metrics *domain.DeviceMetrics) error {
	return s.repo.UpdateMetrics(ctx, deviceID, metrics)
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

func (s *Service) HasPermission(ctx context.Context, userID string, permission string) bool {
	// In a real implementation, this would check user permissions
	// For now, we'll return true for all permissions
	return true
}