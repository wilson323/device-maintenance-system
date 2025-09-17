#!/bin/bash

# 创建GitHub仓库脚本
# 使用: GITHUB_TOKEN=your_token ./create-github-repo.sh

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
REPO_NAME="device-maintenance-system"
REPO_DESCRIPTION="完整的设备运维管理系统 - Electron + React + Go"
REPO_PRIVATE=false
USERNAME="wilson323"  # 替换为您的GitHub用户名

echo -e "${BLUE}创建GitHub仓库...${NC}"

# 检查GITHUB_TOKEN
if [ -z "$GITHUB_TOKEN" ]; then
    echo -e "${RED}错误: 请设置 GITHUB_TOKEN 环境变量${NC}"
    echo -e "${YELLOW}使用方法: export GITHUB_TOKEN=your_github_token${NC}"
    exit 1
fi

# 创建GitHub仓库
echo -e "${BLUE}创建仓库: $REPO_NAME${NC}"

response=$(curl -s -X POST \
  -H "Authorization: token $GITHUB_TOKEN" \
  -H "Accept: application/vnd.github.v3+json" \
  https://api.github.com/user/repos \
  -d "{
    \"name\": \"$REPO_NAME\",
    \"description\": \"$REPO_DESCRIPTION\",
    \"private\": $REPO_PRIVATE,
    \"auto_init\": false,
    \"has_issues\": true,
    \"has_projects\": true,
    \"has_wiki\": true,
    \"has_downloads\": true
  }")

# 检查是否创建成功
if echo "$response" | grep -q "full_name"; then
    repo_url=$(echo "$response" | grep -o '"clone_url": "[^"]*' | cut -d'"' -f4)
    echo -e "${GREEN}✅ 仓库创建成功!${NC}"
    echo -e "${GREEN}仓库地址: $repo_url${NC}"

    # 添加远程仓库
    git remote add origin "$repo_url"
    echo -e "${GREEN}✅ 远程仓库已添加${NC}"

    echo -e "${YELLOW}现在可以运行 git push -u origin master 上传代码${NC}"
else
    echo -e "${RED}❌ 仓库创建失败${NC}"
    echo "$response"
    exit 1
fi