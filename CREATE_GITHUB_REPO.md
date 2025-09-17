# GitHub仓库创建 - 网页界面步骤

## 方法一：网页界面创建（推荐）

### 步骤1：登录GitHub
1. 打开浏览器，访问 https://github.com
2. 使用您的账号登录：
   - 用户名：wilson323
   - 邮箱：102012858@qq.com

### 步骤2：创建新仓库
1. 点击页面右上角的 **"+"** 图标
2. 选择 **"New repository"**

### 步骤3：填写仓库信息
- **Repository name**: `device-maintenance-system`
- **Description**: `完整的设备运维管理系统 - Electron + React + Go`
- **Public** ✓ (选择公开)
- **Private** (不要选择)
- 不要勾选 **"Add a README file"**
- 不要勾选 **"Add .gitignore"**
- 不要勾选 **"Add a license"**

### 步骤4：创建仓库
点击 **"Create repository"** 按钮

### 步骤5：上传代码
仓库创建后，页面会显示仓库地址。运行以下命令：

```bash
# 设置远程仓库
git remote add origin https://github.com/wilson323/device-maintenance-system.git

# 推送代码
git push -u origin master
```

## 方法二：使用GitHub CLI

### 安装GitHub CLI
```bash
# Ubuntu/Debian
sudo apt update && sudo apt install gh

# CentOS/RHEL
sudo dnf install gh

# macOS
brew install gh
```

### 登录GitHub
```bash
gh auth login
```

### 创建仓库
```bash
./scripts/github-create-cli.sh
```

## 验证创建成功

访问以下地址查看是否创建成功：
https://github.com/wilson323/device-maintenance-system

## 创建成功后

告诉我仓库创建成功，我会帮您：
1. 更新所有配置文件中的仓库地址
2. 配置GitHub Actions
3. 设置自动化部署
4. 测试CI/CD流程

## 问题解决

### 如果Token无效
- Token可能已过期或权限不足
- 建议使用网页界面创建
- 或者重新生成GitHub Personal Access Token

### 如果权限不足
- 确保账号有创建仓库的权限
- 检查是否被限制创建公开仓库