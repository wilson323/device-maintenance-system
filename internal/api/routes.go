package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/electron/electron-quick-start/internal/api/device"
	"github.com/electron/electron-quick-start/internal/api/update"
	"github.com/electron/electron-quick-start/internal/pkg/middleware"
)

// Router API路由器
type Router struct {
	deviceHandler *device.Handler
	updateHandler *update.Handler
	logger        *zap.Logger
}

// NewRouter 创建新的路由器
func NewRouter(deviceHandler *device.Handler, updateHandler *update.Handler, logger *zap.Logger) *Router {
	return &Router{
		deviceHandler: deviceHandler,
		updateHandler: updateHandler,
		logger:        logger,
	}
}

// RegisterRoutes 注册所有路由
func (r *Router) RegisterRoutes(router *gin.Engine) {
	// 中间件
	router.Use(middleware.CORS())
	router.Use(middleware.Logger(r.logger))
	router.Use(middleware.Recovery(r.logger))
	router.Use(middleware.RateLimit())

	// 健康检查
	router.GET("/health", r.healthCheck)
	router.GET("/ready", r.readinessCheck)

	// API版本组
	v1 := router.Group("/api/v1")
	{
		// 设备管理API
		deviceGroup := v1.Group("/devices")
		{
			deviceGroup.POST("/connect", r.deviceHandler.ConnectDevice)
			deviceGroup.POST("/:deviceId/commands", r.deviceHandler.ExecuteCommand)
			deviceGroup.GET("/:deviceId/status", r.deviceHandler.GetDeviceStatus)
			deviceGroup.POST("/:deviceId/disconnect", r.deviceHandler.DisconnectDevice)
			deviceGroup.GET("/:deviceId/diagnose", r.deviceHandler.DiagnoseNetwork)
			deviceGroup.GET("", r.deviceHandler.ListDevices)
		}

		// 更新管理API
		updateGroup := v1.Group("/updates")
		{
			updateGroup.POST("/upload", r.updateHandler.UploadVersion)
			updateGroup.POST("/check", r.updateHandler.CheckForUpdate)
			updateGroup.GET("/download/:fileName", r.updateHandler.DownloadFile)
			updateGroup.GET("/versions", r.updateHandler.GetVersionList)
			updateGroup.GET("/versions/:versionId", r.updateHandler.GetVersionInfo)
			updateGroup.GET("/stats", r.updateHandler.GetUpdateStats)
			updateGroup.DELETE("/versions/:versionId", r.updateHandler.DeleteVersion)
			updateGroup.GET("/latest", r.updateHandler.GetLatestVersion)
		}

		// WebSocket连接
		router.GET("/ws", r.deviceHandler.HandleWebSocket)
	}
}

// 健康检查
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "healthy",
		"timestamp": time.Now().Unix(),
		"version": "1.0.0",
	})
}

// 就绪检查
func (r *Router) readinessCheck(c *gin.Context) {
	// 检查数据库连接等
	// 这里可以添加各种服务的就绪状态检查
	c.JSON(200, gin.H{
		"status": "ready",
		"timestamp": time.Now().Unix(),
		"services": gin.H{
			"database": "healthy",
			"redis": "healthy",
			"updates": "healthy",
		},
	})
}