package rest

import (
	"github.com/gin-gonic/gin"

	"device-maintenance-server/internal/service/auth"
)

func (h *Handlers) RegisterRoutes(router *gin.Engine) {
	// Health check
	router.GET("/health", h.Health)
	router.GET("/ready", h.Health)

	// Public routes
	public := router.Group("/api/v1")
	{
		public.POST("/auth/login", h.Login)
		public.POST("/auth/register", h.Register)
		public.POST("/auth/refresh", h.RefreshToken)
	}

	// Protected routes
	protected := router.Group("/api/v1")
	protected.Use(h.authMW.AuthMiddleware())
	{
		// Authentication routes
		auth := protected.Group("/auth")
		{
			auth.POST("/logout", h.authMW.AuthMiddleware(), h.Logout)
			auth.POST("/change-password", h.ChangePassword)
			auth.GET("/profile", h.GetProfile)
		}

		// Device routes
		devices := protected.Group("/devices")
		{
			devices.GET("", h.authMW.RequirePermission("device:read"), h.ListDevices)
			devices.POST("", h.authMW.RequirePermission("device:write"), h.ConnectDevice)
			devices.GET("/:id", h.authMW.RequirePermission("device:read"), h.GetDevice)
			devices.DELETE("/:id", h.authMW.RequirePermission("device:write"), h.DisconnectDevice)
			devices.GET("/:id/status", h.authMW.RequirePermission("device:read"), h.GetDeviceStatus)

			// Command routes
			devices.POST("/:id/commands", h.authMW.RequirePermission("command:execute"), h.ExecuteCommand)
			devices.GET("/:id/commands", h.authMW.RequirePermission("command:read"), h.ListCommands)
		}

		// Command routes
		commands := protected.Group("/commands")
		{
			commands.GET("", h.authMW.RequirePermission("command:read"), h.ListCommands)
			commands.GET("/:id", h.authMW.RequirePermission("command:read"), h.GetCommand)
			commands.DELETE("/:id", h.authMW.RequirePermission("command:execute"), h.CancelCommand)
			commands.POST("/batch", h.authMW.RequirePermission("command:execute"), h.BatchExecuteCommand)
		}

		// Admin routes
		admin := protected.Group("/admin")
		admin.Use(h.authMW.RequireAdmin())
		{
			admin.GET("/users", h.ListUsers)
			admin.GET("/users/:id", h.GetUser)
			admin.PUT("/users/:id", h.UpdateUser)
			admin.DELETE("/users/:id", h.DeleteUser)
		}

		// Dashboard routes
		protected.GET("/dashboard/stats", h.authMW.RequirePermission("device:read"), h.GetDashboardStats)
	}

	// Apply global middleware
	router.Use(h.authMW.CORSMiddleware())
	router.Use(h.authMW.AuditMiddleware())
	router.Use(h.authMW.IPMiddleware())
}

// Helper function to setup routes with middleware
func (h *Handlers) SetupRoutes() *gin.Engine {
	// Set Gin mode
	if gin.Mode() == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Use recovery middleware
	router.Use(gin.Recovery())

	// Use logger middleware
	router.Use(gin.Logger())

	// Register all routes
	h.RegisterRoutes(router)

	return router
}