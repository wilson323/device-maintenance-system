#!/bin/bash

# 使用GitHub CLI创建仓库
echo "🚀 使用GitHub CLI创建仓库"
echo "================================"

# 检查是否安装了GitHub CLI
if ! command -v gh &> /dev/null; then
    echo "❌ GitHub CLI未安装"
    echo ""
    echo "安装GitHub CLI:"
    echo "Ubuntu/Debian:"
    echo "  sudo apt update && sudo apt install gh"
    echo ""
    echo "CentOS/RHEL:"
    echo "  sudo dnf install gh"
    echo ""
    echo "macOS:"
    echo "  brew install gh"
    echo ""
    echo "Windows:"
    echo "  下载: https://github.com/cli/cli/releases"
    echo ""
    exit 1
fi

echo "✅ GitHub CLI已安装"

# 检查是否已登录
if ! gh auth status &> /dev/null; then
    echo "❌ 未登录GitHub"
    echo "请先登录GitHub CLI:"
    echo "  gh auth login"
    echo ""
    echo "选择:"
    echo "  - GitHub.com"
    echo "  - HTTPS协议"
    echo "  - 使用浏览器认证"
    echo ""
    exit 1
fi

echo "✅ GitHub CLI已登录"

# 显示当前用户
echo "当前用户: $(gh api user --jq '.login')"

# 创建仓库
echo "📦 创建GitHub仓库..."

gh repo create device-maintenance-system \
  --description "完整的设备运维管理系统 - Electron + React + Go" \
  --public \
  --source=. \
  --remote=origin \
  --push

if [ $? -eq 0 ]; then
    echo ""
    echo "🎉 成功! GitHub仓库创建并代码已上传"
    echo "================================"
    echo "📋 仓库信息:"
    echo "   名称: device-maintenance-system"
    echo "   地址: https://github.com/$(gh api user --jq '.login')/device-maintenance-system"
    echo "   状态: 公开"
    echo ""
    echo "🔗 访问: https://github.com/$(gh api user --jq '.login')/device-maintenance-system"
    echo "================================"
else
    echo "❌ 仓库创建失败"
    exit 1
fi