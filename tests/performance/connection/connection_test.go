package connection

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"sync"
	"testing"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/repository/mock"
	"device-maintenance-server/internal/service/device"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type PerformanceMetrics struct {
	TotalConnections int
	SuccessRate      float64
	AvgConnectTime   time.Duration
	MaxConnectTime   time.Duration
	MinConnectTime   time.Duration
	Errors           []error
}

type MockServer struct {
	listener net.Listener
	wg       sync.WaitGroup
}

func NewMockServer(port int) (*MockServer, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &MockServer{
		listener: listener,
	}

	server.wg.Add(1)
	go server.acceptConnections()

	return server, nil
}

func (s *MockServer) acceptConnections() {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}

		// Simple echo server
		go func(c net.Conn) {
			defer c.Close()
			buf := make([]byte, 1024)
			for {
				n, err := c.Read(buf)
				if err != nil {
					return
				}
				c.Write(buf[:n])
			}
		}(conn)
	}
}

func (s *MockServer) Close() {
	s.listener.Close()
	s.wg.Wait()
}

func TestPerformance_ConcurrentConnections(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup mock server
	mockServer, err := NewMockServer(9999)
	require.NoError(t, err)
	defer mockServer.Close()

	// Setup device service
	mockRepo := new(mock.DeviceRepository)
	mockCache := cache.NewMemoryCache()
	mockLogger := &logger.StdLogger{}

	service := device.NewService(mockRepo, mockCache, mockLogger)

	// Test parameters
	numConnections := 100
	connectionTimeout := 30 * time.Second
	results := make(chan time.Duration, numConnections)
	errors := make(chan error, numConnections)

	var wg sync.WaitGroup

	// Benchmark concurrent connections
	startTime := time.Now()

	for i := 0; i < numConnections; i++ {
		wg.Add(1)
		go func(connID int) {
			defer wg.Done()

			connectStart := time.Now()

			req := &domain.ConnectRequest{
				IP:       "127.0.0.1",
				Port:     9999,
				Type:     "telnet",
				Username: "admin",
				Password: "password",
			}

			mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
			mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

			resp, err := service.ConnectDevice(context.Background(), req)
			connectDuration := time.Since(connectStart)

			if err != nil {
				errors <- err
				return
			}

			// Verify connection was successful
			assert.NotNil(t, resp)
			assert.Equal(t, "connected", resp.Status)

			results <- connectDuration

			// Clean up
			service.DisconnectDevice(context.Background(), resp.DeviceID)
		}(i)
	}

	// Wait for all connections to complete
	wg.Wait()
	close(results)
	close(errors)

	totalTime := time.Since(startTime)

	// Collect metrics
	var successCount, errorCount int
	var totalConnectTime time.Duration
	var maxConnectTime, minConnectTime time.Duration
	var errorList []error

	for duration := range results {
		successCount++
		totalConnectTime += duration
		if maxConnectTime < duration {
			maxConnectTime = duration
		}
		if minConnectTime == 0 || minConnectTime > duration {
			minConnectTime = duration
		}
	}

	for err := range errors {
		errorCount++
		errorList = append(errorList, err)
	}

	// Calculate metrics
	metrics := PerformanceMetrics{
		TotalConnections: numConnections,
		SuccessRate:      float64(successCount) / float64(numConnections) * 100,
		AvgConnectTime:   totalConnectTime / time.Duration(successCount),
		MaxConnectTime:   maxConnectTime,
		MinConnectTime:   minConnectTime,
		Errors:           errorList,
	}

	// Log performance results
	t.Logf("=== Connection Performance Test Results ===")
	t.Logf("Total Connections: %d", metrics.TotalConnections)
	t.Logf("Success Rate: %.2f%%", metrics.SuccessRate)
	t.Logf("Average Connect Time: %v", metrics.AvgConnectTime)
	t.Logf("Max Connect Time: %v", metrics.MaxConnectTime)
	t.Logf("Min Connect Time: %v", metrics.MinConnectTime)
	t.Logf("Total Test Time: %v", totalTime)
	t.Logf("Connections/Second: %.2f", float64(numConnections)/totalTime.Seconds())

	// Performance assertions
	assert.Greater(t, metrics.SuccessRate, 95.0, "Success rate should be above 95%")
	assert.Less(t, metrics.AvgConnectTime, 1*time.Second, "Average connect time should be less than 1 second")
	assert.Less(t, metrics.MaxConnectTime, 5*time.Second, "Max connect time should be less than 5 seconds")
	assert.Greater(t, float64(numConnections)/totalTime.Seconds(), 10.0, "Should handle at least 10 connections per second")

	// Memory usage check
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// Run a smaller scale test to measure memory impact
	for i := 0; i < 10; i++ {
		req := &domain.ConnectRequest{
			IP:       "127.0.0.1",
			Port:     9999,
			Type:     "telnet",
			Username: fmt.Sprintf("user%d", i),
			Password: "password",
		}

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

		resp, err := service.ConnectDevice(context.Background(), req)
		require.NoError(t, err)

		time.Sleep(100 * time.Millisecond)
		service.DisconnectDevice(context.Background(), resp.DeviceID)
	}

	runtime.GC()
	runtime.ReadMemStats(&m2)

	memoryIncrease := m2.Alloc - m1.Alloc
	t.Logf("Memory increase for 10 connections: %d bytes", memoryIncrease)
	assert.Less(t, memoryIncrease, uint64(1024*1024), "Memory increase should be less than 1MB for 10 connections")
}

func TestPerformance_ConnectionPoolBehavior(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup mock server
	mockServer, err := NewMockServer(9998)
	require.NoError(t, err)
	defer mockServer.Close()

	// Setup device service
	mockRepo := new(mock.DeviceRepository)
	mockCache := cache.NewMemoryCache()
	mockLogger := &logger.StdLogger{}

	service := device.NewService(mockRepo, mockCache, mockLogger)

	// Test connection reuse
	numOperations := 50
	connectionIDs := make([]string, 0, 10) // Reuse up to 10 connections

	startTime := time.Now()

	for i := 0; i < numOperations; i++ {
		// Reuse existing connection or create new one
		var deviceID string
		if len(connectionIDs) > 0 && i%5 != 0 { // Reuse 80% of the time
			deviceID = connectionIDs[i%len(connectionIDs)]
		} else {
			// Create new connection
			req := &domain.ConnectRequest{
				IP:       "127.0.0.1",
				Port:     9998,
				Type:     "telnet",
				Username: fmt.Sprintf("user%d", len(connectionIDs)),
				Password: "password",
			}

			mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
			mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

			resp, err := service.ConnectDevice(context.Background(), req)
			require.NoError(t, err)

			deviceID = resp.DeviceID
			connectionIDs = append(connectionIDs, deviceID)
		}

		// Execute command
		result, err := service.ExecuteCommand(context.Background(), deviceID, "echo test")
		require.NoError(t, err)
		assert.Equal(t, "completed", result.Status)

		// Small delay to simulate real usage
		time.Sleep(10 * time.Millisecond)
	}

	totalTime := time.Since(startTime)

	t.Logf("=== Connection Pool Performance Test Results ===")
	t.Logf("Total Operations: %d", numOperations)
	t.Logf("Unique Connections: %d", len(connectionIDs))
	t.Logf("Total Time: %v", totalTime)
	t.Logf("Operations/Second: %.2f", float64(numOperations)/totalTime.Seconds())
	t.Logf("Connection Reuse Rate: %.2f%%", float64(numOperations-len(connectionIDs))/float64(numOperations)*100)

	// Performance assertions
	assert.Greater(t, float64(numOperations)/totalTime.Seconds(), 20.0, "Should handle at least 20 operations per second")
	assert.Greater(t, float64(numOperations-len(connectionIDs))/float64(numOperations)*100, 70.0, "Connection reuse rate should be above 70%")

	// Clean up
	for _, deviceID := range connectionIDs {
		service.DisconnectDevice(context.Background(), deviceID)
	}
}

func TestPerformance_ConnectionTimeoutHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup device service
	mockRepo := new(mock.DeviceRepository)
	mockCache := cache.NewMemoryCache()
	mockLogger := &logger.StdLogger{}

	service := device.NewService(mockRepo, mockCache, mockLogger)

	// Test timeout handling
	numTimeoutTests := 20
	timeoutDuration := 100 * time.Millisecond
	successfulTimeouts := 0

	startTime := time.Now()

	for i := 0; i < numTimeoutTests; i++ {
		req := &domain.ConnectRequest{
			IP:       "192.168.255.254", // Unreachable IP
			Port:     23,
			Type:     "telnet",
			Username: "admin",
			Password: "password",
			Timeout:  int(timeoutDuration.Milliseconds()),
		}

		ctx, cancel := context.WithTimeout(context.Background(), timeoutDuration*2)
		defer cancel()

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

		start := time.Now()
		_, err := service.ConnectDevice(ctx, req)
		elapsed := time.Since(start)

		if err != nil && elapsed < timeoutDuration*2 {
			successfulTimeouts++
		}

		// Ensure we don't run too fast
		if elapsed < timeoutDuration {
			time.Sleep(timeoutDuration - elapsed)
		}
	}

	totalTime := time.Since(startTime)

	t.Logf("=== Timeout Handling Performance Test Results ===")
	t.Logf("Total Timeout Tests: %d", numTimeoutTests)
	t.Logf("Successful Timeouts: %d", successfulTimeouts)
	t.Logf("Success Rate: %.2f%%", float64(successfulTimeouts)/float64(numTimeoutTests)*100)
	t.Logf("Total Time: %v", totalTime)
	t.Logf("Average Time per Test: %v", totalTime/time.Duration(numTimeoutTests))

	// Performance assertions
	assert.Greater(t, float64(successfulTimeouts)/float64(numTimeoutTests)*100, 80.0,
		"Timeout handling success rate should be above 80%")
	assert.Less(t, totalTime/time.Duration(numTimeoutTests), timeoutDuration*3,
		"Average test time should be reasonable")
}

func BenchmarkConnection_Connect(b *testing.B) {
	// Setup mock server
	mockServer, err := NewMockServer(9997)
	require.NoError(b, err)
	defer mockServer.Close()

	// Setup device service
	mockRepo := new(mock.DeviceRepository)
	mockCache := cache.NewMemoryCache()
	mockLogger := &logger.StdLogger{}

	service := device.NewService(mockRepo, mockCache, mockLogger)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := &domain.ConnectRequest{
			IP:       "127.0.0.1",
			Port:     9997,
			Type:     "telnet",
			Username: fmt.Sprintf("benchuser%d", i),
			Password: "password",
		}

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

		resp, err := service.ConnectDevice(context.Background(), req)
		require.NoError(b, err)
		require.NotNil(b, resp)

		// Clean up
		service.DisconnectDevice(context.Background(), resp.DeviceID)
	}
}

func BenchmarkConnection_ExecuteCommand(b *testing.B) {
	// Setup mock server
	mockServer, err := NewMockServer(9996)
	require.NoError(b, err)
	defer mockServer.Close()

	// Setup device service
	mockRepo := new(mock.DeviceRepository)
	mockCache := cache.NewMemoryCache()
	mockLogger := &logger.StdLogger{}

	service := device.NewService(mockRepo, mockCache, mockLogger)

	// Establish connection
	req := &domain.ConnectRequest{
		IP:       "127.0.0.1",
		Port:     9996,
		Type:     "telnet",
		Username: "benchuser",
		Password: "password",
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	resp, err := service.ConnectDevice(context.Background(), req)
	require.NoError(b, err)
	defer service.DisconnectDevice(context.Background(), resp.DeviceID)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		result, err := service.ExecuteCommand(context.Background(), resp.DeviceID, fmt.Sprintf("echo benchmark%d", i))
		require.NoError(b, err)
		require.Equal(b, "completed", result.Status)
	}
}