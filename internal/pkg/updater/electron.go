package updater

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"go.uber.org/zap"
)

// ElectronUpdater Electron专用的更新器
type ElectronUpdater struct {
	*Updater
	appPath     string
	appResources string
}

// ElectronUpdateConfig Electron更新配置
type ElectronUpdateConfig struct {
	*Config
	AppPath         string `json:"app_path" yaml:"app_path"`
	AppResources    string `json:"app_resources" yaml:"app_resources"`
	AutoQuit        bool   `json:"auto_quit" yaml:"auto_quit"`
	ShowProgressDialog bool `json:"show_progress_dialog" yaml:"show_progress_dialog"`
}

// NewElectronUpdater 创建Electron更新器
func NewElectronUpdater(config *ElectronUpdateConfig, logger *zap.Logger) *ElectronUpdater {
	return &ElectronUpdater{
		Updater: NewUpdater(config.Config, logger),
		appPath:  config.AppPath,
		appResources: config.AppResources,
	}
}

// InstallUpdate 安装Electron更新
func (eu *ElectronUpdater) InstallUpdate(ctx context.Context, updateResult *UpdateResult) error {
	if !updateResult.Success {
		return fmt.Errorf("update download failed")
	}

	// 创建备份
	if err := eu.createBackup(); err != nil {
		eu.logger.Error("failed to create backup", zap.Error(err))
	}

	switch runtime.GOOS {
	case "windows":
		return eu.installWindowsElectronUpdate(updateResult.FilePath)
	case "darwin":
		return eu.installMacElectronUpdate(updateResult.FilePath)
	case "linux":
		return eu.installLinuxElectronUpdate(updateResult.FilePath)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// installWindowsElectronUpdate 安装Windows Electron更新
func (eu *ElectronUpdater) installWindowsElectronUpdate(filePath string) error {
	// Windows: 替换app.asar文件或整个app目录
	eu.logger.Info("installing Windows Electron update", zap.String("file", filePath))

	// 如果是zip文件，解压到资源目录
	if filepath.Ext(filePath) == ".zip" {
		return eu.extractUpdatePackage(filePath, eu.appResources)
	}

	// 如果是exe文件，启动安装程序
	return eu.runWindowsInstaller(filePath)
}

// installMacElectronUpdate 安装macOS Electron更新
func (eu *ElectronUpdater) installMacElectronUpdate(filePath string) error {
	// macOS: 替换app包中的资源
	eu.logger.Info("installing macOS Electron update", zap.String("file", filePath))

	// 如果是dmg文件，挂载并复制
	if filepath.Ext(filePath) == ".dmg" {
		return eu.installMacDMG(filePath)
	}

	// 如果是zip文件，解压到app包
	return eu.extractUpdatePackage(filePath, eu.appResources)
}

// installLinuxElectronUpdate 安装Linux Electron更新
func (eu *ElectronUpdater) installLinuxElectronUpdate(filePath string) error {
	// Linux: 替换resources目录
	eu.logger.Info("installing Linux Electron update", zap.String("file", filePath))

	return eu.extractUpdatePackage(filePath, eu.appResources)
}

// extractUpdatePackage 解压更新包
func (eu *ElectronUpdater) extractUpdatePackage(zipPath, targetPath string) error {
	// 检查是否安装了unzip
	if _, err := exec.LookPath("unzip"); err != nil {
		return fmt.Errorf("unzip not found: %w", err)
	}

	// 创建临时目录
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("electron-update-%d", time.Now().Unix()))
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// 解压文件
	cmd := exec.Command("unzip", "-o", zipPath, "-d", tempDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to unzip update package: %w", err)
	}

	// 备份当前资源目录
	backupPath := targetPath + ".backup"
	if err := os.Rename(targetPath, backupPath); err != nil {
		return fmt.Errorf("failed to backup current resources: %w", err)
	}

	// 创建新的资源目录
	if err := os.MkdirAll(targetPath, 0755); err != nil {
		// 恢复备份
		os.Rename(backupPath, targetPath)
		return fmt.Errorf("failed to create resources directory: %w", err)
	}

	// 复制新文件
	if err := eu.copyDirectory(tempDir, targetPath); err != nil {
		// 恢复备份
		os.RemoveAll(targetPath)
		os.Rename(backupPath, targetPath)
		return fmt.Errorf("failed to copy update files: %w", err)
	}

	// 删除备份
	os.RemoveAll(backupPath)

	eu.logger.Info("update package extracted successfully", zap.String("target", targetPath))
	return nil
}

// installMacDMG 安装macOS DMG文件
func (eu *ElectronUpdater) installMacDMG(dmgPath string) error {
	// 挂载DMG
	mountPoint := filepath.Join(os.TempDir(), fmt.Sprintf("mount-%d", time.Now().Unix()))
	cmd := exec.Command("hdiutil", "attach", dmgPath, "-mountpoint", mountPoint, "-nobrowse")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to mount DMG: %w", err)
	}
	defer exec.Command("hdiutil", "detach", mountPoint).Run()

	// 复制app包
	appName := "Device Maintenance Client.app"
	sourceApp := filepath.Join(mountPoint, appName)
	targetApp := filepath.Join(eu.appPath, "..", "..", appName) // 通常在Applications目录

	// 移动旧的app包
	if err := os.RemoveAll(targetApp); err != nil {
		return fmt.Errorf("failed to remove old app: %w", err)
	}

	// 复制新的app包
	cmd = exec.Command("cp", "-R", sourceApp, targetApp)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy new app: %w", err)
	}

	eu.logger.Info("macOS app updated successfully", zap.String("path", targetApp))
	return nil
}

// runWindowsInstaller 运行Windows安装程序
func (eu *ElectronUpdater) runWindowsInstaller(filePath string) error {
	// 使用静默安装模式
	cmd := exec.Command(filePath, "/SILENT", "/NORESTART")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run installer: %w", err)
	}

	eu.logger.Info("Windows installer completed successfully")
	return nil
}

// copyDirectory 复制目录
func (eu *ElectronUpdater) copyDirectory(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		return copyFile(path, targetPath)
	})
}

// createElectronBackup 创建Electron应用备份
func (eu *ElectronUpdater) createBackup() error {
	if eu.config.BackupPath == "" {
		return nil
	}

	backupDir := filepath.Join(eu.config.BackupPath, fmt.Sprintf("backup-%s-%d", eu.currentVersion, time.Now().Unix()))
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return err
	}

	// 备份app资源目录
	if eu.appResources != "" {
		backupResources := filepath.Join(backupDir, "resources")
		if err := copyDirectory(eu.appResources, backupResources); err != nil {
			return fmt.Errorf("failed to backup resources: %w", err)
		}
	}

	// 备份主程序
	if eu.appPath != "" {
		backupApp := filepath.Join(backupDir, filepath.Base(eu.appPath))
		if err := copyFile(eu.appPath, backupApp); err != nil {
			return fmt.Errorf("failed to backup app: %w", err)
		}
	}

	eu.logger.Info("Electron backup created successfully", zap.String("path", backupDir))
	return nil
}

// ElectronAutoUpdater Electron自动更新器
type ElectronAutoUpdater struct {
	*ElectronUpdater
	quitAfterUpdate bool
}

// NewElectronAutoUpdater 创建Electron自动更新器
func NewElectronAutoUpdater(config *ElectronUpdateConfig, logger *zap.Logger) *ElectronAutoUpdater {
	return &ElectronAutoUpdater{
		ElectronUpdater:  NewElectronUpdater(config, logger),
		quitAfterUpdate: config.AutoQuit,
	}
}

// AutoUpdateWithRestart 自动更新并重启
func (eau *ElectronAutoUpdater) AutoUpdateWithRestart(ctx context.Context) error {
	// 检查更新
	updateInfo, err := eau.CheckForUpdate(ctx)
	if err != nil {
		return fmt.Errorf("failed to check for update: %w", err)
	}

	if !updateInfo.HasUpdate {
		return nil
	}

	// 下载更新
	downloadResult, err := eau.DownloadUpdate(ctx, updateInfo)
	if err != nil {
		return fmt.Errorf("failed to download update: %w", err)
	}

	// 安装更新
	if err := eau.InstallUpdate(ctx, downloadResult); err != nil {
		return fmt.Errorf("failed to install update: %w", err)
	}

	// 如果配置为更新后退出
	if eau.quitAfterUpdate {
		eau.logger.Info("update completed, quitting application")
		os.Exit(0)
	}

	return nil
}

// StartElectronUpdateLoop 启动Electron更新循环
func (eau *ElectronAutoUpdater) StartElectronUpdateLoop(ctx context.Context) {
	if !eau.config.EnableAutoUpdate {
		return
	}

	ticker := time.NewTicker(eau.config.CheckInterval)
	defer ticker.Stop()

	eau.logger.Info("starting Electron auto update loop",
		zap.Duration("interval", eau.config.CheckInterval))

	for {
		select {
		case <-ctx.Done():
			eau.logger.Info("Electron update loop stopped")
			return
		case <-ticker.C:
			if err := eau.AutoUpdateWithRestart(ctx); err != nil {
				eau.logger.Error("Electron auto update failed", zap.Error(err))
			}
		}
	}
}