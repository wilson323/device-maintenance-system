package scenarios

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"device-maintenance-server/internal/api/rest"
	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/repository/mock"
	"device-maintenance-server/internal/service/auth"
	"device-maintenance-server/internal/service/device"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type E2ETestServer struct {
	HTTPServer  *httptest.Server
	DeviceRepo  *mock.DeviceRepository
	DeviceSvc   *device.Service
	AuthSvc     *auth.Service
	WSServer    *websocket.Conn
	WSUpgrader  *websocket.Upgrader
}

func setupE2ETestServer() *E2ETestServer {
	gin.SetMode(gin.TestMode)

	// Create mocks and services
	mockRepo := new(mock.DeviceRepository)
	deviceSvc := device.NewService(mockRepo, cache.NewMemoryCache(), &logger.StdLogger{})
	authSvc := auth.NewService(nil, "test-secret", time.Hour)

	handler := rest.NewHandler(deviceSvc, authSvc)

	// Create HTTP server
	router := gin.Default()
	api := router.Group("/api/v1")
	{
		api.POST("/devices/connect", handler.ConnectDevice)
		api.POST("/devices/:deviceId/commands", handler.ExecuteCommand)
		api.GET("/devices/:deviceId/status", handler.GetDeviceStatus)
		api.POST("/devices/:deviceId/disconnect", handler.DisconnectDevice)
		api.GET("/devices", handler.ListDevices)
	}

	// Add WebSocket endpoint
	router.GET("/ws", func(c *gin.Context) {
		upgrader := websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer conn.Close()

		// Handle WebSocket messages
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				break
			}
			conn.WriteMessage(messageType, message)
		}
	})

	httpServer := httptest.NewServer(router)

	return &E2ETestServer{
		HTTPServer: httpServer,
		DeviceRepo: mockRepo,
		DeviceSvc:  deviceSvc,
		AuthSvc:    authSvc,
		WSUpgrader: &websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func TestE2E_DeviceConnectionWorkflow(t *testing.T) {
	// Arrange
	server := setupE2ETestServer()
	defer server.HTTPServer.Close()

	// Test data
	connectReq := domain.ConnectRequest{
		IP:       "192.168.1.100",
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	server.DeviceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	server.DeviceRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Step 1: Connect to device
	connectResp, err := connectDevice(t, server, connectReq)
	require.NoError(t, err)
	require.NotNil(t, connectResp)
	assert.Equal(t, "connected", connectResp.Status)

	// Step 2: Verify device status
	status, err := getDeviceStatus(t, server, connectResp.DeviceID)
	require.NoError(t, err)
	require.NotNil(t, status)
	assert.Equal(t, "connected", status.Status)

	// Step 3: Execute commands on device
	commands := []string{"ls -la", "pwd", "whoami"}
	for _, cmd := range commands {
		result, err := executeCommand(t, server, connectResp.DeviceID, cmd)
		require.NoError(t, err)
		assert.Equal(t, connectResp.DeviceID, result.DeviceID)
		assert.Equal(t, cmd, result.Command)
		assert.Equal(t, "completed", result.Status)
	}

	// Step 4: List all devices
	devices, err := listDevices(t, server)
	require.NoError(t, err)
	assert.True(t, len(devices) >= 1)

	// Step 5: Disconnect device
	err = disconnectDevice(t, server, connectResp.DeviceID)
	require.NoError(t, err)

	// Step 6: Verify disconnection
	status, err = getDeviceStatus(t, server, connectResp.DeviceID)
	require.NoError(t, err)
	assert.Equal(t, "disconnected", status.Status)

	server.DeviceRepo.AssertExpectations(t)
}

func TestE2E_BatchDeviceOperations(t *testing.T) {
	// Arrange
	server := setupE2ETestServer()
	defer server.HTTPServer.Close()

	// Connect multiple devices
	deviceIDs := []string{}
	devices := []domain.ConnectRequest{
		{IP: "192.168.1.100", Port: 23, Type: "telnet", Username: "admin", Password: "password"},
		{IP: "192.168.1.101", Port: 22, Type: "ssh", Username: "root", Password: "password"},
		{IP: "192.168.1.102", Port: 23, Type: "telnet", Username: "admin", Password: "password"},
	}

	// Mock repository calls for each device
	for i := 0; i < len(devices); i++ {
		server.DeviceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		server.DeviceRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
	}

	// Connect all devices
	for _, device := range devices {
		resp, err := connectDevice(t, server, device)
		require.NoError(t, err)
		deviceIDs = append(deviceIDs, resp.DeviceID)
	}

	// Verify all devices are connected
	for _, deviceID := range deviceIDs {
		status, err := getDeviceStatus(t, server, deviceID)
		require.NoError(t, err)
		assert.Equal(t, "connected", status.Status)
	}

	// Execute batch commands
	testCommands := []string{"hostname", "uptime", "date"}
	var wg sync.WaitGroup
	results := make(chan string, len(deviceIDs)*len(testCommands))

	for _, deviceID := range deviceIDs {
		for _, cmd := range testCommands {
			wg.Add(1)
			go func(dID, command string) {
				defer wg.Done()
				result, err := executeCommand(t, server, dID, command)
				if err == nil && result.Status == "completed" {
					results <- fmt.Sprintf("%s: %s", dID, command)
				}
			}(deviceID, cmd)
		}
	}

	wg.Wait()
	close(results)

	// Verify all commands were executed
	successCount := 0
	for range results {
		successCount++
	}
	expectedCount := len(deviceIDs) * len(testCommands)
	assert.Equal(t, expectedCount, successCount)

	// Disconnect all devices
	for _, deviceID := range deviceIDs {
		err := disconnectDevice(t, server, deviceID)
		require.NoError(t, err)
	}

	server.DeviceRepo.AssertExpectations(t)
}

func TestE2E_ConcurrentDeviceOperations(t *testing.T) {
	// Arrange
	server := setupE2ETestServer()
	defer server.HTTPServer.Close()

	// Connect device
	connectReq := domain.ConnectRequest{
		IP:       "192.168.1.100",
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	server.DeviceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	server.DeviceRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	connectResp, err := connectDevice(t, server, connectReq)
	require.NoError(t, err)

	// Execute concurrent commands
	concurrentCommands := 50
	var wg sync.WaitGroup
	successCount := 0
	errorCount := 0
	var mu sync.Mutex

	for i := 0; i < concurrentCommands; i++ {
		wg.Add(1)
		go func(cmdNum int) {
			defer wg.Done()
			cmd := fmt.Sprintf("echo concurrent-test-%d", cmdNum)
			result, err := executeCommand(t, server, connectResp.DeviceID, cmd)

			mu.Lock()
			defer mu.Unlock()
			if err == nil && result.Status == "completed" {
				successCount++
			} else {
				errorCount++
			}
		}(i)
	}

	wg.Wait()

	// Verify most commands succeeded (allowing for some failures due to concurrency)
	assert.Greater(t, successCount, concurrentCommands*90/100) // At least 90% success rate
	assert.Less(t, errorCount, concurrentCommands*10/100)        // Less than 10% failure rate

	// Disconnect device
	err = disconnectDevice(t, server, connectResp.DeviceID)
	require.NoError(t, err)

	server.DeviceRepo.AssertExpectations(t)
}

func TestE2E_ErrorHandlingWorkflow(t *testing.T) {
	// Arrange
	server := setupE2ETestServer()
	defer server.HTTPServer.Close()

	// Test 1: Connect to invalid IP
	invalidConnectReq := domain.ConnectRequest{
		IP:       "999.999.999.999", // Invalid IP
		Port:     23,
		Type:     "telnet",
		Username: "admin",
		Password: "password",
	}

	server.DeviceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	server.DeviceRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	_, err := connectDevice(t, server, invalidConnectReq)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to establish connection")

	// Test 2: Execute command on non-existent device
	_, err = executeCommand(t, server, "non-existent-device", "ls")
	assert.Error(t, err)

	// Test 3: Get status of non-existent device
	server.DeviceRepo.On("GetByID", mock.Anything, "non-existent").Return(nil, fmt.Errorf("device not found"))
	_, err = getDeviceStatus(t, server, "non-existent")
	assert.Error(t, err)

	server.DeviceRepo.AssertExpectations(t)
}

func TestE2E_WebSocketRealtimeCommunication(t *testing.T) {
	// Arrange
	server := setupE2ETestServer()
	defer server.HTTPServer.Close()

	// Connect to WebSocket
	wsURL := "ws" + server.HTTPServer.URL[len("http"):] + "/ws"
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer wsConn.Close()

	// Test bidirectional communication
	testMessage := map[string]interface{}{
		"type":    "test",
		"payload": "hello websocket",
	}

	err = wsConn.WriteJSON(testMessage)
	require.NoError(t, err)

	// Read response
	var response map[string]interface{}
	err = wsConn.ReadJSON(&response)
	require.NoError(t, err)

	assert.Equal(t, testMessage["type"], response["type"])
	assert.Equal(t, testMessage["payload"], response["payload"])
}

// Helper functions
func connectDevice(t *testing.T, server *E2ETestServer, req domain.ConnectRequest) (*domain.ConnectResponse, error) {
	jsonData, _ := json.Marshal(req)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/connect", server.HTTPServer.URL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var connectResp domain.ConnectResponse
	err = json.NewDecoder(resp.Body).Decode(&connectResp)
	if err != nil {
		return nil, err
	}

	return &connectResp, nil
}

func executeCommand(t *testing.T, server *E2ETestServer, deviceID, command string) (*domain.CommandResponse, error) {
	cmdReq := domain.ExecuteCommandRequest{
		Command: command,
		Timeout: 30,
	}

	jsonData, _ := json.Marshal(cmdReq)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/commands", server.HTTPServer.URL, deviceID),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var cmdResp domain.CommandResponse
	err = json.NewDecoder(resp.Body).Decode(&cmdResp)
	if err != nil {
		return nil, err
	}

	return &cmdResp, nil
}

func getDeviceStatus(t *testing.T, server *E2ETestServer, deviceID string) (*domain.DeviceStatus, error) {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices/%s/status", server.HTTPServer.URL, deviceID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var status domain.DeviceStatus
	err = json.NewDecoder(resp.Body).Decode(&status)
	if err != nil {
		return nil, err
	}

	return &status, nil
}

func listDevices(t *testing.T, server *E2ETestServer) ([]*domain.Device, error) {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/devices", server.HTTPServer.URL))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var devices []*domain.Device
	err = json.NewDecoder(resp.Body).Decode(&devices)
	if err != nil {
		return nil, err
	}

	return devices, nil
}

func disconnectDevice(t *testing.T, server *E2ETestServer, deviceID string) error {
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/devices/%s/disconnect", server.HTTPServer.URL, deviceID),
		"application/json",
		nil,
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}