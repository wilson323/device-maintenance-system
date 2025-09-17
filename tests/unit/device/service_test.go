package device

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	repoMock "device-maintenance-server/internal/repository/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock implementations
type mockCache struct {
	items map[string]interface{}
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	m.items[key] = value
	return nil
}

func (m *mockCache) Get(ctx context.Context, key string) (interface{}, error) {
	val, exists := m.items[key]
	if !exists {
		return nil, cache.ErrKeyNotFound
	}
	return val, nil
}

func (m *mockCache) Delete(ctx context.Context, key string) error {
	delete(m.items, key)
	return nil
}

func (m *mockCache) Exists(ctx context.Context, key string) (bool, error) {
	_, exists := m.items[key]
	return exists, nil
}

func (m *mockCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return 0, nil
}

func (m *mockCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return nil
}

type mockLogger struct{}

func (m *mockLogger) Debug(message string, fields ...interface{}) {}
func (m *mockLogger) Info(message string, fields ...interface{})  {}
func (m *mockLogger) Warn(message string, fields ...interface{})  {}
func (m *mockLogger) Error(message string, fields ...interface{}) {}
func (m *mockLogger) Fatal(message string, fields ...interface{}) {}

// Test cases
func TestDeviceService_ConnectDevice_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	req := &domain.ConnectRequest{
		IP:       "192.168.1.100",
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	// Mock repository calls
	mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(device *domain.Device) bool {
		return device.IP == "192.168.1.100" && device.Type == "telnet"
	})).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Act
	response, err := service.ConnectDevice(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "connected", response.Status)
	assert.Contains(t, response.Message, "successfully")
	assert.NotEmpty(t, response.DeviceID)
	assert.NotEmpty(t, response.ConnectionID)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_ConnectDevice_PasswordFile(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	req := &domain.ConnectRequest{
		IP:           "192.168.1.101",
		Port:         22,
		Type:         "ssh",
		Username:     "root",
		PasswordFile: "/path/to/passwords.txt",
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Act
	response, err := service.ConnectDevice(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "connected", response.Status)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_ConnectDevice_ConnectionFailed(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	req := &domain.ConnectRequest{
		IP:       "192.168.1.999", // Unreachable IP
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Act
	response, err := service.ConnectDevice(context.Background(), req)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to establish connection")
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_ExecuteCommand_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	// Create a mock connection
	conn := &DeviceConnection{
		DeviceID: "test-device-1",
		Conn:     &mockConn{},
		Type:     "telnet",
		Status:   "connected",
	}

	// Manually add connection to service's connection map
	service.(*Service).Connections["test-device-1"] = conn

	deviceID := "test-device-1"
	command := "ls -la"

	// Act
	response, err := service.ExecuteCommand(context.Background(), deviceID, command)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, deviceID, response.DeviceID)
	assert.Equal(t, command, response.Command)
	assert.Equal(t, "completed", response.Status)
	assert.Equal(t, 0, response.ExitCode)
	assert.NotEmpty(t, response.Output)
}

func TestDeviceService_ExecuteCommand_DeviceDisconnected(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	deviceID := "non-existent-device"
	command := "ls -la"

	// Act
	response, err := service.ExecuteCommand(context.Background(), deviceID, command)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, ErrDeviceDisconnected, err)
	assert.Nil(t, response)
}

func TestDeviceService_GetDeviceStatus_Connected(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	deviceID := "test-device-3"

	// Mock device in repository
	mockDevice := &domain.Device{
		ID:   deviceID,
		IP:   "192.168.1.100",
		Type: "telnet",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// Add connected device
	conn := &DeviceConnection{
		DeviceID: deviceID,
		Conn:     &mockConn{},
		Type:     "telnet",
		Status:   "connected",
	}
	service.(*Service).Connections[deviceID] = conn

	// Act
	status, err := service.GetDeviceStatus(context.Background(), deviceID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, status)
	assert.Equal(t, deviceID, status.DeviceID)
	assert.Equal(t, "connected", status.Status)
	assert.NotNil(t, status.Metrics)
	assert.NotZero(t, status.Timestamp)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_GetDeviceStatus_Disconnected(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	deviceID := "test-device-4"

	mockDevice := &domain.Device{
		ID:   deviceID,
		IP:   "192.168.1.101",
		Type: "telnet",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// No connection added - should be disconnected

	// Act
	status, err := service.GetDeviceStatus(context.Background(), deviceID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, status)
	assert.Equal(t, deviceID, status.DeviceID)
	assert.Equal(t, "disconnected", status.Status)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_GetDeviceStatus_DeviceNotFound(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	deviceID := "non-existent-device"
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(nil, errors.New("device not found"))

	// Act
	status, err := service.GetDeviceStatus(context.Background(), deviceID)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, ErrDeviceNotFound, err)
	assert.Nil(t, status)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_DisconnectDevice_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	deviceID := "test-device-5"

	mockDevice := &domain.Device{
		ID:     deviceID,
		IP:     "192.168.1.102",
		Type:   "telnet",
		Status: "connected",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)
	mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(device *domain.Device) bool {
		return device.Status == "disconnected"
	})).Return(nil)

	// Add connection
	conn := &DeviceConnection{
		DeviceID: deviceID,
		Conn:     &mockConn{},
		Type:     "telnet",
		Status:   "connected",
	}
	service.(*Service).Connections[deviceID] = conn

	// Act
	err := service.DisconnectDevice(context.Background(), deviceID)

	// Assert
	assert.NoError(t, err)
	assert.NotContains(t, service.(*Service).Connections, deviceID)

	mockRepo.AssertExpectations(t)
}

func TestDeviceService_ListDevices(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.DeviceRepository)
	mockCache := &mockCache{items: make(map[string]interface{})}
	mockLogger := &mockLogger{}

	service := NewService(mockRepo, mockCache, mockLogger)

	expectedDevices := []*domain.Device{
		{ID: "device-1", IP: "192.168.1.100", Type: "telnet"},
		{ID: "device-2", IP: "192.168.1.101", Type: "ssh"},
	}
	mockRepo.On("List", mock.Anything).Return(expectedDevices, nil)

	// Act
	devices, err := service.ListDevices(context.Background())

	// Assert
	assert.NoError(t, err)
	assert.Len(t, devices, 2)
	assert.Equal(t, expectedDevices, devices)

	mockRepo.AssertExpectations(t)
}

// Mock connection for testing
type mockConn struct {
	dataToRead []byte
	readPos    int
	closed     bool
}

func (m *mockConn) Read(b []byte) (n int, err error) {
	if m.closed {
		return 0, net.ErrClosed
	}
	if m.readPos >= len(m.dataToRead) {
		return 0, nil
	}

	n = copy(b, m.dataToRead[m.readPos:])
	m.readPos += n
	return n, nil
}

func (m *mockConn) Write(b []byte) (n int, err error) {
	if m.closed {
		return 0, net.ErrClosed
	}

	// Store the written command and prepare mock response
	cmd := strings.TrimSpace(string(b))
	if cmd == "ls -la" {
		m.dataToRead = []byte("total 8\ndrwxr-xr-x 2 user user 4096 Jan  1 12:00 .\ndrwxr-xr-x 3 user user 4096 Jan  1 12:00 ..")
	}

	return len(b), nil
}

func (m *mockConn) Close() error {
	m.closed = true
	return nil
}

func (m *mockConn) LocalAddr() net.Addr {
	return &mockAddr{}
}

func (m *mockConn) RemoteAddr() net.Addr {
	return &mockAddr{}
}

func (m *mockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

type mockAddr struct{}

func (m *mockAddr) Network() string {
	return "tcp"
}

func (m *mockAddr) String() string {
	return "127.0.0.1:12345"
}