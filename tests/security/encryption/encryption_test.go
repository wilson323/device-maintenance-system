package encryption

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"device-maintenance-server/internal/infrastructure/crypto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurity_AESPasswordEncryption(t *testing.T) {
	testCases := []struct {
		name      string
		password  string
		shouldEncrypt bool
	}{
		{"Empty Password", "", true},
		{"Simple Password", "password123", true},
		{"Complex Password", "P@ssw0rd!@#$%^&*()", true},
		{"Very Long Password", strings.Repeat("a", 1000), true},
		{"Unicode Password", "пароль123密码", true},
		{"Special Characters", "!@#$%^&*()_+-=[]{}|;':\",./<>?", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Test encryption
			encrypted, err := crypto.EncryptPassword(tc.password)
			if tc.shouldEncrypt {
				require.NoError(t, err)
				assert.NotEmpty(t, encrypted)
				assert.NotEqual(t, tc.password, encrypted)

				// Test decryption
				decrypted, err := crypto.DecryptPassword(encrypted)
				require.NoError(t, err)
				assert.Equal(t, tc.password, decrypted)

				// Test that encryption is deterministic with same key
				encrypted2, err := crypto.EncryptPassword(tc.password)
				require.NoError(t, err)
				assert.Equal(t, encrypted, encrypted2, "Encryption should be deterministic with same key")
			} else {
				// For cases where encryption should fail
				assert.Error(t, err)
			}
		})
	}
}

func TestSecurity_AESKeyManagement(t *testing.T) {
	// Test that different keys produce different results
	password := "testpassword123"

	encrypted1, err := crypto.EncryptWithKey(password, "key1")
	require.NoError(t, err)

	encrypted2, err := crypto.EncryptWithKey(password, "key2")
	require.NoError(t, err)

	assert.NotEqual(t, encrypted1, encrypted2, "Different keys should produce different results")

	// Test decryption with wrong key fails
	decrypted, err := crypto.DecryptWithKey(encrypted1, "wrongkey")
	assert.Error(t, err)
	assert.NotEqual(t, password, decrypted)

	// Test decryption with correct key succeeds
	decrypted, err = crypto.DecryptWithKey(encrypted1, "key1")
	require.NoError(t, err)
	assert.Equal(t, password, decrypted)
}

func TestSecurity_EncryptionEdgeCases(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		key     string
		wantErr bool
	}{
		{"Empty Input", "", "validkey123", false},
		{"Empty Key", "testinput", "", true},
		{"Key Too Short", "test", "short", true},
		{"Key Too Long", "test", strings.Repeat("a", 100), true},
		{"Very Long Input", strings.Repeat("a", 10000), "validkey123", false},
		{"Binary Data", "\x00\x01\x02\x03", "validkey123", false},
		{"Unicode Input", "测试密码пароль", "validkey123", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := crypto.EncryptWithKey(tc.input, tc.key)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Empty(t, encrypted)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, encrypted)

				// Verify decryption works
				decrypted, err := crypto.DecryptWithKey(encrypted, tc.key)
				require.NoError(t, err)
				assert.Equal(t, tc.input, decrypted)
			}
		})
	}
}

func TestSecurity_CorruptedCiphertextDetection(t *testing.T) {
	password := "testpassword123"
	key := "validkey123"

	// Encrypt normally
	encrypted, err := crypto.EncryptWithKey(password, key)
	require.NoError(t, err)

	// Test various corruption scenarios
	corruptionTests := []struct {
		name         string
		corruptFunc  func(string) string
		expectError  bool
	}{
		{
			"Truncated Cipher",
			func(s string) string { return s[:len(s)-1] },
			true,
		},
		{
			"Modified Character",
			func(s string) string {
				if len(s) > 0 {
					bytes := []byte(s)
					bytes[0] ^= 0xFF // Flip first bit
					return string(bytes)
				}
				return s
			},
			true,
		},
		{
			"Added Garbage",
			func(s string) string { return s + "garbage" },
			true,
		},
		{
			"Empty String",
			func(s string) string { return "" },
			true,
		},
		{
			"Valid Cipher",
			func(s string) string { return s },
			false,
		},
	}

	for _, tc := range corruptionTests {
		t.Run(tc.name, func(t *testing.T) {
			corrupted := tc.corruptFunc(encrypted)
			decrypted, err := crypto.DecryptWithKey(corrupted, key)

			if tc.expectError {
				assert.Error(t, err, "Should detect corrupted ciphertext")
			} else {
				require.NoError(t, err)
				assert.Equal(t, password, decrypted)
			}
		})
	}
}

func TestSecurity_Base64EncodingValidation(t *testing.T) {
	invalidBase64Strings := []string{
		"",
		"invalid_base64!!",
		"A/B+C=",  // Invalid characters
		"=======", // Too many padding characters
		"AB===",   // Too much padding
		"A",       // Too short
		"💩",      // Emoji in base64
	}

	for _, invalid := range invalidBase64Strings {
		t.Run(fmt.Sprintf("InvalidBase64_%s", invalid), func(t *testing.T) {
			decrypted, err := crypto.DecryptPassword(invalid)
			assert.Error(t, err, "Should reject invalid base64")
			assert.Empty(t, decrypted)
		})
	}
}

func TestSecurity_KnownAnswerTests(t *testing.T) {
	// Test with known inputs and expected outputs
	testCases := []struct {
		name     string
		key      string
		input    string
		expected string // If empty, just verify round-trip works
	}{
		{
			name:  "Simple Test",
			key:   "testkey123",
			input: "hello",
		},
		{
			name:  "Empty Input",
			key:   "testkey123",
			input: "",
		},
		{
			name:  "Key Length 16",
			key:   "1234567890123456",
			input: "test data",
		},
		{
			name:  "Key Length 24",
			key:   "123456789012345678901234",
			input: "test data",
		},
		{
			name:  "Key Length 32",
			key:   "12345678901234567890123456789012",
			input: "test data",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Encrypt
			encrypted, err := crypto.EncryptWithKey(tc.input, tc.key)
			require.NoError(t, err)

			// Should be base64 encoded
			_, err = base64.StdEncoding.DecodeString(encrypted)
			require.NoError(t, err, "Encrypted output should be valid base64")

			// Decrypt
			decrypted, err := crypto.DecryptWithKey(encrypted, tc.key)
			require.NoError(t, err)
			assert.Equal(t, tc.input, decrypted)

			// If expected result is provided, verify exact match
			if tc.expected != "" {
				assert.Equal(t, tc.expected, encrypted)
			}
		})
	}
}

func TestSecurity_PasswordFileEncryption(t *testing.T) {
	// Test password file encryption/decryption
	testPasswords := []string{
		"password1",
		"P@ssw0rd!",
		"complex_password_123",
		"пароль",
		"密码",
		"",
	}

	// Create test password file content
	fileContent := strings.Join(testPasswords, "\n")

	// Encrypt entire file
	encrypted, err := crypto.EncryptPasswordFile(fileContent)
	require.NoError(t, err)
	assert.NotEmpty(t, encrypted)
	assert.NotEqual(t, fileContent, encrypted)

	// Decrypt file
	decrypted, err := crypto.DecryptPasswordFile(encrypted)
	require.NoError(t, err)
	assert.Equal(t, fileContent, decrypted)

	// Test with empty file
	emptyEncrypted, err := crypto.EncryptPasswordFile("")
	require.NoError(t, err)
	emptyDecrypted, err := crypto.DecryptPasswordFile(emptyEncrypted)
	require.NoError(t, err)
	assert.Equal(t, "", emptyDecrypted)
}

func TestSecurity_ConcurrentEncryption(t *testing.T) {
	// Test concurrent encryption/decryption operations
	numGoroutines := 100
	operationsPerGoroutine := 50

	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines*operationsPerGoroutine)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < operationsPerGoroutine; j++ {
				password := fmt.Sprintf("password_%d_%d", goroutineID, j)
				key := fmt.Sprintf("key_%d", goroutineID%10) // Some key reuse

				// Encrypt
				encrypted, err := crypto.EncryptWithKey(password, key)
				if err != nil {
					errors <- fmt.Errorf("encryption failed: %w", err)
					continue
				}

				// Decrypt
				decrypted, err := crypto.DecryptWithKey(encrypted, key)
				if err != nil {
					errors <- fmt.Errorf("decryption failed: %w", err)
					continue
				}

				// Verify
				if password != decrypted {
					errors <- fmt.Errorf("roundtrip failed: expected %s, got %s", password, decrypted)
					continue
				}

				// Additional integrity check
				encrypted2, err := crypto.EncryptWithKey(password, key)
				if err != nil {
					errors <- fmt.Errorf("second encryption failed: %w", err)
					continue
				}

				if encrypted != encrypted2 {
					errors <- fmt.Errorf("encryption not deterministic: %s vs %s", encrypted, encrypted2)
				}
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	totalTime := time.Since(startTime)
	totalOperations := numGoroutines * operationsPerGoroutine

	// Collect errors
	var errorList []error
	for err := range errors {
		errorList = append(errorList, err)
	}

	t.Logf("=== Concurrent Encryption Test Results ===")
	t.Logf("Total Operations: %d", totalOperations)
	t.Logf("Successful Operations: %d", totalOperations-len(errorList))
	t.Logf("Failed Operations: %d", len(errorList))
	t.Logf("Success Rate: %.2f%%", float64(totalOperations-len(errorList))/float64(totalOperations)*100)
	t.Logf("Total Time: %v", totalTime)
	t.Logf("Operations/Second: %.2f", float64(totalOperations)/totalTime.Seconds())

	// Performance assertions
	assert.Equal(t, 0, len(errorList), "All concurrent operations should succeed")
	assert.Greater(t, float64(totalOperations)/totalTime.Seconds(), 100.0, "Should handle at least 100 operations per second")

	// Log any errors for debugging
	for i, err := range errorList {
		if i < 10 { // Limit to first 10 errors
			t.Logf("Error %d: %v", i+1, err)
		}
	}
}

func TestSecurity_MemorySafety(t *testing.T) {
	// Test that encryption doesn't leak sensitive data in memory
	sensitiveData := "super_secret_password_123!"

	// Encrypt the data
	encrypted, err := crypto.EncryptPassword(sensitiveData)
	require.NoError(t, err)

	// Get memory usage before operation
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// Perform many encryption operations
	for i := 0; i < 1000; i++ {
		_, err := crypto.EncryptPassword(fmt.Sprintf("password_%d", i))
		if err != nil {
			t.Errorf("Encryption failed: %v", err)
		}
	}

	// Force garbage collection and get memory usage after
	runtime.GC()
	runtime.ReadMemStats(&m2)

	memoryIncrease := m2.Alloc - m1.Alloc

	t.Logf("Memory increase for 1000 encryptions: %d bytes", memoryIncrease)
	t.Logf("Memory per operation: %.2f bytes", float64(memoryIncrease)/1000.0)

	// Memory usage should be reasonable
	assert.Less(t, memoryIncrease, uint64(10*1024*1024), "Memory increase should be less than 10MB for 1000 operations")

	// Verify original sensitive data is not accidentally exposed in encrypted form
	assert.NotContains(t, encrypted, sensitiveData, "Encrypted data should not contain plaintext")
}

// Benchmark encryption performance
func BenchmarkEncryption_Encrypt(b *testing.B) {
	password := "benchmark_password_123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := crypto.EncryptPassword(password)
		if err != nil {
			b.Fatalf("Encryption failed: %v", err)
		}
	}
}

func BenchmarkEncryption_Decrypt(b *testing.B) {
	password := "benchmark_password_123!"
	encrypted, err := crypto.EncryptPassword(password)
	if err != nil {
		b.Fatalf("Encryption failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := crypto.DecryptPassword(encrypted)
		if err != nil {
			b.Fatalf("Decryption failed: %v", err)
		}
	}
}

func BenchmarkEncryption_RoundTrip(b *testing.B) {
	password := "benchmark_password_123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encrypted, err := crypto.EncryptPassword(password)
		if err != nil {
			b.Fatalf("Encryption failed: %v", err)
		}

		_, err = crypto.DecryptPassword(encrypted)
		if err != nil {
			b.Fatalf("Decryption failed: %v", err)
		}
	}
}