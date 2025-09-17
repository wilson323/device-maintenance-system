# GitHub仓库创建指南

由于token认证问题，请手动创建GitHub仓库：

## 步骤1：手动创建GitHub仓库

1. 访问 https://github.com
2. 登录您的账号（wilson323）
3. 点击右上角的 "+" 图标
4. 选择 "New repository"
5. 填写仓库信息：
   - Repository name: `device-maintenance-system`
   - Description: `完整的设备运维管理系统 - Electron + React + Go`
   - 设置为 Public（不要勾选Private）
   - 不要勾选 "Add a README file"
   - 不要勾选 "Add .gitignore"
   - 不要勾选 "Add a license"

6. 点击 "Create repository"

## 步骤2：配置本地仓库

```bash
# 设置远程仓库（替换为您创建的仓库URL）
git remote add origin https://github.com/wilson323/device-maintenance-system.git

# 推送代码到GitHub
git push -u origin master
```

## 步骤3：验证上传

访问 https://github.com/wilson323/device-maintenance-system 查看上传的代码

## 可能的问题解决

### Token无效
如果您想使用token自动化，需要：
1. 访问 https://github.com/settings/tokens
2. 点击 "Generate new token (classic)"
3. 选择 'repo' 权限
4. 生成新的token
5. 使用新token重试

### 权限问题
确保您的GitHub账号有创建仓库的权限，并且token具有完整的repo权限。

## 手动创建后的操作

仓库创建成功后，我会帮您：
1. 更新所有配置文件中的仓库地址
2. 配置自动化部署
3. 设置GitHub Actions
4. 测试完整的CI/CD流程