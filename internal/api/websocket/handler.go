package websocket

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/service/auth"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

type Handler struct {
	hub     *Hub
	logger  *logrus.Logger
	authSvc *auth.Service
}

func NewHandler(hub *Hub, logger *logrus.Logger, authSvc *auth.Service) *Handler {
	return &Handler{
		hub:     hub,
		logger:  logger,
		authSvc: authSvc,
	}
}

func (h *Handler) HandleWebSocket(c *gin.Context) {
	// Get token from query parameter or header
	token := c.Query("token")
	if token == "" {
		token = c.GetHeader("Authorization")
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
	}

	if token == "" {
		h.logger.Warn("WebSocket connection attempt without token")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return
	}

	// Validate token
	claims, err := h.authSvc.ValidateToken(c.Request.Context(), token)
	if err != nil {
		h.logger.WithError(err).Warn("Invalid token for WebSocket connection")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.WithError(err).Error("Failed to upgrade connection")
		return
	}

	// Create new client
	client := NewClient(h.hub, conn, claims.UserID)
	h.hub.RegisterClient(client)

	// Store client info in context
	c.Set("client", client)
	c.Set("user_id", claims.UserID)
	c.Set("username", claims.Username)

	// Start client pumps
	go client.WritePump()
	go client.ReadPump()

	h.logger.WithFields(logrus.Fields{
		"user_id":  claims.UserID,
		"username": claims.Username,
	}).Info("WebSocket connection established")
}

// Event handlers for real-time updates
func (h *Handler) HandleDeviceConnected(deviceID, deviceIP string) {
	message := &Message{
		Type: "device_connected",
		Payload: map[string]interface{}{
			"device_id": deviceID,
			"ip":        deviceIP,
			"status":    "online",
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("devices", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
}

func (h *Handler) HandleDeviceDisconnected(deviceID string) {
	message := &Message{
		Type: "device_disconnected",
		Payload: map[string]interface{}{
			"device_id": deviceID,
			"status":    "offline",
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("devices", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
}

func (h *Handler) HandleCommandStarted(commandID, deviceID, command string) {
	message := &Message{
		Type: "command_started",
		Payload: map[string]interface{}{
			"command_id": commandID,
			"device_id":  deviceID,
			"command":    command,
			"status":     "running",
			"timestamp":  time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("commands", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
	h.hub.BroadcastToRoom("command:"+commandID, message)
}

func (h *Handler) HandleCommandProgress(commandID, deviceID, output string) {
	message := &Message{
		Type: "command_progress",
		Payload: map[string]interface{}{
			"command_id": commandID,
			"device_id":  deviceID,
			"output":     output,
			"timestamp":  time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("command:"+commandID, message)
}

func (h *Handler) HandleCommandCompleted(commandID, deviceID, command string, exitCode int, duration int64) {
	message := &Message{
		Type: "command_completed",
		Payload: map[string]interface{}{
			"command_id": commandID,
			"device_id":  deviceID,
			"command":    command,
			"exit_code":  exitCode,
			"duration":   duration,
			"status":     "completed",
			"timestamp":  time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("commands", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
	h.hub.BroadcastToRoom("command:"+commandID, message)
}

func (h *Handler) HandleCommandFailed(commandID, deviceID, command, errorMsg string) {
	message := &Message{
		Type: "command_failed",
		Payload: map[string]interface{}{
			"command_id": commandID,
			"device_id":  deviceID,
			"command":    command,
			"error":      errorMsg,
			"status":     "failed",
			"timestamp":  time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("commands", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
	h.hub.BroadcastToRoom("command:"+commandID, message)
}

func (h *Handler) HandleDeviceMetricsUpdated(deviceID string, metrics map[string]interface{}) {
	message := &Message{
		Type: "device_metrics_updated",
		Payload: map[string]interface{}{
			"device_id": deviceID,
			"metrics":   metrics,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("devices", message)
	h.hub.BroadcastToRoom("device:"+deviceID, message)
}

func (h *Handler) HandleUserLoggedIn(userID, username string) {
	message := &Message{
		Type: "user_logged_in",
		Payload: map[string]interface{}{
			"user_id":  userID,
			"username": username,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("users", message)
}

func (h *Handler) HandleUserLoggedOut(userID string) {
	message := &Message{
		Type: "user_logged_out",
		Payload: map[string]interface{}{
			"user_id":  userID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.BroadcastToRoom("users", message)
}

// Helper function to broadcast system notifications
func (h *Handler) BroadcastSystemNotification(level, title, message string) {
	notification := &Message{
		Type: "system_notification",
		Payload: map[string]interface{}{
			"level":     level,
			"title":     title,
			"message":   message,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	h.hub.Broadcast(notification)
}

// Helper function to get hub statistics
func (h *Handler) GetHubStats(c *gin.Context) {
	stats := h.hub.GetStats()
	c.JSON(http.StatusOK, stats)
}

// Middleware to check if user has access to a specific device
func (h *Handler) DeviceAccessMiddleware(deviceIDParam string) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param(deviceIDParam)
		if deviceID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "device ID required"})
			c.Abort()
			return
		}

		userID := auth.GetUserID(c)
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Check if user has permission to access this device
		// In a real implementation, you'd check device ownership or permissions
		// For now, we'll allow access
		c.Set("device_id", deviceID)
		c.Next()
	}
}