#!/bin/bash

# 一键创建GitHub仓库并上传代码
echo "🚀 设备运维管理系统 - GitHub仓库创建和上传"
echo "=================================================="

# 检查git状态
if [ ! -d ".git" ]; then
    echo "❌ 错误: 当前目录不是Git仓库"
    exit 1
fi

echo "✅ Git仓库检查通过"

# 检查GitHub token
if [ -z "$GITHUB_TOKEN" ]; then
    echo "❌ 错误: 请设置 GITHUB_TOKEN 环境变量"
    echo ""
    echo "获取步骤:"
    echo "1. 访问: https://github.com/settings/tokens"
    echo "2. 点击 'Generate new token (classic)'"
    echo "3. 选择 'repo' 权限"
    echo "4. 生成并复制token"
    echo "5. 运行: export GITHUB_TOKEN=your_token_here"
    echo ""
    exit 1
fi

echo "✅ GitHub token 已设置"

# 创建GitHub仓库
echo "📦 创建GitHub仓库..."
./create-github-repo.sh

if [ $? -eq 0 ]; then
    echo "✅ 仓库创建成功"

    # 推送代码
    echo "📤 上传代码到GitHub..."
    git push -u origin master

    if [ $? -eq 0 ]; then
        echo ""
        echo "🎉 成功! 代码已上传到GitHub"
        echo "=================================================="
        echo "📋 下一步:"
        echo "   1. 访问您的GitHub仓库查看代码"
        echo "   2. 更新配置文件中的仓库地址"
        echo "   3. 测试构建和部署流程"
        echo "=================================================="
    else
        echo "❌ 代码推送失败"
    fi
else
    echo "❌ 仓库创建失败"
fi