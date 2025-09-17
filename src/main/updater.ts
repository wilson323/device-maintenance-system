import { app, dialog, ipcMain } from 'electron';
import * as path from 'path';
import * as fs from 'fs';
import { fetch } from 'electron-fetch';
import * as crypto from 'crypto';

interface UpdateInfo {
  hasUpdate: boolean;
  version?: string;
  downloadURL?: string;
  changelog?: string;
  isRequired: boolean;
  updateSize: number;
  md5: string;
  sha256: string;
}

interface UpdateConfig {
  enableAutoUpdate: boolean;
  checkInterval: number;
  updateURL: string;
  currentVersion: string;
  downloadPath: string;
  backupPath: string;
  autoQuit: boolean;
  showProgressDialog: boolean;
}

class MainUpdater {
  private config: UpdateConfig;
  private checkIntervalId?: NodeJS.Timeout;
  private isChecking = false;
  private isDownloading = false;
  private updateWindow?: Electron.BrowserWindow;

  constructor(config: UpdateConfig) {
    this.config = config;
  }

  // 初始化更新器
  initialize() {
    // 注册IPC处理器
    ipcMain.handle('check-for-update', () => this.checkForUpdate());
    ipcMain.handle('download-update', (_, updateInfo: UpdateInfo) => this.downloadUpdate(updateInfo));
    ipcMain.handle('install-update', (_, filePath: string) => this.installUpdate(filePath));
    ipcMain.handle('get-update-status', () => this.getStatus());

    // 启动自动检查
    if (this.config.enableAutoUpdate) {
      this.startAutoCheck();
    }
  }

  // 检查更新
  async checkForUpdate(): Promise<UpdateInfo | null> {
    if (this.isChecking) return null;

    this.isChecking = true;
    try {
      const platform = this.getPlatform();
      const arch = this.getArch();

      const response = await fetch(`${this.config.updateURL}/check`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          currentVersion: this.config.currentVersion,
          platform,
          arch,
          channel: 'stable',
        }),
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      const updateInfo = await response.json();

      // 如果有更新，通知渲染进程
      if (updateInfo.hasUpdate) {
        this.notifyRenderer('update-available', updateInfo);
      }

      return updateInfo;
    } catch (error) {
      console.error('检查更新失败:', error);
      return null;
    } finally {
      this.isChecking = false;
    }
  }

  // 下载更新
  async downloadUpdate(updateInfo: UpdateInfo): Promise<string | null> {
    if (this.isDownloading) return null;

    this.isDownloading = true;
    this.notifyRenderer('download-started', updateInfo);

    try {
      const response = await fetch(updateInfo.downloadURL!);
      if (!response.ok) {
        throw new Error(`下载失败: ${response.status}`);
      }

      // 确保下载目录存在
      if (!fs.existsSync(this.config.downloadPath)) {
        fs.mkdirSync(this.config.downloadPath, { recursive: true });
      }

      const fileName = `device-maintenance-client-${updateInfo.version}.${this.getFileExtension()}`;
      const filePath = path.join(this.config.downloadPath, fileName);

      // 下载文件
      const fileStream = fs.createWriteStream(filePath);
      await new Promise((resolve, reject) => {
        response.body.pipe(fileStream);
        response.body.on('error', reject);
        fileStream.on('finish', resolve);
      });

      // 验证文件哈希
      const fileBuffer = fs.readFileSync(filePath);
      const md5Hash = crypto.createHash('md5').update(fileBuffer).digest('hex');
      const sha256Hash = crypto.createHash('sha256').update(fileBuffer).digest('hex');

      if (md5Hash !== updateInfo.md5 || sha256Hash !== updateInfo.sha256) {
        fs.unlinkSync(filePath);
        throw new Error('文件校验失败');
      }

      this.notifyRenderer('download-completed', { filePath, version: updateInfo.version });
      return filePath;
    } catch (error) {
      console.error('下载更新失败:', error);
      this.notifyRenderer('download-error', { error: error.message });
      return null;
    } finally {
      this.isDownloading = false;
    }
  }

  // 安装更新
  async installUpdate(filePath: string): Promise<boolean> {
    try {
      // 创建备份
      await this.createBackup();

      // 根据平台安装更新
      const platform = process.platform;
      switch (platform) {
        case 'win32':
          await this.installWindowsUpdate(filePath);
          break;
        case 'darwin':
          await this.installMacUpdate(filePath);
          break;
        case 'linux':
          await this.installLinuxUpdate(filePath);
          break;
        default:
          throw new Error(`不支持的平台: ${platform}`);
      }

      // 如果配置为自动退出，则退出应用
      if (this.config.autoQuit) {
        app.quit();
      }

      return true;
    } catch (error) {
      console.error('安装更新失败:', error);
      return false;
    }
  }

  // 创建备份
  private async createBackup() {
    if (!this.config.backupPath) return;

    const backupDir = path.join(this.config.backupPath, `backup-${Date.now()}`);
    fs.mkdirSync(backupDir, { recursive: true });

    // 备份应用目录
    const appPath = app.getAppPath();
    const backupAppPath = path.join(backupDir, 'app');
    this.copyDirectory(appPath, backupAppPath);

    console.log('备份创建成功:', backupDir);
  }

  // 安装Windows更新
  private async installWindowsUpdate(filePath: string) {
    const { exec } = require('child_process');
    return new Promise((resolve, reject) => {
      exec(`"${filePath}" /SILENT /NORESTART`, (error: any) => {
        if (error) reject(error);
        else resolve(undefined);
      });
    });
  }

  // 安装macOS更新
  private async installMacUpdate(filePath: string) {
    const { exec } = require('child_process');
    return new Promise((resolve, reject) => {
      exec(`open "${filePath}"`, (error: any) => {
        if (error) reject(error);
        else resolve(undefined);
      });
    });
  }

  // 安装Linux更新
  private async installLinuxUpdate(filePath: string) {
    const { exec } = require('child_process');
    return new Promise((resolve, reject) => {
      // 给文件执行权限
      exec(`chmod +x "${filePath}"`, (error: any) => {
        if (error) {
          reject(error);
          return;
        }
        // 执行更新
        exec(`"${filePath}"`, (error: any) => {
          if (error) reject(error);
          else resolve(undefined);
        });
      });
    });
  }

  // 复制目录
  private copyDirectory(src: string, dest: string) {
    fs.mkdirSync(dest, { recursive: true });
    const entries = fs.readdirSync(src, { withFileTypes: true });

    for (const entry of entries) {
      const srcPath = path.join(src, entry.name);
      const destPath = path.join(dest, entry.name);

      if (entry.isDirectory()) {
        this.copyDirectory(srcPath, destPath);
      } else {
        fs.copyFileSync(srcPath, destPath);
      }
    }
  }

  // 开始自动检查
  private startAutoCheck() {
    // 立即检查一次
    this.checkForUpdate();

    // 设置定时检查
    this.checkIntervalId = setInterval(() => {
      this.checkForUpdate();
    }, this.config.checkInterval);
  }

  // 停止自动检查
  stopAutoCheck() {
    if (this.checkIntervalId) {
      clearInterval(this.checkIntervalId);
      this.checkIntervalId = undefined;
    }
  }

  // 通知渲染进程
  private notifyRenderer(channel: string, data: any) {
    const windows = BrowserWindow.getAllWindows();
    windows.forEach(window => {
      window.webContents.send(channel, data);
    });
  }

  // 获取平台信息
  private getPlatform(): string {
    const platform = process.platform;
    switch (platform) {
      case 'win32': return 'windows';
      case 'darwin': return 'macos';
      case 'linux': return 'linux';
      default: return 'unknown';
    }
  }

  // 获取架构信息
  private getArch(): string {
    const arch = process.arch;
    switch (arch) {
      case 'x64': return 'amd64';
      case 'arm64': return 'arm64';
      case 'ia32': return '386';
      default: return 'unknown';
    }
  }

  // 获取文件扩展名
  private getFileExtension(): string {
    const platform = this.getPlatform();
    switch (platform) {
      case 'windows': return 'exe';
      case 'macos': return 'dmg';
      case 'linux': return 'appimage';
      default: return 'zip';
    }
  }

  // 获取状态
  getStatus() {
    return {
      enableAutoUpdate: this.config.enableAutoUpdate,
      currentVersion: this.config.currentVersion,
      checkInterval: this.config.checkInterval,
      isChecking: this.isChecking,
      isDownloading: this.isDownloading,
    };
  }

  // 更新配置
  updateConfig(newConfig: Partial<UpdateConfig>) {
    this.config = { ...this.config, ...newConfig };

    // 如果自动更新设置改变，重新启动检查
    if (newConfig.enableAutoUpdate !== undefined) {
      this.stopAutoCheck();
      if (newConfig.enableAutoUpdate) {
        this.startAutoCheck();
      }
    }
  }

  // 销毁更新器
  destroy() {
    this.stopAutoCheck();
    if (this.updateWindow) {
      this.updateWindow.close();
    }
  }
}

// 导出更新器类
export { MainUpdater };

// 创建默认更新器实例
export function createDefaultUpdater(): MainUpdater {
  const config: UpdateConfig = {
    enableAutoUpdate: true,
    checkInterval: 30 * 60 * 1000, // 30分钟
    updateURL: 'http://localhost:8080/api/v1/updates',
    currentVersion: '1.0.0',
    downloadPath: path.join(app.getPath('userData'), 'updates'),
    backupPath: path.join(app.getPath('userData'), 'backups'),
    autoQuit: false,
    showProgressDialog: true,
  };

  return new MainUpdater(config);
}