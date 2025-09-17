package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/service/command"
	repoMock "device-maintenance-server/internal/repository/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockLogger struct{}

func (m *mockLogger) Debug(message string, fields ...interface{}) {}
func (m *mockLogger) Info(message string, fields ...interface{})  {}
func (m *mockLogger) Warn(message string, fields ...interface{})  {}
func (m *mockLogger) Error(message string, fields ...interface{}) {}
func (m *mockLogger) Fatal(message string, fields ...interface{}) {}

func TestCommandExecutor_Execute_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.CommandRepository)
	mockLogger := &mockLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	conn := &mockConnection{}
	cmd := domain.Command{
		ID:       "cmd-1",
		DeviceID: "device-1",
		Command:  "ls -la",
		Status:   "pending",
	}

	mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(c *domain.Command) bool {
		return c.ID == "cmd-1" && c.Status == "running"
	})).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Command) bool {
		return c.Status == "completed" && c.ExitCode == 0
	})).Return(nil)

	// Act
	result, err := executor.Execute(context.Background(), conn, cmd)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "completed", result.Status)
	assert.Equal(t, 0, result.ExitCode)
	assert.Contains(t, result.Output, "total")
	assert.Positive(t, result.Duration)

	mockRepo.AssertExpectations(t)
}

func TestCommandExecutor_Execute_ConnectionError(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.CommandRepository)
	mockLogger := &mockLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	conn := &errorConnection{err: errors.New("connection failed")}
	cmd := domain.Command{
		ID:       "cmd-2",
		DeviceID: "device-2",
		Command:  "test",
		Status:   "pending",
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Command) bool {
		return c.Status == "failed" && c.Error == "connection failed"
	})).Return(nil)

	// Act
	result, err := executor.Execute(context.Background(), conn, cmd)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "failed", result.Status)
	assert.Equal(t, 1, result.ExitCode)
	assert.Equal(t, "connection failed", result.Error)

	mockRepo.AssertExpectations(t)
}

func TestCommandExecutor_Execute_Timeout(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.CommandRepository)
	mockLogger := &mockLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	conn := &timeoutConnection{}
	cmd := domain.Command{
		ID:       "cmd-3",
		DeviceID: "device-3",
		Command:  "sleep 10",
		Status:   "pending",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Command) bool {
		return c.Status == "failed" && c.Error == "context deadline exceeded"
	})).Return(nil)

	// Act
	result, err := executor.Execute(ctx, conn, cmd)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "failed", result.Status)
	assert.Equal(t, 1, result.ExitCode)
	assert.Contains(t, result.Error, "deadline exceeded")

	mockRepo.AssertExpectations(t)
}

func TestCommandQueue_Process(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.CommandRepository)
	mockLogger := &mockLogger{}

	queue := command.NewCommandQueue(2, mockRepo, mockLogger)

	commands := []domain.Command{
		{ID: "queue-cmd-1", DeviceID: "device-1", Command: "echo hello", Status: "pending"},
		{ID: "queue-cmd-2", DeviceID: "device-2", Command: "echo world", Status: "pending"},
	}

	// Mock repository calls
	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Twice()
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Twice()

	// Act
	err := queue.Enqueue(context.Background(), commands...)
	assert.NoError(t, err)

	// Process queue
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	results := queue.Process(ctx)

	// Assert
	assert.Len(t, results, 2)

	// Check that both commands were processed
	successCount := 0
	for _, result := range results {
		if result.Status == "completed" {
			successCount++
		}
	}
	assert.Equal(t, 2, successCount)

	mockRepo.AssertExpectations(t)
}

func TestBatchExecutor_ExecuteBatch(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.CommandRepository)
	mockLogger := &mockLogger{}

	batchExecutor := command.NewBatchExecutor(2, 500*time.Millisecond, mockRepo, mockLogger)

	commands := []domain.Command{
		{ID: "batch-cmd-1", DeviceID: "device-1", Command: "echo test1", Status: "pending"},
		{ID: "batch-cmd-2", DeviceID: "device-2", Command: "echo test2", Status: "pending"},
		{ID: "batch-cmd-3", DeviceID: "device-3", Command: "echo test3", Status: "pending"},
	}

	// Mock repository calls
	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(3)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Times(3)

	// Act
	results := batchExecutor.ExecuteBatch(context.Background(), commands)

	// Assert
	assert.Len(t, results, 3)

	// All commands should be completed
	for i, result := range results {
		assert.Equal(t, commands[i].ID, result.ID)
		assert.Equal(t, "completed", result.Status)
		assert.Equal(t, 0, result.ExitCode)
	}

	mockRepo.AssertExpectations(t)
}

// Mock connections for testing
type mockConnection struct{}

func (m *mockConnection) ExecuteCommand(cmd string) (string, int, error) {
	if cmd == "ls -la" {
		return "total 8\ndrwxr-xr-x 2 user user 4096 Jan  1 12:00 .", 0, nil
	}
	return "output", 0, nil
}

func (m *mockConnection) Close() error {
	return nil
}

type errorConnection struct {
	err error
}

func (m *errorConnection) ExecuteCommand(cmd string) (string, int, error) {
	return "", 1, m.err
}

func (m *errorConnection) Close() error {
	return nil
}

type timeoutConnection struct{}

func (m *timeoutConnection) ExecuteCommand(cmd string) (string, int, error) {
	time.Sleep(1 * time.Second)
	return "timeout", 0, nil
}

func (m *timeoutConnection) Close() error {
	return nil
}