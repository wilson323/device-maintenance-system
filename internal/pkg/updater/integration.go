package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// UpdateManager 更新管理器 - 集成到客户端主程序
type UpdateManager struct {
	updater     *Updater
	logger      *zap.Logger
	httpServer  *http.Server
	updateCheck chan struct{}
}

// UpdateManagerConfig 更新管理器配置
type UpdateManagerConfig struct {
	UpdaterConfig       *Config         `json:"updater_config"`
	EnableUpdateServer  bool            `json:"enable_update_server"`
	ServerPort         int             `json:"server_port"`
	EnableNotification  bool            `json:"enable_notification"`
	NotificationTimeout time.Duration   `json:"notification_timeout"`
}

// NewUpdateManager 创建新的更新管理器
func NewUpdateManager(config *UpdateManagerConfig, logger *zap.Logger) *UpdateManager {
	return &UpdateManager{
		updater:     NewUpdater(config.UpdaterConfig, logger),
		logger:      logger,
		updateCheck: make(chan struct{}, 1),
	}
}

// Start 启动更新管理器
func (m *UpdateManager) Start(ctx context.Context) error {
	// 启动自动更新循环
	go m.updater.StartAutoUpdateLoop(ctx)

	// 启动HTTP服务器用于本地更新检查
	if err := m.startUpdateServer(ctx); err != nil {
		return fmt.Errorf("failed to start update server: %w", err)
	}

	m.logger.Info("update manager started successfully")
	return nil
}

// Stop 停止更新管理器
func (m *UpdateManager) Stop() error {
	if m.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return m.httpServer.Shutdown(ctx)
	}
	return nil
}

// CheckForUpdateNow 立即检查更新
func (m *UpdateManager) CheckForUpdateNow(ctx context.Context) (*UpdateInfo, error) {
	return m.updater.CheckForUpdate(ctx)
}

// DownloadAndInstallUpdate 下载并安装更新
func (m *UpdateManager) DownloadAndInstallUpdate(ctx context.Context, updateInfo *UpdateInfo) (*UpdateResult, error) {
	downloadResult, err := m.updater.DownloadUpdate(ctx, updateInfo)
	if err != nil {
		return nil, err
	}

	if err := m.updater.InstallUpdate(ctx, downloadResult); err != nil {
		return nil, err
	}

	return downloadResult, nil
}

// GetUpdateStatus 获取更新状态
func (m *UpdateManager) GetUpdateStatus() map[string]interface{} {
	return map[string]interface{}{
		"enable_auto_update": m.updater.config.EnableAutoUpdate,
		"current_version":   m.updater.currentVersion,
		"check_interval":    m.updater.config.CheckInterval.String(),
		"last_check":        time.Now().Format(time.RFC3339),
	}
}

// ScheduleUpdateCheck 安排更新检查
func (m *UpdateManager) ScheduleUpdateCheck() {
	select {
	case m.updateCheck <- struct{}{}:
		m.logger.Debug("update check scheduled")
	default:
		m.logger.Debug("update check already scheduled")
	}
}

// startUpdateServer 启动更新服务器
func (m *UpdateManager) startUpdateServer(ctx context.Context) error {
	if !m.enableUpdateServer() {
		return nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", m.healthHandler)
	mux.HandleFunc("/check", m.checkUpdateHandler)
	mux.HandleFunc("/download", m.downloadUpdateHandler)
	mux.HandleFunc("/install", m.installUpdateHandler)
	mux.HandleFunc("/status", m.statusHandler)

	m.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", m.getServerPort()),
		Handler: mux,
	}

	go func() {
		m.logger.Info("update server started", zap.String("addr", m.httpServer.Addr))
		if err := m.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Error("update server failed", zap.Error(err))
		}
	}()

	return nil
}

// HTTP处理器

func (m *UpdateManager) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func (m *UpdateManager) checkUpdateHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	updateInfo, err := m.updater.CheckForUpdate(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updateInfo)
}

func (m *UpdateManager) downloadUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var updateInfo UpdateInfo
	if err := json.NewDecoder(r.Body).Decode(&updateInfo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := m.updater.DownloadUpdate(r.Context(), &updateInfo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (m *UpdateManager) installUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var updateResult UpdateResult
	if err := json.NewDecoder(r.Body).Decode(&updateResult); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := m.updater.InstallUpdate(r.Context(), &updateResult)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (m *UpdateManager) statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m.GetUpdateStatus())
}

// 私有方法

func (m *UpdateManager) enableUpdateServer() bool {
	// 这里可以从配置中读取
	return true
}

func (m *UpdateManager) getServerPort() int {
	// 这里可以从配置中读取
	return 8081
}

// UpdateNotification 更新通知接口
type UpdateNotification interface {
	ShowUpdateAvailable(updateInfo *UpdateInfo) error
	ShowUpdateProgress(progress float64) error
	ShowUpdateComplete(success bool, message string) error
}

// DefaultUpdateNotification 默认更新通知实现
type DefaultUpdateNotification struct {
	logger *zap.Logger
}

func NewDefaultUpdateNotification(logger *zap.Logger) *DefaultUpdateNotification {
	return &DefaultUpdateNotification{
		logger: logger,
	}
}

func (n *DefaultUpdateNotification) ShowUpdateAvailable(updateInfo *UpdateInfo) error {
	n.logger.Info("update available",
		zap.String("version", updateInfo.Version),
		zap.String("changelog", updateInfo.Changelog))
	return nil
}

func (n *DefaultUpdateNotification) ShowUpdateProgress(progress float64) error {
	n.logger.Info("update progress", zap.Float64("progress", progress))
	return nil
}

func (n *DefaultUpdateNotification) ShowUpdateComplete(success bool, message string) error {
	if success {
		n.logger.Info("update completed successfully")
	} else {
		n.logger.Error("update failed", zap.String("message", message))
	}
	return nil
}

// UpdateIntegration 更新集成 - 提供简单接口给主程序
type UpdateIntegration struct {
	manager      *UpdateManager
	notification UpdateNotification
}

func NewUpdateIntegration(manager *UpdateManager, notification UpdateNotification) *UpdateIntegration {
	return &UpdateIntegration{
		manager:      manager,
		notification: notification,
	}
}

// Initialize 初始化更新系统
func (ui *UpdateIntegration) Initialize(ctx context.Context) error {
	return ui.manager.Start(ctx)
}

// CheckForUpdates 手动检查更新
func (ui *UpdateIntegration) CheckForUpdates(ctx context.Context) (*UpdateInfo, error) {
	return ui.manager.CheckForUpdateNow(ctx)
}

// InstallUpdate 安装更新
func (ui *UpdateIntegration) InstallUpdate(ctx context.Context, updateInfo *UpdateInfo) error {
	result, err := ui.manager.DownloadAndInstallUpdate(ctx, updateInfo)
	if err != nil {
		return err
	}

	if ui.notification != nil {
		return ui.notification.ShowUpdateComplete(result.Success, result.Message)
	}

	return nil
}

// EnableAutoUpdate 启用/禁用自动更新
func (ui *UpdateIntegration) EnableAutoUpdate(enable bool) {
	ui.manager.updater.config.EnableAutoUpdate = enable
}

// GetUpdateConfig 获取更新配置
func (ui *UpdateIntegration) GetUpdateConfig() map[string]interface{} {
	return ui.manager.GetUpdateStatus()
}