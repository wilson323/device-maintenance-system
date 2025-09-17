import { useState, useEffect, useCallback } from 'react';
import { message, Modal, Progress } from 'antd';

// 更新信息接口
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

// 更新结果接口
interface UpdateResult {
  success: boolean;
  message: string;
  version?: string;
  filePath?: string;
  error?: string;
  updateTime: number;
}

// 更新配置接口
interface UpdateConfig {
  enableAutoUpdate: boolean;
  checkInterval: number;
  updateURL: string;
  currentVersion: string;
  downloadPath: string;
  backupPath: string;
  maxRetries: number;
  timeout: number;
}

// 自动更新器类
class AutoUpdater {
  private config: UpdateConfig;
  private checkIntervalId?: NodeJS.Timeout;
  private isChecking = false;
  private isDownloading = false;

  constructor(config: UpdateConfig) {
    this.config = config;
  }

  // 检查更新
  async checkForUpdate(): Promise<UpdateInfo | null> {
    if (this.isChecking) return null;

    this.isChecking = true;
    try {
      const response = await fetch(`${this.config.updateURL}/check`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          currentVersion: this.config.currentVersion,
          platform: this.getPlatform(),
          arch: this.getArch(),
          channel: 'stable',
        }),
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('检查更新失败:', error);
      return null;
    } finally {
      this.isChecking = false;
    }
  }

  // 下载更新
  async downloadUpdate(updateInfo: UpdateInfo): Promise<UpdateResult | null> {
    if (this.isDownloading) return null;

    this.isDownloading = true;
    try {
      const response = await fetch(updateInfo.downloadURL!);
      if (!response.ok) {
        throw new Error(`下载失败: ${response.status}`);
      }

      const blob = await response.blob();
      const fileName = `device-maintenance-client-${updateInfo.version}.${this.getFileExtension()}`;

      // 下载文件
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = fileName;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);

      return {
        success: true,
        message: '更新下载完成',
        version: updateInfo.version,
        filePath: fileName,
        updateTime: Date.now(),
      };
    } catch (error) {
      console.error('下载更新失败:', error);
      return {
        success: false,
        message: '下载失败',
        error: error instanceof Error ? error.message : '未知错误',
        updateTime: Date.now(),
      };
    } finally {
      this.isDownloading = false;
    }
  }

  // 开始自动更新检查
  startAutoCheck() {
    if (!this.config.enableAutoUpdate) return;

    // 立即检查一次
    this.checkForUpdateNow();

    // 设置定时检查
    this.checkIntervalId = setInterval(() => {
      this.checkForUpdateNow();
    }, this.config.checkInterval);
  }

  // 停止自动更新检查
  stopAutoCheck() {
    if (this.checkIntervalId) {
      clearInterval(this.checkIntervalId);
      this.checkIntervalId = undefined;
    }
  }

  // 立即检查更新
  async checkForUpdateNow(): Promise<UpdateInfo | null> {
    const updateInfo = await this.checkForUpdate();
    if (updateInfo && updateInfo.hasUpdate) {
      this.showUpdateNotification(updateInfo);
    }
    return updateInfo;
  }

  // 显示更新通知
  private showUpdateNotification(updateInfo: UpdateInfo) {
    const title = updateInfo.isRequired ? '重要更新可用' : '更新可用';
    const content = `发现新版本 ${updateInfo.version}，是否立即更新？\n\n更新内容：\n${updateInfo.changelog || '暂无更新说明'}`;

    Modal.confirm({
      title,
      content,
      okText: '立即更新',
      cancelText: updateInfo.isRequired ? '稍后更新' : '忽略',
      okButtonProps: updateInfo.isRequired ? { type: 'primary', danger: true } : {},
      onOk: async () => {
        await this.performUpdate(updateInfo);
      },
    });
  }

  // 执行更新
  private async performUpdate(updateInfo: UpdateInfo) {
    const modal = Modal.info({
      title: '正在下载更新...',
      content: (
        <div>
          <Progress percent={0} status="active" />
          <p>正在下载版本 {updateInfo.version}...</p>
        </div>
      ),
      okButtonProps: { style: { display: 'none' } },
      closable: false,
    });

    try {
      const result = await this.downloadUpdate(updateInfo);

      modal.destroy();

      if (result && result.success) {
        Modal.success({
          title: '更新下载完成',
          content: `请手动安装下载的更新文件：${result.filePath}`,
          onOk: () => {
            // 如果是必需要新，提示用户
            if (updateInfo.isRequired) {
              message.warning('这是一个重要更新，请尽快安装');
            }
          },
        });
      } else {
        Modal.error({
          title: '更新失败',
          content: result?.error || '未知错误',
        });
      }
    } catch (error) {
      modal.destroy();
      Modal.error({
        title: '更新失败',
        content: error instanceof Error ? error.message : '未知错误',
      });
    }
  }

  // 获取平台信息
  private getPlatform(): string {
    const platform = navigator.platform.toLowerCase();
    if (platform.includes('win')) return 'windows';
    if (platform.includes('mac')) return 'macos';
    return 'linux';
  }

  // 获取架构信息
  private getArch(): string {
    // 简单的架构检测
    const userAgent = navigator.userAgent.toLowerCase();
    if (userAgent.includes('win64') || userAgent.includes('x64')) return 'amd64';
    if (userAgent.includes('arm64')) return 'arm64';
    return 'amd64';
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

  // 获取更新状态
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
  }
}

// React Hook
export function useAutoUpdater(config: UpdateConfig) {
  const [updater, setUpdater] = useState<AutoUpdater | null>(null);
  const [status, setStatus] = useState<any>(null);

  useEffect(() => {
    const autoUpdater = new AutoUpdater(config);
    setUpdater(autoUpdater);
    setStatus(autoUpdater.getStatus());

    // 启动自动检查
    autoUpdater.startAutoCheck();

    return () => {
      autoUpdater.stopAutoCheck();
    };
  }, [config]);

  const checkForUpdate = useCallback(async () => {
    if (!updater) return null;
    const result = await updater.checkForUpdateNow();
    setStatus(updater.getStatus());
    return result;
  }, [updater]);

  const updateConfig = useCallback((newConfig: Partial<UpdateConfig>) => {
    if (!updater) return;
    updater.updateConfig(newConfig);
    setStatus(updater.getStatus());
  }, [updater]);

  return {
    updater,
    status,
    checkForUpdate,
    updateConfig,
  };
}

// 更新设置组件
export function UpdateSettings({ config, onConfigChange }: {
  config: UpdateConfig;
  onConfigChange: (config: UpdateConfig) => void;
}) {
  const [autoUpdater] = useState(() => new AutoUpdater(config));
  const [checking, setChecking] = useState(false);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);

  const handleCheckUpdate = async () => {
    setChecking(true);
    try {
      const info = await autoUpdater.checkForUpdate();
      setUpdateInfo(info);
    } catch (error) {
      console.error('检查更新失败:', error);
    } finally {
      setChecking(false);
    }
  };

  const handleConfigChange = (key: keyof UpdateConfig, value: any) => {
    const newConfig = { ...config, [key]: value };
    onConfigChange(newConfig);
    autoUpdater.updateConfig(newConfig);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <span>启用自动更新</span>
        <input
          type="checkbox"
          checked={config.enableAutoUpdate}
          onChange={(e) => handleConfigChange('enableAutoUpdate', e.target.checked)}
        />
      </div>

      <div>
        <label className="block text-sm font-medium mb-1">检查间隔 (分钟)</label>
        <input
          type="number"
          value={config.checkInterval / 60000}
          onChange={(e) => handleConfigChange('checkInterval', parseInt(e.target.value) * 60000)}
          className="w-full p-2 border rounded"
          min="1"
          max="1440"
        />
      </div>

      <div>
        <label className="block text-sm font-medium mb-1">更新服务器地址</label>
        <input
          type="url"
          value={config.updateURL}
          onChange={(e) => handleConfigChange('updateURL', e.target.value)}
          className="w-full p-2 border rounded"
          placeholder="http://localhost:8080/api/v1/updates"
        />
      </div>

      <button
        onClick={handleCheckUpdate}
        disabled={checking}
        className="w-full bg-blue-500 text-white p-2 rounded hover:bg-blue-600 disabled:opacity-50"
      >
        {checking ? '检查中...' : '立即检查更新'}
      </button>

      {updateInfo && (
        <div className="mt-4 p-4 bg-gray-100 rounded">
          {updateInfo.hasUpdate ? (
            <div className="space-y-2">
              <h4 className="font-semibold text-green-600">发现新版本 {updateInfo.version}</h4>
              <p className="text-sm">{updateInfo.changelog || '暂无更新说明'}</p>
              <p className="text-xs text-gray-600">
                文件大小: {(updateInfo.updateSize / 1024 / 1024).toFixed(2)} MB
              </p>
              {updateInfo.isRequired && (
                <p className="text-xs text-red-600">这是一个重要更新，建议立即安装</p>
              )}
            </div>
          ) : (
            <div className="text-green-600">当前版本已是最新版本</div>
          )}
        </div>
      )}

      <div className="mt-4 p-4 bg-gray-100 rounded">
        <h4 className="font-semibold mb-2">当前状态</h4>
        <div className="text-sm space-y-1">
          <p>当前版本: {config.currentVersion}</p>
          <p>自动更新: {config.enableAutoUpdate ? '已启用' : '已禁用'}</p>
          <p>检查间隔: {config.checkInterval / 60000} 分钟</p>
        </div>
      </div>
    </div>
  );
}

// 导出单例实例
export const autoUpdater = new AutoUpdater({
  enableAutoUpdate: true,
  checkInterval: 30 * 60 * 1000, // 30分钟
  updateURL: 'http://localhost:8080/api/v1/updates',
  currentVersion: '1.0.0',
  downloadPath: './downloads',
  backupPath: './backups',
  maxRetries: 3,
  timeout: 30000,
});

// 启动自动更新
if (typeof window !== 'undefined') {
  autoUpdater.startAutoCheck();
}