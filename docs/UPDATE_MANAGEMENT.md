# 客户端下载和更新管理系统

## 📋 系统概述

设备运维管理系统现在支持完整的客户端下载和自动更新功能，包括版本管理、文件下载、统计监控和自动更新机制。

## 🚀 核心功能

### 1. **版本管理系统**
- 支持多平台版本管理（Windows、macOS、Linux）
- 版本号管理和兼容性检查
- 版本发布和生命周期管理
- 自动清理旧版本

### 2. **文件下载服务**
- 高性能文件下载
- 文件完整性校验（MD5 + SHA256）
- 下载进度跟踪
- 并发下载控制

### 3. **自动更新机制**
- 自动检查更新
- 后台下载更新
- 可配置的更新策略
- 重要更新强制安装

### 4. **下载统计和日志**
- 完整的下载记录
- 平台和版本统计
- 用户行为分析
- 实时监控面板

## 📁 API接口

### 更新检查
```bash
POST /api/v1/updates/check
Content-Type: application/json

{
  "current_version": "1.0.0",
  "platform": "windows",
  "arch": "amd64",
  "channel": "stable"
}
```

### 文件下载
```bash
GET /api/v1/updates/download/{filename}
Headers:
  - MD5: 文件MD5校验值
  - X-SHA256: 文件SHA256校验值
```

### 版本管理
```bash
# 获取版本列表
GET /api/v1/updates/versions?page=1&pageSize=10

# 上传新版本
POST /api/v1/updates/upload
Content-Type: multipart/form-data

# 删除版本
DELETE /api/v1/updates/versions/{versionId}
```

### 统计信息
```bash
GET /api/v1/updates/stats
```

## 🔧 客户端集成

### Electron客户端集成

#### 1. 主进程集成
```typescript
// main/src/main.ts
import { MainUpdater, createDefaultUpdater } from './updater'

// 初始化更新器
const mainUpdater = createDefaultUpdater()
mainUpdater.initialize()

// IPC处理器
ipcMain.handle('check-for-update', async () => {
  return await mainUpdater.checkForUpdate()
})
```

#### 2. 渲染进程集成
```typescript
// src/utils/autoUpdater.ts
import { useAutoUpdater, UpdateSettings } from './autoUpdater'

// 在React组件中使用
function App() {
  const { checkForUpdate, status } = useAutoUpdater(config)

  return (
    <UpdateSettings
      config={config}
      onConfigChange={setConfig}
    />
  )
}
```

#### 3. 自动更新配置
```typescript
const updateConfig = {
  enableAutoUpdate: true,
  checkInterval: 30 * 60 * 1000, // 30分钟
  updateURL: 'http://localhost:8080/api/v1/updates',
  currentVersion: '1.0.0',
  downloadPath: './downloads',
  backupPath: './backups',
  autoQuit: false,
  showProgressDialog: true
}
```

## 📊 管理功能

### 1. 版本上传
```bash
# 使用curl上传版本
curl -X POST \
  http://localhost:8080/api/v1/updates/upload \
  -H 'Content-Type: multipart/form-data' \
  -F 'file=@device-maintenance-client-1.0.1.exe' \
  -F 'version=1.0.1' \
  -F 'platform=windows' \
  -F 'arch=amd64' \
  -F 'changelog=Bug fixes and improvements' \
  -F 'is_stable=true'
```

### 2. 版本管理
```bash
# 查看版本列表
curl http://localhost:8080/api/v1/updates/versions

# 删除版本
curl -X DELETE http://localhost:8080/api/v1/updates/versions/{versionId}

# 获取统计信息
curl http://localhost:8080/api/v1/updates/stats
```

## 🛠️ 部署配置

### 1. 服务端配置
```yaml
# config.yaml
update:
  enable_auto_update: true
  check_interval: 30m
  max_concurrent_downloads: 10
  storage_path: "./releases"
  max_file_size: 500MB
  allowed_platforms: ["windows", "macos", "linux"]
  cleanup_old_versions: true
  keep_versions_count: 5
```

### 2. 客户端配置
```typescript
// 客户端更新配置
const config = {
  enableAutoUpdate: true,
  checkInterval: 30 * 60 * 1000, // 30分钟
  updateURL: 'https://api.yourdomain.com/api/v1/updates',
  currentVersion: '1.0.0',
  downloadPath: path.join(app.getPath('userData'), 'updates'),
  backupPath: path.join(app.getPath('userData'), 'backups'),
  autoQuit: false,
  showProgressDialog: true
}
```

## 📈 监控和统计

### 1. 关键指标
- 总下载次数
- 今日下载次数
- 本周下载次数
- 本月下载次数
- 平台分布统计
- 版本分布统计

### 2. 实时监控
```bash
# 查看统计信息
curl http://localhost:8080/api/v1/updates/stats

# 响应示例
{
  "total_downloads": 1000,
  "downloads_today": 50,
  "downloads_this_week": 300,
  "downloads_this_month": 800,
  "platform_stats": {
    "windows": 600,
    "macos": 300,
    "linux": 100
  },
  "version_stats": {
    "1.0.0": 500,
    "1.0.1": 300,
    "1.0.2": 200
  },
  "latest_version": {
    "version": "1.0.2",
    "platform": "windows",
    "arch": "amd64"
  }
}
```

## 🔒 安全特性

### 1. 文件完整性校验
- MD5和SHA256双重校验
- 文件大小验证
- 文件类型检查

### 2. 下载安全
- 文件路径验证
- 文件大小限制
- 并发下载控制

### 3. 用户隐私
- IP地址记录
- 用户代理记录
- 下载行为分析

## 🚀 使用指南

### 1. 首次设置
1. 配置服务端更新API
2. 设置客户端更新URL
3. 上传第一个版本
4. 测试更新流程

### 2. 发布新版本
1. 构建客户端应用
2. 上传到更新服务器
3. 更新版本号和变更日志
4. 验证下载和安装

### 3. 监控更新
1. 查看下载统计
2. 监控更新成功率
3. 分析用户行为
4. 优化更新策略

## 🔧 故障排除

### 1. 常见问题
- **下载失败**: 检查网络连接和服务器状态
- **安装失败**: 检查文件权限和磁盘空间
- **更新检查失败**: 检查API配置和网络连接

### 2. 调试方法
```bash
# 查看服务端日志
tail -f /var/log/device-maintenance/api.log

# 检查客户端日志
tail -f ~/Library/Logs/device-maintenance-client/main.log

# 测试API连接
curl http://localhost:8080/api/v1/updates/check
```

### 3. 性能优化
- 配置合适的并发下载数量
- 启用文件压缩
- 使用CDN加速下载
- 定期清理旧版本

## 📝 API文档

完整的API文档请参考：[API Documentation](./API_DOCUMENTATION.md)

## 🎯 最佳实践

1. **版本管理**: 使用语义化版本控制
2. **安全更新**: 重要更新启用强制安装
3. **用户体验**: 提供详细的更新说明
4. **监控统计**: 定期分析更新数据
5. **性能优化**: 合理配置更新参数

---

通过这套完整的客户端下载和更新管理系统，您可以轻松管理客户端的版本发布、更新推送和用户统计，确保用户始终使用最新版本的应用程序。