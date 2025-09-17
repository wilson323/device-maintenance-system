package updater

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Updater 自动更新器
type Updater struct {
	config       *Config
	logger       *zap.Logger
	httpClient   *http.Client
	currentVersion string
	updateURL     string
}

// Config 更新配置
type Config struct {
	EnableAutoUpdate  bool          `json:"enable_auto_update" yaml:"enable_auto_update"`
	CheckInterval     time.Duration `json:"check_interval" yaml:"check_interval"`
	UpdateURL         string        `json:"update_url" yaml:"update_url"`
	CurrentVersion    string        `json:"current_version" yaml:"current_version"`
	DownloadPath      string        `json:"download_path" yaml:"download_path"`
	BackupPath        string        `json:"backup_path" yaml:"backup_path"`
	MaxRetries        int           `json:"max_retries" yaml:"max_retries"`
	Timeout           time.Duration `json:"timeout" yaml:"timeout"`
}

// UpdateInfo 更新信息
type UpdateInfo struct {
	HasUpdate    bool   `json:"has_update"`
	Version      string `json:"version,omitempty"`
	DownloadURL  string `json:"download_url,omitempty"`
	Changelog    string `json:"changelog,omitempty"`
	IsRequired   bool   `json:"is_required"`
	UpdateSize   int64  `json:"update_size"`
	MD5          string `json:"md5"`
	SHA256       string `json:"sha256"`
}

// UpdateResult 更新结果
type UpdateResult struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	Version    string `json:"version,omitempty"`
	FilePath   string `json:"file_path,omitempty"`
	Error      string `json:"error,omitempty"`
	UpdateTime int64  `json:"update_time"`
}

// NewUpdater 创建新的更新器
func NewUpdater(config *Config, logger *zap.Logger) *Updater {
	return &Updater{
		config:     config,
		logger:     logger,
		httpClient: &http.Client{Timeout: config.Timeout},
		currentVersion: config.CurrentVersion,
		updateURL:   config.UpdateURL,
	}
}

// CheckForUpdate 检查更新
func (u *Updater) CheckForUpdate(ctx context.Context) (*UpdateInfo, error) {
	if !u.config.EnableAutoUpdate {
		return &UpdateInfo{HasUpdate: false}, nil
	}

	platform, arch := u.getPlatformInfo()

	req := UpdateCheckRequest{
		CurrentVersion: u.currentVersion,
		Platform:       platform,
		Arch:           arch,
		Channel:        "stable",
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal update request: %w", err)
	}

	resp, err := u.httpClient.Post(u.updateURL+"/check", "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to check for update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update check failed with status: %d", resp.StatusCode)
	}

	var updateInfo UpdateInfo
	if err := json.NewDecoder(resp.Body).Decode(&updateInfo); err != nil {
		return nil, fmt.Errorf("failed to decode update response: %w", err)
	}

	u.logger.Info("update check completed",
		zap.Bool("has_update", updateInfo.HasUpdate),
		zap.String("version", updateInfo.Version))

	return &updateInfo, nil
}

// DownloadUpdate 下载更新
func (u *Updater) DownloadUpdate(ctx context.Context, updateInfo *UpdateInfo) (*UpdateResult, error) {
	if updateInfo.DownloadURL == "" {
		return nil, fmt.Errorf("download URL is empty")
	}

	// 创建下载目录
	if err := os.MkdirAll(u.config.DownloadPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create download directory: %w", err)
	}

	// 生成临时文件名
	tempFileName := fmt.Sprintf("update-%s-%s.tmp", updateInfo.Version, uuid.New().String()[:8])
	tempFilePath := filepath.Join(u.config.DownloadPath, tempFileName)

	// 下载文件
	u.logger.Info("downloading update",
		zap.String("version", updateInfo.Version),
		zap.String("url", updateInfo.DownloadURL))

	resp, err := u.httpClient.Get(updateInfo.DownloadURL)
	if err != nil {
		return nil, fmt.Errorf("failed to download update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// 创建文件
	file, err := os.Create(tempFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// 下载文件
	downloadedSize, err := io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(tempFilePath)
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	// 验证文件大小
	if downloadedSize != updateInfo.UpdateSize {
		os.Remove(tempFilePath)
		return nil, fmt.Errorf("file size mismatch: expected %d, got %d", updateInfo.UpdateSize, downloadedSize)
	}

	// 验证文件哈希
	if err := u.verifyFileHash(tempFilePath, updateInfo.MD5, updateInfo.SHA256); err != nil {
		os.Remove(tempFilePath)
		return nil, fmt.Errorf("file verification failed: %w", err)
	}

	// 重命名文件
	finalFileName := fmt.Sprintf("device-maintenance-client-%s.%s", updateInfo.Version, u.getFileExtension())
	finalFilePath := filepath.Join(u.config.DownloadPath, finalFileName)

	if err := os.Rename(tempFilePath, finalFilePath); err != nil {
		os.Remove(tempFilePath)
		return nil, fmt.Errorf("failed to rename file: %w", err)
	}

	u.logger.Info("update downloaded successfully",
		zap.String("version", updateInfo.Version),
		zap.String("path", finalFilePath))

	return &UpdateResult{
		Success:    true,
		Message:    "Update downloaded successfully",
		Version:    updateInfo.Version,
		FilePath:   finalFilePath,
		UpdateTime: time.Now().Unix(),
	}, nil
}

// InstallUpdate 安装更新
func (u *Updater) InstallUpdate(ctx context.Context, updateResult *UpdateResult) error {
	if !updateResult.Success {
		return fmt.Errorf("update download failed")
	}

	// 创建备份
	if err := u.createBackup(); err != nil {
		u.logger.Error("failed to create backup", zap.Error(err))
	}

	// 根据平台执行不同的安装逻辑
	switch runtime.GOOS {
	case "windows":
		return u.installWindowsUpdate(updateResult.FilePath)
	case "darwin":
		return u.installMacUpdate(updateResult.FilePath)
	case "linux":
		return u.installLinuxUpdate(updateResult.FilePath)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// AutoUpdate 自动更新
func (u *Updater) AutoUpdate(ctx context.Context) error {
	// 检查更新
	updateInfo, err := u.CheckForUpdate(ctx)
	if err != nil {
		return fmt.Errorf("failed to check for update: %w", err)
	}

	if !updateInfo.HasUpdate {
		u.logger.Info("no updates available")
		return nil
	}

	// 如果是必需更新，直接下载安装
	if updateInfo.IsRequired {
		u.logger.Info("required update available, installing...")
		return u.downloadAndInstall(ctx, updateInfo)
	}

	// 如果不是必需更新，记录日志但不自动安装
	u.logger.Info("optional update available",
		zap.String("version", updateInfo.Version),
		zap.String("changelog", updateInfo.Changelog))

	return nil
}

// StartAutoUpdateLoop 启动自动更新循环
func (u *Updater) StartAutoUpdateLoop(ctx context.Context) {
	if !u.config.EnableAutoUpdate {
		return
	}

	ticker := time.NewTicker(u.config.CheckInterval)
	defer ticker.Stop()

	u.logger.Info("starting auto update loop",
		zap.Duration("interval", u.config.CheckInterval))

	for {
		select {
		case <-ctx.Done():
			u.logger.Info("auto update loop stopped")
			return
		case <-ticker.C:
			if err := u.AutoUpdate(ctx); err != nil {
				u.logger.Error("auto update failed", zap.Error(err))
			}
		}
	}
}

// 私有方法

func (u *Updater) getPlatformInfo() (string, string) {
	platform := runtime.GOOS
	arch := runtime.GOARCH

	// 标准化平台名称
	switch platform {
	case "windows":
		platform = "windows"
	case "darwin":
		platform = "macos"
	case "linux":
		platform = "linux"
	}

	// 标准化架构名称
	switch arch {
	case "amd64":
		arch = "amd64"
	case "arm64":
		arch = "arm64"
	case "386":
		arch = "386"
	}

	return platform, arch
}

func (u *Updater) getFileExtension() string {
	switch runtime.GOOS {
	case "windows":
		return "exe"
	case "darwin":
		return "dmg"
	case "linux":
		return "appimage"
	default:
		return "zip"
	}
}

func (u *Updater) verifyFileHash(filePath, md5Hash, sha256Hash string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// 验证MD5
	if md5Hash != "" {
		md5Calc := md5.New()
		if _, err := io.Copy(md5Calc, file); err != nil {
			return err
		}
		if _, err := file.Seek(0, 0); err != nil {
			return err
		}

		calculatedMD5 := hex.EncodeToString(md5Calc.Sum(nil))
		if calculatedMD5 != md5Hash {
			return fmt.Errorf("MD5 hash mismatch: expected %s, got %s", md5Hash, calculatedMD5)
		}
	}

	// 验证SHA256
	if sha256Hash != "" {
		sha256Calc := sha256.New()
		if _, err := io.Copy(sha256Calc, file); err != nil {
			return err
		}

		calculatedSHA256 := hex.EncodeToString(sha256Calc.Sum(nil))
		if calculatedSHA256 != sha256Hash {
			return fmt.Errorf("SHA256 hash mismatch: expected %s, got %s", sha256Hash, calculatedSHA256)
		}
	}

	return nil
}

func (u *Updater) createBackup() error {
	if u.config.BackupPath == "" {
		return nil
	}

	// 创建备份目录
	if err := os.MkdirAll(u.config.BackupPath, 0755); err != nil {
		return err
	}

	// 获取当前可执行文件路径
	execPath, err := os.Executable()
	if err != nil {
		return err
	}

	// 备份文件名
	backupName := fmt.Sprintf("backup-%s-%d", u.currentVersion, time.Now().Unix())
	backupPath := filepath.Join(u.config.BackupPath, backupName)

	// 复制文件
	return copyFile(execPath, backupPath)
}

func (u *Updater) downloadAndInstall(ctx context.Context, updateInfo *UpdateInfo) error {
	// 下载更新
	downloadResult, err := u.DownloadUpdate(ctx, updateInfo)
	if err != nil {
		return fmt.Errorf("failed to download update: %w", err)
	}

	// 安装更新
	if err := u.InstallUpdate(ctx, downloadResult); err != nil {
		return fmt.Errorf("failed to install update: %w", err)
	}

	u.logger.Info("update installed successfully", zap.String("version", updateInfo.Version))
	return nil
}

func (u *Updater) installWindowsUpdate(filePath string) error {
	// Windows: 使用命令行启动安装程序
	cmd := exec.Command("cmd", "/C", "start", "", "/wait", filePath)
	return cmd.Run()
}

func (u *Updater) installMacUpdate(filePath string) error {
	// macOS: 挂载DMG并复制应用
	cmd := exec.Command("open", filePath)
	return cmd.Run()
}

func (u *Updater) installLinuxUpdate(filePath string) error {
	// Linux: 给AppImage文件执行权限并运行
	cmd := exec.Command("chmod", "+x", filePath)
	if err := cmd.Run(); err != nil {
		return err
	}
	cmd = exec.Command(filePath)
	return cmd.Run()
}

// UpdateCheckRequest 更新检查请求
type UpdateCheckRequest struct {
	CurrentVersion string `json:"current_version"`
	Platform       string `json:"platform"`
	Arch           string `json:"arch"`
	Channel        string `json:"channel"`
}

// 工具函数
func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}