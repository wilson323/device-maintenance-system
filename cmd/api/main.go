package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/electron/electron-quick-start/internal/api"
	"github.com/electron/electron-quick-start/internal/infrastructure/cache"
	"github.com/electron/electron-quick-start/internal/infrastructure/database"
	"github.com/electron/electron-quick-start/internal/infrastructure/logger"
	"github.com/electron/electron-quick-start/internal/infrastructure/storage"
	"github.com/electron/electron-quick-start/internal/repository"
	"github.com/electron/electron-quick-start/internal/service"
	"github.com/electron/electron-quick-start/internal/service/update"
)

var (
	port     string
	debug    bool
	logLevel string
)

// RootCmd 根命令
var RootCmd = &cobra.Command{
	Use:   "api",
	Short: "Device Maintenance API Server",
	Long:  `Device Maintenance API Server provides REST and gRPC APIs for device management.`,
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&port, "port", "p", "8080", "Server port")
	RootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug mode")
	RootCmd.PersistentFlags().StringVarP(&logLevel, "log-level", "l", "info", "Log level (debug, info, warn, error)")
}

func main() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func startServer() {
	// 初始化日志
	logger := logger.NewLogger(logLevel, debug)
	defer logger.Sync()

	logger.Info("Starting Device Maintenance API Server",
		zap.String("port", port),
		zap.Bool("debug", debug))

	// 初始化数据库
	db, err := database.NewDatabase()
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// 自动迁移数据库表
	if err := database.AutoMigrate(db); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	// 初始化缓存
	redisCache := cache.NewRedisCache()
	appCache := cache.NewAppCache()

	// 初始化存储
	fileStorage := storage.NewLocalStorage()

	// 初始化仓库
	deviceRepo := repository.NewDeviceRepository(db, redisCache)
	commandRepo := repository.NewCommandRepository(db, redisCache)
	updateRepo := repository.NewUpdateRepository(db, appCache)

	// 初始化更新配置
	updateConfig := &update.UpdateConfig{
		EnableAutoUpdate:      true,
		CheckInterval:         30 * time.Minute,
		MaxConcurrentDownloads: 10,
		StoragePath:          "./releases",
		MaxFileSize:          500 * 1024 * 1024, // 500MB
		AllowedPlatforms:      []string{"windows", "macos", "linux"},
		CleanupOldVersions:   true,
		KeepVersionsCount:    5,
	}

	// 初始化服务
	updateSvc := update.NewService(updateRepo, logger, updateConfig)
	deviceSvc := service.NewDeviceService(deviceRepo, commandRepo, logger, redisCache)
	commandSvc := service.NewCommandService(commandRepo, deviceRepo, logger, redisCache)

	// 初始化处理器
	deviceHandler := api.NewDeviceHandler(deviceSvc, commandSvc, logger)
	updateHandler := api.NewUpdateHandler(updateSvc, logger)

	// 初始化路由
	router := api.NewRouter(deviceHandler, updateHandler, logger)

	// 设置Gin模式
	if debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin引擎
	engine := gin.New()

	// 注册路由
	router.RegisterRoutes(engine)

	// 创建HTTP服务器
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: engine,
	}

	// 优雅关闭
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	logger.Info("Server started successfully", zap.String("addr", server.Addr))

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 创建关闭上下文
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭服务器
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}