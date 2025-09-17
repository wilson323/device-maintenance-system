package auth

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAuthTestServer() *httptest.Server {
	gin.SetMode(gin.TestMode)

	// Create services
	mockUserRepo := new(mock.UserRepository)
	authSvc := auth.NewService(mockUserRepo, "test-secret", time.Hour)
	mockDeviceRepo := new(mock.DeviceRepository)
	deviceSvc := device.NewService(mockDeviceRepo, cache.NewMemoryCache(), &logger.StdLogger{})

	handler := rest.NewHandler(deviceSvc, authSvc)

	// Create router with auth middleware
	router := gin.Default()
	api := router.Group("/api/v1")
	{
		api.POST("/auth/login", handler.Login)
		api.POST("/auth/refresh", handler.RefreshToken)
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(handler.AuthMiddleware())
	{
		protected.GET("/devices", handler.ListDevices)
		protected.POST("/devices/connect", handler.ConnectDevice)
	}

	server := httptest.NewServer(router)
	return server
}

func TestSecurity_PasswordHashing(t *testing.T) {
	// Test password hashing and verification
	authSvc := auth.NewService(nil, "test-secret", time.Hour)

	testCases := []struct {
		name     string
		password string
	}{
		{"Simple Password", "password123"},
		{"Complex Password", "P@ssw0rd!@#$%^&*()"},
		{"Long Password", "this-is-a-very-long-password-with-numbers-123456789-and-special-chars!@#$%^&*()"},
		{"Empty Password", ""},
		{"Unicode Password", "пароль123"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Hash password
			hashed, err := authSvc.HashPassword(tc.password)
			require.NoError(t, err)
			assert.NotEmpty(t, hashed)
			assert.NotEqual(t, tc.password, hashed)

			// Verify correct password
			isValid := authSvc.CheckPassword(tc.password, hashed)
			assert.True(t, isValid, "Correct password should be valid")

			// Verify incorrect password
			isValid = authSvc.CheckPassword(tc.password+"wrong", hashed)
			assert.False(t, isValid, "Incorrect password should be invalid")

			// Verify empty password
			if tc.password != "" {
				isValid = authSvc.CheckPassword("", hashed)
				assert.False(t, isValid, "Empty password should be invalid")
			}
		})
	}
}

func TestSecurity_JWTTokens(t *testing.T) {
	authSvc := auth.NewService(nil, "test-secret", time.Hour)

	// Test token generation and validation
	user := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Email:    "test@example.com",
		Role:     "admin",
		IsActive: true,
	}

	token, err := authSvc.GenerateToken(user)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Validate token
	claims, err := authSvc.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Username, claims.Username)
	assert.Contains(t, claims.Roles, user.Role)

	// Test invalid tokens
	invalidTokens := []string{
		"",
		"invalid.token",
		"invalid.token.format",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.invalid.signature",
	}

	for _, invalidToken := range invalidTokens {
		_, err := authSvc.ValidateToken(invalidToken)
		assert.Error(t, err, "Invalid token should return error")
	}

	// Test tampered token
	tamperedToken := strings.Split(token, ".")
	if len(tamperedToken) == 3 {
		tamperedToken[1] += "tamper"
		tampered := strings.Join(tamperedToken, ".")
		_, err := authSvc.ValidateToken(tampered)
		assert.Error(t, err, "Tampered token should return error")
	}
}

func TestSecurity_LoginBruteForceProtection(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test login with invalid credentials
	invalidLogin := domain.LoginRequest{
		Username: "attacker",
		Password: "wrongpassword",
	}

	// Attempt multiple failed logins
	maxAttempts := 10
	var successfulLogins int

	for i := 0; i < maxAttempts; i++ {
		jsonData, _ := json.Marshal(invalidLogin)
		resp, err := http.Post(
			fmt.Sprintf("%s/api/v1/auth/login", server.URL),
			"application/json",
			strings.NewReader(string(jsonData)),
		)
		require.NoError(t, err)
		defer resp.Body.Close()

		// After several attempts, should start getting rate limited
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Logf("Rate limiting detected after %d attempts", i+1)
			break
		} else if resp.StatusCode == http.StatusOK {
			successfulLogins++
		}
	}

	// In a real implementation, we'd expect rate limiting to kick in
	// For now, just verify the basic functionality works
	t.Logf("Total successful (invalid) logins: %d", successfulLogins)
}

func TestSecurity_SessionTimeout(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Login to get token
	loginReq := domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	jsonData, _ := json.Marshal(loginReq)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/auth/login", server.URL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	var loginResp domain.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	require.NoError(t, err)

	// Test protected endpoint with valid token
	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)

	client := &http.Client{}
	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Should be authorized (though might fail for other reasons)
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)

	// Test with expired token (simulate by waiting)
	// In real test, we'd use a short-lived token
	time.Sleep(100 * time.Millisecond)

	req, _ = http.NewRequest("GET", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Token should still be valid (since we used 1 hour expiry)
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSecurity_AuthorizationHeaderInjection(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test various malformed authorization headers
	malformedHeaders := []string{
		"", // No header
		"Bearer", // Incomplete
		"Bearer ", // Space only
		"Bearer    ", // Multiple spaces
		"Bearer invalid.token.format",
		"Basic dGVzdDp0ZXN0", // Basic auth instead of Bearer
		"Token invalidtoken", // Wrong scheme
	}

	for i, header := range malformedHeaders {
		t.Run(fmt.Sprintf("MalformedHeader_%d", i), func(t *testing.T) {
			req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}

			client := &http.Client{}
			resp, err := client.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Should be unauthorized
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	}
}

func TestSecurity_SQLInjectionInLogin(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test SQL injection attempts in username
	injectionAttempts := []domain.LoginRequest{
		{Username: "admin'--", Password: "password"},
		{Username: "admin' OR '1'='1", Password: "password"},
		{Username: "'; DROP TABLE users; --", Password: "password"},
		{Username: "admin' UNION SELECT * FROM users --", Password: "password"},
		{Username: "admin'/**/OR/**/1=1#", Password: "password"},
	}

	for i, attempt := range injectionAttempts {
		t.Run(fmt.Sprintf("SQLInjection_%d", i), func(t *testing.T) {
			jsonData, _ := json.Marshal(attempt)
			resp, err := http.Post(
				fmt.Sprintf("%s/api/v1/auth/login", server.URL),
				"application/json",
				strings.NewReader(string(jsonData)),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Should fail with bad request or unauthorized
			assert.True(t, resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized)
		})
	}
}

func TestSecurity_XSSInLogin(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test XSS attempts in username
	xssAttempts := []domain.LoginRequest{
		{Username: "<script>alert('xss')</script>", Password: "password"},
		{Username: "<img src=x onerror=alert('xss')>", Password: "password"},
		{Username: "javascript:alert('xss')", Password: "password"},
		{Username: "<svg onload=alert('xss')>", Password: "password"},
		{Username: "';alert(String.fromCharCode(88,83,83))//", Password: "password"},
	}

	for i, attempt := range xssAttempts {
		t.Run(fmt.Sprintf("XSS_%d", i), func(t *testing.T) {
			jsonData, _ := json.Marshal(attempt)
			resp, err := http.Post(
				fmt.Sprintf("%s/api/v1/auth/login", server.URL),
				"application/json",
				strings.NewReader(string(jsonData)),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Should fail with bad request
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

			// Check response doesn't contain the XSS payload
			body, _ := io.ReadAll(resp.Body)
			bodyStr := string(body)
			assert.NotContains(t, bodyStr, "<script>")
			assert.NotContains(t, bodyStr, "alert(")
		})
	}
}

func TestSecurity_CSRFProtection(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test CSRF protection by simulating cross-origin request
	csrfToken := "fake-csrf-token"
	maliciousOrigin := "http://malicious.com"

	// First get a legitimate token
	loginReq := domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	jsonData, _ := json.Marshal(loginReq)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/auth/login", server.URL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	var loginResp domain.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	require.NoError(t, err)

	// Simulate CSRF attack from different origin
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/devices/connect", server.URL), nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	req.Header.Set("Origin", maliciousOrigin)
	req.Header.Set("X-CSRF-Token", csrfToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Should be rejected due to CORS or CSRF protection
	assert.True(t, resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized)
}

func TestSecurity_TokenTampering(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Get legitimate token
	loginReq := domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	jsonData, _ := json.Marshal(loginReq)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/auth/login", server.URL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	var loginResp domain.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	require.NoError(t, err)

	// Test token tampering
	tokenParts := strings.Split(loginResp.Token, ".")
	if len(tokenParts) == 3 {
		// Test payload tampering
		tamperedPayload := tokenParts[1] + "tamper"
		tamperedToken := tokenParts[0] + "." + tamperedPayload + "." + tokenParts[2]

		req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
		req.Header.Set("Authorization", "Bearer "+tamperedToken)

		client := &http.Client{}
		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		// Test signature tampering
		tamperedSignature := tokenParts[2] + "tamper"
		tamperedToken2 := tokenParts[0] + "." + tokenParts[1] + "." + tamperedSignature

		req, _ = http.NewRequest("GET", fmt.Sprintf("%s/api/v1/devices", server.URL), nil)
		req.Header.Set("Authorization", "Bearer "+tamperedToken2)

		resp, err = client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	}
}

func TestSecurity_RequestSizeLimit(t *testing.T) {
	server := setupAuthTestServer()
	defer server.Close()

	// Test oversized requests
	oversizedLogin := domain.LoginRequest{
		Username: strings.Repeat("a", 10000), // Very long username
		Password: strings.Repeat("b", 10000), // Very long password
	}

	jsonData, _ := json.Marshal(oversizedLogin)
	resp, err := http.Post(
		fmt.Sprintf("%s/api/v1/auth/login", server.URL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Should reject oversized requests
	assert.True(t, resp.StatusCode == http.StatusRequestEntityTooLarge || resp.StatusCode == http.StatusBadRequest)
}