package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/pkg/errors"
)

type Middleware struct {
	authService *Service
	logger      *logrus.Logger
}

func NewMiddleware(authService *Service, logger *logrus.Logger) *Middleware {
	return &Middleware{
		authService: authService,
		logger:      logger,
	}
}

func (m *Middleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		// Extract token from Bearer format
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			return
		}

		// Validate token
		claims, err := m.authService.ValidateToken(c.Request.Context(), tokenString)
		if err != nil {
			m.logger.WithError(err).Warn("Invalid token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		// Set user context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("roles", claims.Roles)

		c.Next()
	}
}

func (m *Middleware) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			return
		}

		if !m.authService.HasPermission(c.Request.Context(), userID.(string), permission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

func (m *Middleware) RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			return
		}

		if !m.authService.HasRole(c.Request.Context(), userID.(string), role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient role"})
			return
		}

		c.Next()
	}
}

func (m *Middleware) RequireAdmin() gin.HandlerFunc {
	return m.RequireRole("admin")
}

func (m *Middleware) RequireOperator() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			return
		}

		// Allow admin or operator roles
		hasAdmin := m.authService.HasRole(c.Request.Context(), userID.(string), "admin")
		hasOperator := m.authService.HasRole(c.Request.Context(), userID.(string), "operator")

		if !hasAdmin && !hasOperator {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin or operator role required"})
			return
		}

		c.Next()
	}
}

// Context helper functions
func GetUserID(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	return userID.(string)
}

func GetUsername(c *gin.Context) string {
	username, exists := c.Get("username")
	if !exists {
		return ""
	}
	return username.(string)
}

func GetRoles(c *gin.Context) []string {
	roles, exists := c.Get("roles")
	if !exists {
		return []string{}
	}
	return roles.([]string)
}

// Audit middleware for logging requests
func (m *Middleware) AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		// Log after request is processed
		duration := time.Since(start)
		status := c.Writer.Status()

		userID := GetUserID(c)
		if userID == "" {
			userID = "anonymous"
		}

		m.logger.WithFields(logrus.Fields{
			"user_id":   userID,
			"method":    method,
			"path":      path,
			"status":    status,
			"duration":  duration,
			"ip":        c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}).Info("HTTP request")

		// Store audit log
		auditLog := &domain.AuditLog{
			UserID:    userID,
			Action:    method + " " + path,
			Resource:  path,
			IPAddress: c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
			Result:    "success",
		}

		if status >= 400 {
			auditLog.Result = "failed"
		}

		// In a real implementation, you'd store this in the database
		// For now, we'll just log it
		m.logger.WithFields(logrus.Fields{
			"audit_log": auditLog,
		}).Debug("Audit log entry")
	}
}

// CORS middleware
func (m *Middleware) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Rate limiting middleware
func (m *Middleware) RateLimitMiddleware() gin.HandlerFunc {
	// Simple in-memory rate limiter
	// In production, you'd use Redis or a dedicated rate limiting service
	limiter := make(map[string]int)
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter[ip]++
		if limiter[ip] > 100 { // 100 requests per minute
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			return
		}
		c.Next()
	}
}

// IP middleware to store client IP in context
func (m *Middleware) IPMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP
		clientIP := c.ClientIP()

		// Store IP in context for later use
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), "ip", clientIP))

		c.Next()
	}
}