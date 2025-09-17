package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"device-maintenance-server/internal/api/rest"
	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/repository"
	"device-maintenance-server/internal/repository/mock"
	"device-maintenance-server/internal/service/auth"
	"device-maintenance-server/internal/service/device"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupTestServer() (*httptest.Server, *mock.DeviceRepository, *mock.CommandRepository) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create mock repositories
	mockDeviceRepo := new(mock.DeviceRepository)
	mockCommandRepo := new(mock.CommandRepository)

	// Create services
	deviceSvc := device.NewService(mockDeviceRepo, cache.NewMemoryCache(), &logger.StdLogger{})
	authSvc := auth.NewService(nil, "test-secret", time.Hour)

	// Create API handler
	handler := rest.NewHandler(deviceSvc, authSvc)

	// Create router
	router := gin.Default()
	api := router.Group("/api/v1")
	{
		api.POST("/devices/connect", handler.ConnectDevice)
		api.POST("/devices/:deviceId/commands", handler.ExecuteCommand)
		api.GET("/devices/:deviceId/status", handler.GetDeviceStatus)
		api.GET("/devices", handler.ListDevices)
	}

	server := httptest.NewServer(router)
	return server, mockDeviceRepo, mockCommandRepo
}

func TestDeviceAPI_ConnectDevice_Success(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	req := &domain.ConnectRequest{
		IP:       "192.168.1.100",
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	jsonData, _ := json.Marshal(req)

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/connect", server.URL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response domain.ConnectResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Equal(t, "connected", response.Status)
	assert.NotEmpty(t, response.DeviceID)
	assert.NotEmpty(t, response.ConnectionID)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_ConnectDevice_InvalidRequest(t *testing.T) {
	// Arrange
	server, _, _ := setupTestServer()
	defer server.Close()

	invalidReq := map[string]interface{}{
		"ip":    "invalid-ip",
		"port":  "invalid-port", // Should be integer
		"type":  "invalid-type", // Should be telnet or ssh
	}

	jsonData, _ := json.Marshal(invalidReq)

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/connect", server.URL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDeviceAPI_ConnectDevice_MissingRequiredFields(t *testing.T) {
	// Arrange
	server, _, _ := setupTestServer()
	defer server.Close()

	invalidReq := map[string]interface{}{
		"ip":   "192.168.1.100",
		// Missing required fields: type, port, username
	}

	jsonData, _ := json.Marshal(invalidReq)

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/connect", server.URL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDeviceAPI_ExecuteCommand_Success(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "test-device-1"
	req := &domain.ExecuteCommandRequest{
		Command: "ls -la",
		Timeout: 30,
	}

	jsonData, _ := json.Marshal(req)

	// Mock device exists and is connected
	mockDevice := &domain.Device{
		ID:     deviceID,
		IP:     "192.168.1.100",
		Type:   "telnet",
		Status: "connected",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/commands", server.URL, deviceID),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response domain.CommandResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Equal(t, deviceID, response.DeviceID)
	assert.Equal(t, "ls -la", response.Command)
	assert.Equal(t, "completed", response.Status)
	assert.Equal(t, 0, response.ExitCode)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_ExecuteCommand_DeviceNotFound(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "non-existent-device"
	req := &domain.ExecuteCommandRequest{
		Command: "ls -la",
	}

	jsonData, _ := json.Marshal(req)

	mockRepo.On("GetByID", mock.Anything, deviceID).Return(nil, errors.New("device not found"))

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/commands", server.URL, deviceID),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_ExecuteCommand_EmptyCommand(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "test-device-1"
	req := &domain.ExecuteCommandRequest{
		Command: "", // Empty command
	}

	jsonData, _ := json.Marshal(req)

	mockDevice := &domain.Device{
		ID:     deviceID,
		Status: "connected",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// Act
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/commands", server.URL, deviceID),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_GetDeviceStatus_Success(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "test-device-1"

	mockDevice := &domain.Device{
		ID:     deviceID,
		IP:     "192.168.1.100",
		Type:   "telnet",
		Status: "connected",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// Act
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices/%s/status", server.URL, deviceID))

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response domain.DeviceStatus
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Equal(t, deviceID, response.DeviceID)
	assert.Equal(t, "connected", response.Status)
	assert.NotNil(t, response.Metrics)
	assert.NotZero(t, response.Timestamp)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_GetDeviceStatus_DeviceNotFound(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "non-existent-device"

	mockRepo.On("GetByID", mock.Anything, deviceID).Return(nil, errors.New("device not found"))

	// Act
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices/%s/status", server.URL, deviceID))

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_ListDevices_Success(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	expectedDevices := []*domain.Device{
		{ID: "device-1", IP: "192.168.1.100", Type: "telnet", Status: "connected"},
		{ID: "device-2", IP: "192.168.1.101", Type: "ssh", Status: "disconnected"},
	}

	mockRepo.On("List", mock.Anything).Return(expectedDevices, nil)

	// Act
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices", server.URL))

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response []*domain.Device
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Len(t, response, 2)
	assert.Equal(t, expectedDevices, response)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_ListDevices_EmptyList(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	mockRepo.On("List", mock.Anything).Return([]*domain.Device{}, nil)

	// Act
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices", server.URL))

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response []*domain.Device
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Empty(t, response)

	mockRepo.AssertExpectations(t)
}

func TestDeviceAPI_CORS_Headers(t *testing.T) {
	// Arrange
	server, _, _ := setupTestServer()
	defer server.Close()

	// Act
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices", server.URL))

	// Assert
	assert.NoError(t, err)

	// Check CORS headers
	assert.Equal(t, "*", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET,POST,PUT,DELETE,OPTIONS", resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Content-Type,Authorization", resp.Header.Get("Access-Control-Allow-Headers"))
}

func TestDeviceAPI_PreflightRequest(t *testing.T) {
	// Arrange
	server, _, _ := setupTestServer()
	defer server.Close()

	// Create OPTIONS request
	req, _ := http.NewRequest("OPTIONS", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Authorization")

	// Act
	resp, err := http.DefaultClient.Do(req)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Check CORS headers
	assert.Equal(t, "http://localhost:3000", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET,POST,PUT,DELETE,OPTIONS", resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Content-Type,Authorization", resp.Header.Get("Access-Control-Allow-Headers"))
}

func TestDeviceAPI_RequestTimeout(t *testing.T) {
	// Arrange
	server, mockRepo, _ := setupTestServer()
	defer server.Close()

	deviceID := "test-device-1"
	req := &domain.ExecuteCommandRequest{
		Command: "sleep 10", // Long running command
		Timeout: 1,         // Very short timeout
	}

	jsonData, _ := json.Marshal(req)

	mockDevice := &domain.Device{
		ID:     deviceID,
		Status: "connected",
	}
	mockRepo.On("GetByID", mock.Anything, deviceID).Return(mockDevice, nil)

	// Act
	client := &http.Client{Timeout: 100 * time.Millisecond}
	resp, err := client.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/commands", server.URL, deviceID),
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
	if resp != nil {
		resp.Body.Close()
	}

	mockRepo.AssertExpectations(t)
}