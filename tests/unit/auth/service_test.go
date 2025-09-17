package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/service/auth"
	repoMock "device-maintenance-server/internal/repository/mock"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthService_Login_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	expectedUser := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Email:    "test@example.com",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "testpass").Return(expectedUser, nil)

	// Act
	response, err := service.Login(context.Background(), loginReq)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.NotEmpty(t, response.Token)
	assert.Equal(t, expectedUser, response.User)
	assert.True(t, response.ExpiresAt > time.Now().Unix())

	// Verify token
	token, err := jwt.Parse(response.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte("test-secret"), nil
	})

	assert.NoError(t, err)
	assert.True(t, token.Valid)

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		assert.Equal(t, "user-1", claims["user_id"])
		assert.Equal(t, "testuser", claims["username"])
		assert.Contains(t, claims["roles"], "admin")
	}

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "wrongpass",
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "wrongpass").
		Return(nil, errors.New("invalid credentials"))

	// Act
	response, err := service.Login(context.Background(), loginReq)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	loginReq := &domain.LoginRequest{
		Username: "inactiveuser",
		Password: "testpass",
	}

	inactiveUser := &domain.User{
		ID:       "user-2",
		Username: "inactiveuser",
		IsActive: false,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "inactiveuser", "testpass").
		Return(inactiveUser, nil)

	// Act
	response, err := service.Login(context.Background(), loginReq)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, "user account is inactive", err.Error())
	assert.Nil(t, response)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_ValidateToken_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	// Generate a valid token
	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	expectedUser := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "testpass").Return(expectedUser, nil)

	response, err := service.Login(context.Background(), loginReq)
	assert.NoError(t, err)

	// Reset mock for next call
	mockRepo.ExpectedCalls = nil

	// Act
	claims, err := service.ValidateToken(response.Token)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, "user-1", claims.UserID)
	assert.Equal(t, "testuser", claims.Username)
	assert.Contains(t, claims.Roles, "admin")
}

func TestAuthService_ValidateToken_InvalidToken(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	invalidToken := "invalid.jwt.token"

	// Act
	claims, err := service.ValidateToken(invalidToken)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "invalid token")
}

func TestAuthService_ValidateToken_ExpiredToken(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", -time.Hour) // Already expired

	// Generate an expired token
	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	expectedUser := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "testpass").Return(expectedUser, nil)

	response, err := service.Login(context.Background(), loginReq)
	assert.NoError(t, err)

	// Act
	claims, err := service.ValidateToken(response.Token)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "token is expired")
}

func TestAuthService_RefreshToken_Success(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	// Generate initial token
	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	expectedUser := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "testpass").Return(expectedUser, nil)
	mockRepo.On("GetByID", mock.Anything, "user-1").Return(expectedUser, nil)

	response, err := service.Login(context.Background(), loginReq)
	assert.NoError(t, err)

	// Act
	newToken, err := service.RefreshToken(context.Background(), response.Token)

	// Assert
	assert.NoError(t, err)
	assert.NotEmpty(t, newToken)
	assert.NotEqual(t, response.Token, newToken)

	// Verify new token
	token, err := jwt.Parse(newToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte("test-secret"), nil
	})

	assert.NoError(t, err)
	assert.True(t, token.Valid)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_InvalidOriginalToken(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	invalidToken := "invalid.jwt.token"

	// Act
	newToken, err := service.RefreshToken(context.Background(), invalidToken)

	// Assert
	assert.Error(t, err)
	assert.Empty(t, newToken)
	assert.Contains(t, err.Error(), "invalid token")
}

func TestAuthService_RefreshToken_UserNotFound(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	// Generate initial token
	loginReq := &domain.LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	expectedUser := &domain.User{
		ID:       "user-1",
		Username: "testuser",
		Role:     "admin",
		IsActive: true,
	}

	mockRepo.On("ValidateCredentials", mock.Anything, "testuser", "testpass").Return(expectedUser, nil)
	mockRepo.On("GetByID", mock.Anything, "user-1").Return(nil, errors.New("user not found"))

	response, err := service.Login(context.Background(), loginReq)
	assert.NoError(t, err)

	// Act
	newToken, err := service.RefreshToken(context.Background(), response.Token)

	// Assert
	assert.Error(t, err)
	assert.Empty(t, newToken)
	assert.Contains(t, err.Error(), "user not found")

	mockRepo.AssertExpectations(t)
}

func TestAuthService_HashPassword(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	password := "testpassword123"

	// Act
	hashedPassword, err := service.HashPassword(password)

	// Assert
	assert.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)
	assert.NotEqual(t, password, hashedPassword)
}

func TestAuthService_CheckPassword(t *testing.T) {
	// Arrange
	mockRepo := new(repoMock.UserRepository)
	service := auth.NewService(mockRepo, "test-secret", time.Hour)

	password := "testpassword123"
	hashedPassword, err := service.HashPassword(password)
	assert.NoError(t, err)

	// Act & Assert
	assert.True(t, service.CheckPassword(password, hashedPassword))
	assert.False(t, service.CheckPassword("wrongpassword", hashedPassword))
	assert.False(t, service.CheckPassword("", hashedPassword))
	assert.False(t, service.CheckPassword(password, ""))
}