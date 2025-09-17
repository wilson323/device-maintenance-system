package command

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/repository/mock"
	"device-maintenance-server/internal/service/command"
	"device-maintenance-server/internal/service/device"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockConnection struct {
	delay         time.Duration
	shouldError   bool
	errorMsg      string
	executionTime time.Duration
}

func (m *MockConnection) ExecuteCommand(cmd string) (string, int, error) {
	if m.shouldError {
		return "", 1, fmt.Errorf(m.errorMsg)
	}

	time.Sleep(m.delay)
	time.Sleep(m.executionTime)

	return fmt.Sprintf("output for %s", cmd), 0, nil
}

func (m *MockConnection) Close() error {
	return nil
}

type CommandPerformanceMetrics struct {
	TotalCommands    int
	SuccessRate      float64
	AvgExecutionTime time.Duration
	MaxExecutionTime time.Duration
	MinExecutionTime time.Duration
	CommandsPerSecond float64
	Errors           []error
}

func TestPerformance_ConcurrentCommandExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup mock connection with varying response times
	fastConn := &MockConnection{delay: 10 * time.Millisecond}
	slowConn := &MockConnection{delay: 100 * time.Millisecond}

	// Setup command executor
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	// Test parameters
	numCommands := 1000
	numGoroutines := 50
	commandsPerGoroutine := numCommands / numGoroutines

	results := make(chan time.Duration, numCommands)
	errors := make(chan error, numCommands)

	var wg sync.WaitGroup

	startTime := time.Now()

	// Execute commands concurrently
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < commandsPerGoroutine; j++ {
				conn := fastConn
				if j%10 == 0 { // Make 10% of commands slower
					conn = slowConn
				}

				cmd := domain.Command{
					ID:       fmt.Sprintf("cmd-%d-%d", goroutineID, j),
					DeviceID: "device-1",
					Command:  fmt.Sprintf("echo test-command-%d-%d", goroutineID, j),
					Status:   "pending",
				}

				execStart := time.Now()

				mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
				mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

				result, err := executor.Execute(context.Background(), conn, cmd)
				execDuration := time.Since(execStart)

				if err != nil {
					errors <- err
					continue
				}

				assert.Equal(t, "completed", result.Status)
				assert.Equal(t, 0, result.ExitCode)

				results <- execDuration
			}
		}(i)
	}

	wg.Wait()
	close(results)
	close(errors)

	totalTime := time.Since(startTime)

	// Collect metrics
	var successCount, errorCount int
	var totalExecTime time.Duration
	var maxExecTime, minExecTime time.Duration
	var errorList []error

	for duration := range results {
		successCount++
		totalExecTime += duration
		if maxExecTime < duration {
			maxExecTime = duration
		}
		if minExecTime == 0 || minExecTime > duration {
			minExecTime = duration
		}
	}

	for err := range errors {
		errorCount++
		errorList = append(errorList, err)
	}

	// Calculate metrics
	metrics := CommandPerformanceMetrics{
		TotalCommands:     numCommands,
		SuccessRate:       float64(successCount) / float64(numCommands) * 100,
		AvgExecutionTime:  totalExecTime / time.Duration(successCount),
		MaxExecutionTime:  maxExecTime,
		MinExecutionTime:  minExecTime,
		CommandsPerSecond: float64(numCommands) / totalTime.Seconds(),
		Errors:            errorList,
	}

	// Log performance results
	t.Logf("=== Concurrent Command Execution Performance ===")
	t.Logf("Total Commands: %d", metrics.TotalCommands)
	t.Logf("Success Rate: %.2f%%", metrics.SuccessRate)
	t.Logf("Average Execution Time: %v", metrics.AvgExecutionTime)
	t.Logf("Max Execution Time: %v", metrics.MaxExecutionTime)
	t.Logf("Min Execution Time: %v", metrics.MinExecutionTime)
	t.Logf("Commands/Second: %.2f", metrics.CommandsPerSecond)
	t.Logf("Total Time: %v", totalTime)
	t.Logf("Concurrent Goroutines: %d", numGoroutines)

	// Performance assertions
	assert.Equal(t, 0, errorCount, "All commands should execute successfully")
	assert.Greater(t, metrics.SuccessRate, 99.0, "Success rate should be above 99%")
	assert.Greater(t, metrics.CommandsPerSecond, 100.0, "Should handle at least 100 commands per second")
	assert.Less(t, metrics.MaxExecutionTime, 200*time.Millisecond, "Max execution time should be less than 200ms")
}

func TestPerformance_CommandQueueThroughput(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup command queue
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	queue := command.NewCommandQueue(10, mockRepo, mockLogger)

	// Test parameters
	numBatches := 20
	commandsPerBatch := 50
	totalCommands := numBatches * commandsPerBatch

	startTime := time.Now()

	// Process commands in batches
	for i := 0; i < numBatches; i++ {
		var commands []domain.Command
		for j := 0; j < commandsPerBatch; j++ {
			cmd := domain.Command{
				ID:       fmt.Sprintf("batch-%d-cmd-%d", i, j),
				DeviceID: "device-1",
				Command:  fmt.Sprintf("echo batch-%d-command-%d", i, j),
				Status:   "pending",
			}
			commands = append(commands, cmd)
		}

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(commandsPerBatch)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Times(commandsPerBatch)

		err := queue.Enqueue(context.Background(), commands...)
		require.NoError(t, err)

		// Process the queue
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		results := queue.Process(ctx)
		cancel()

		assert.Len(t, results, commandsPerBatch)

		// Verify all commands completed successfully
		successCount := 0
		for _, result := range results {
			if result.Status == "completed" {
				successCount++
			}
		}
		assert.Equal(t, commandsPerBatch, successCount)
	}

	totalTime := time.Since(startTime)

	t.Logf("=== Command Queue Throughput Performance ===")
	t.Logf("Total Commands: %d", totalCommands)
	t.Logf("Number of Batches: %d", numBatches)
	t.Logf("Commands per Batch: %d", commandsPerBatch)
	t.Logf("Total Time: %v", totalTime)
	t.Logf("Commands/Second: %.2f", float64(totalCommands)/totalTime.Seconds())
	t.Logf("Average Batch Time: %v", totalTime/time.Duration(numBatches))

	// Performance assertions
	assert.Greater(t, float64(totalCommands)/totalTime.Seconds(), 200.0, "Should handle at least 200 commands per second")
	assert.Less(t, totalTime/time.Duration(numBatches), 500*time.Millisecond, "Average batch time should be less than 500ms")
}

func TestPerformance_BatchCommandExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup batch executor
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	batchExecutor := command.NewBatchExecutor(5, 30*time.Second, mockRepo, mockLogger)

	// Test different batch sizes
	testCases := []struct {
		name           string
		batchSize      int
		numDevices     int
		expectedMinTPS float64
	}{
		{"Small Batch", 10, 5, 50.0},
		{"Medium Batch", 50, 10, 100.0},
		{"Large Batch", 100, 20, 150.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create batch command request
			var deviceIDs []string
			for i := 0; i < tc.numDevices; i++ {
				deviceIDs = append(deviceIDs, fmt.Sprintf("device-%d", i))
			}

			var commands []domain.Command
			for i := 0; i < tc.batchSize; i++ {
				cmd := domain.Command{
					ID:       fmt.Sprintf("batch-cmd-%d", i),
					DeviceID: deviceIDs[i%len(deviceIDs)],
					Command:  fmt.Sprintf("echo batch-command-%d", i),
					Status:   "pending",
				}
				commands = append(commands, cmd)
			}

			mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(len(commands))
			mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Times(len(commands))

			startTime := time.Now()

			// Execute batch
			results := batchExecutor.ExecuteBatch(context.Background(), commands)

			totalTime := time.Since(startTime)

			// Verify results
			assert.Len(t, results, len(commands))

			successCount := 0
			for _, result := range results {
				if result.Status == "completed" {
					successCount++
				}
			}

			throughput := float64(len(commands)) / totalTime.Seconds()

			t.Logf("=== %s Batch Performance ===", tc.name)
			t.Logf("Batch Size: %d", tc.batchSize)
			t.Logf("Number of Devices: %d", tc.numDevices)
			t.Logf("Total Commands: %d", len(commands))
			t.Logf("Successful Commands: %d", successCount)
			t.Logf("Total Time: %v", totalTime)
			t.Logf("Throughput: %.2f commands/second", throughput)

			// Performance assertions
			assert.Equal(t, len(commands), successCount, "All commands should complete successfully")
			assert.Greater(t, throughput, tc.expectedMinTPS, "Throughput should meet minimum requirements")
		})
	}
}

func TestPerformance_CommandExecutionUnderLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup command executor
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	// Test with simulated load
	loadTestDuration := 10 * time.Second
	commandInterval := 10 * time.Millisecond
	maxConcurrentCommands := 100

	var activeCommands sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	errorCount := 0
	executionTimes := make([]time.Duration, 0)

	startTime := time.Now()
	endTime := startTime.Add(loadTestDuration)

	// Command generator
	go func() {
		for time.Now().Before(endTime) {
			if activeCommands.Add(1) <= maxConcurrentCommands {
				go func(cmdID int) {
					defer activeCommands.Done()

					conn := &MockConnection{
						delay:         time.Duration(10+cmdID%50) * time.Millisecond, // Variable delay
						executionTime: 5 * time.Millisecond,
					}

					cmd := domain.Command{
						ID:       fmt.Sprintf("load-cmd-%d", cmdID),
						DeviceID: "device-1",
						Command:  fmt.Sprintf("echo load-test-%d", cmdID),
						Status:   "pending",
					}

					mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
					mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

					execStart := time.Now()
					result, err := executor.Execute(context.Background(), conn, cmd)
					execDuration := time.Since(execStart)

					mu.Lock()
					defer mu.Unlock()
					executionTimes = append(executionTimes, execDuration)

					if err != nil {
						errorCount++
					} else if result.Status == "completed" {
						successCount++
					}
				}(successCount + errorCount + 1)
			} else {
				activeCommands.Done() // Skip if at max concurrency
			}

			time.Sleep(commandInterval)
		}
	}()

	// Wait for all commands to complete
	activeCommands.Wait()
	totalTime := time.Since(startTime)

	// Calculate statistics
	var totalExecTime time.Duration
	var maxExecTime, minExecTime time.Duration
	for _, duration := range executionTimes {
		totalExecTime += duration
		if maxExecTime < duration {
			maxExecTime = duration
		}
		if minExecTime == 0 || minExecTime > duration {
			minExecTime = duration
		}
	}

	avgExecTime := totalExecTime / time.Duration(len(executionTimes))
	throughput := float64(successCount+errorCount) / totalTime.Seconds()

	t.Logf("=== Command Execution Under Load ===")
	t.Logf("Test Duration: %v", loadTestDuration)
	t.Logf("Total Commands Executed: %d", successCount+errorCount)
	t.Logf("Successful Commands: %d", successCount)
	t.Logf("Failed Commands: %d", errorCount)
	t.Logf("Success Rate: %.2f%%", float64(successCount)/float64(successCount+errorCount)*100)
	t.Logf("Throughput: %.2f commands/second", throughput)
	t.Logf("Average Execution Time: %v", avgExecTime)
	t.Logf("Max Execution Time: %v", maxExecTime)
	t.Logf("Min Execution Time: %v", minExecTime)
	t.Logf("Command Interval: %v", commandInterval)
	t.Logf("Max Concurrent Commands: %d", maxConcurrentCommands)

	// Performance assertions
	assert.Greater(t, throughput, 50.0, "Should maintain at least 50 commands per second under load")
	assert.Greater(t, float64(successCount)/float64(successCount+errorCount)*100, 95.0, "Success rate should be above 95% under load")
	assert.Less(t, avgExecTime, 100*time.Millisecond, "Average execution time should remain reasonable under load")
}

func BenchmarkCommand_ExecuteFast(b *testing.B) {
	// Setup fast connection
	fastConn := &MockConnection{delay: 1 * time.Millisecond}

	// Setup command executor
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cmd := domain.Command{
			ID:       fmt.Sprintf("bench-fast-%d", i),
			DeviceID: "device-1",
			Command:  fmt.Sprintf("echo fast-%d", i),
			Status:   "pending",
		}

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

		result, err := executor.Execute(context.Background(), fastConn, cmd)
		require.NoError(b, err)
		require.Equal(b, "completed", result.Status)
	}
}

func BenchmarkCommand_ExecuteSlow(b *testing.B) {
	// Setup slow connection
	slowConn := &MockConnection{delay: 50 * time.Millisecond}

	// Setup command executor
	mockRepo := new(mock.CommandRepository)
	mockLogger := &logger.StdLogger{}

	executor := command.NewExecutor(mockRepo, mockLogger)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cmd := domain.Command{
			ID:       fmt.Sprintf("bench-slow-%d", i),
			DeviceID: "device-1",
			Command:  fmt.Sprintf("echo slow-%d", i),
			Status:   "pending",
		}

		mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

		result, err := executor.Execute(context.Background(), slowConn, cmd)
		require.NoError(b, err)
		require.Equal(b, "completed", result.Status)
	}
}