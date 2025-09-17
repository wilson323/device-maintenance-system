package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/pkg/errors"
)

type Service struct {
	userRepo    UserRepository
	logger      *logrus.Logger
	cache       *cache.Cache
	jwtSecret   string
	jwtExpiry   time.Duration
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter UserFilter) ([]*domain.User, int64, error)
}

type UserFilter struct {
	Search  string
	Active  *bool
	Role    string
	Offset  int
	Limit   int
	SortBy  string
	SortDir string
}

type Claims struct {
	UserID   string   `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

func NewService(
	userRepo UserRepository,
	logger *logrus.Logger,
	cache *cache.Cache,
	jwtSecret string,
	jwtExpiry time.Duration,
) *Service {
	return &Service{
		userRepo:  userRepo,
		logger:    logger,
		cache:     cache,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

func (s *Service) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	// Check if user already exists
	if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
		return nil, errors.ErrUserExists
	}

	if _, err := s.userRepo.GetByEmail(ctx, req.Email); err == nil {
		return nil, errors.ErrUserExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.Wrap(err, "failed to hash password")
	}

	// Create user
	user := &domain.User{
		ID:        uuid.New().String(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  string(hashedPassword),
		FullName:  req.FullName,
		Roles:     []string{"user"}, // Default role
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.Wrap(err, "failed to create user")
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	}).Info("User registered successfully")

	return user, nil
}

func (s *Service) Login(ctx context.Context, req *domain.LoginRequest) (*domain.LoginResponse, error) {
	// Get user by username
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		s.logger.WithField("username", req.Username).Warn("Login failed: user not found")
		return nil, errors.ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive {
		s.logger.WithField("username", req.Username).Warn("Login failed: user is inactive")
		return nil, errors.ErrInvalidCredentials
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		s.logger.WithField("username", req.Username).Warn("Login failed: invalid password")
		return nil, errors.ErrInvalidCredentials
	}

	// Generate tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate tokens")
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.WithError(err).Error("Failed to update last login")
	}

	// Cache user session
	sessionKey := cache.UserSessionKey(user.ID)
	sessionData := map[string]interface{}{
		"user_id":     user.ID,
		"username":    user.Username,
		"roles":       user.Roles,
		"last_login":  now,
		"access_token": accessToken,
	}
	s.cache.SetJSON(ctx, sessionKey, sessionData, s.jwtExpiry)

	s.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
		"ip":       ctx.Value("ip"),
	}).Info("User logged in successfully")

	return &domain.LoginResponse{
		Token:     accessToken,
		ExpiresIn: int64(s.jwtExpiry.Seconds()),
		User:      user,
	}, nil
}

func (s *Service) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	// Parse token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, errors.Wrap(err, "failed to parse token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.ErrInvalidToken
	}

	// Check if token is expired
	if claims.ExpiresAt.Before(time.Now()) {
		return nil, errors.ErrTokenExpired
	}

	return claims, nil
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*domain.RefreshTokenResponse, error) {
	// Validate refresh token (in a real implementation, you'd have a separate refresh token store)
	// For now, we'll validate it as a regular token with longer expiry
	claims, err := s.ValidateToken(ctx, refreshToken)
	if err != nil {
		return nil, errors.Wrap(err, "invalid refresh token")
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "user not found")
	}

	// Generate new access token
	accessToken, _, err := s.generateTokens(user)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate new access token")
	}

	return &domain.RefreshTokenResponse{
		Token:     accessToken,
		ExpiresIn: int64(s.jwtExpiry.Seconds()),
	}, nil
}

func (s *Service) Logout(ctx context.Context, userID string) error {
	// Remove user session from cache
	sessionKey := cache.UserSessionKey(userID)
	if err := s.cache.Delete(ctx, sessionKey); err != nil {
		s.logger.WithError(err).Error("Failed to remove user session from cache")
	}

	s.logger.WithField("user_id", userID).Info("User logged out successfully")
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, userID string, req *domain.ChangePasswordRequest) error {
	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.Wrap(err, "user not found")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.ErrInvalidCredentials
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.Wrap(err, "failed to hash new password")
	}

	// Update password
	user.Password = string(hashedPassword)
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.Wrap(err, "failed to update password")
	}

	// Invalidate all sessions
	s.logoutAllSessions(ctx, userID)

	s.logger.WithField("user_id", userID).Info("Password changed successfully")
	return nil
}

func (s *Service) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *Service) UpdateUser(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}

func (s *Service) DeleteUser(ctx context.Context, id string) error {
	// Invalidate all sessions
	s.logoutAllSessions(ctx, id)

	return s.userRepo.Delete(ctx, id)
}

func (s *Service) ListUsers(ctx context.Context, filter UserFilter) ([]*domain.User, int64, error) {
	return s.userRepo.List(ctx, filter)
}

func (s *Service) HasPermission(ctx context.Context, userID string, permission string) bool {
	// Get user permissions from cache
	permissionsKey := cache.UserPermissionsKey(userID)
	cachedPerms, err := s.cache.Get(ctx, permissionsKey)
	if err == nil {
		// Check if permission exists in cached permissions
		return s.hasPermissionInList(cachedPerms, permission)
	}

	// Cache miss, get user from database
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return false
	}

	// Calculate user permissions
	permissions := s.calculatePermissions(user.Roles)

	// Cache permissions
	s.cache.Set(ctx, permissionsKey, permissions, time.Hour)

	return s.hasPermissionInList(permissions, permission)
}

func (s *Service) HasRole(ctx context.Context, userID string, role string) bool {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return false
	}

	for _, r := range user.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func (s *Service) generateTokens(user *domain.User) (string, string, error) {
	// Generate access token
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	// Generate refresh token
	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *Service) generateAccessToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Roles:    user.Roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.jwtExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "device-maintenance-server",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *Service) generateRefreshToken(user *domain.User) (string, error) {
	// Generate a random refresh token
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *Service) calculatePermissions(roles []string) string {
	// In a real implementation, you'd fetch permissions from the database
	// For now, we'll use a simple mapping
	permissionMap := map[string][]string{
		"admin":   {"device:read", "device:write", "device:delete", "command:execute", "command:read", "user:read", "user:write", "admin:read", "admin:write"},
		"operator": {"device:read", "device:write", "command:execute", "command:read"},
		"viewer":   {"device:read", "command:read"},
		"user":     {"device:read", "command:read"},
	}

	var permissions []string
	for _, role := range roles {
		if perms, ok := permissionMap[role]; ok {
			permissions = append(permissions, perms...)
		}
	}

	// Remove duplicates
	permMap := make(map[string]bool)
	for _, perm := range permissions {
		permMap[perm] = true
	}

	result := ""
	for perm := range permMap {
		if result != "" {
			result += ","
		}
		result += perm
	}

	return result
}

func (s *Service) hasPermissionInList(permissions string, permission string) bool {
	// Simple string matching - in production you'd use a more sophisticated approach
	return permissions == permission ||
		   (len(permissions) > len(permission) &&
		    (permissions[:len(permission)+1] == permission+"," ||
		     permissions[len(permissions)-len(permission)-1:] == ","+permission ||
		     permissions[len(permission)+1:] == permission))
}

func (s *Service) logoutAllSessions(ctx context.Context, userID string) {
	// Remove user session from cache
	sessionKey := cache.UserSessionKey(userID)
	s.cache.Delete(ctx, sessionKey)

	// Remove user permissions from cache
	permissionsKey := cache.UserPermissionsKey(userID)
	s.cache.Delete(ctx, permissionsKey)
}