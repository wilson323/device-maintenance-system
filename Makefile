# =============================================================================
# 设备运维管理系统 - Makefile
# =============================================================================

# 项目配置
PROJECT_ROOT := $(shell pwd)
CLIENT_DIR := $(PROJECT_ROOT)/main
SERVER_DIR := $(PROJECT_ROOT)
BUILD_DIR := $(PROJECT_ROOT)/build
DIST_DIR := $(PROJECT_ROOT)/dist

# 版本信息
VERSION := $(shell cat package.json | grep -o '"version": *"[^"]*"' | cut -d'"' -f4)
BUILD_NUMBER := $(shell date +%Y%m%d-%H%M%S)

# 颜色定义
GREEN := \033[0;32m
YELLOW := \033[1;33m
BLUE := \033[0;34m
RED := \033[0;31m
NC := \033[0m # No Color

# 默认目标
.PHONY: help
help:
	@echo "设备运维管理系统 - 开发和部署工具"
	@echo ""
	@echo "用法: make [目标]"
	@echo ""
	@echo "开发环境:"
	@echo "  $(GREEN)dev-start$(NC)       - 启动完整开发环境"
	@echo "  $(GREEN)dev-stop$(NC)        - 停止开发环境"
	@echo "  $(GREEN)dev-restart$(NC)     - 重启开发环境"
	@echo "  $(GREEN)dev-status$(NC)      - 查看开发环境状态"
	@echo ""
	@echo "客户端构建:"
	@echo "  $(GREEN)build-client$(NC)     - 构建客户端应用"
	@echo "  $(GREEN)build-clean$(NC)     - 清理构建缓存"
	@echo "  $(GREEN)build-all$(NC)       - 构建所有平台客户端"
	@echo ""
	@echo "服务端构建:"
	@echo "  $(GREEN)build-server$(NC)     - 构建服务端应用"
	@echo "  $(GREEN)build-api$(NC)        - 构建API服务"
	@echo ""
	@echo "Docker 环境:"
	@echo "  $(GREEN)docker-build$(NC)     - 构建 Docker 镜像"
	@echo "  $(GREEN)docker-dev$(NC)       - 启动 Docker 开发环境"
	@echo "  $(GREEN)docker-prod$(NC)      - 启动 Docker 生产环境"
	@echo "  $(GREEN)docker-stop$(NC)      - 停止 Docker 服务"
	@echo ""
	@echo "测试:"
	@echo "  $(GREEN)test$(NC)             - 运行所有测试"
	@echo "  $(GREEN)test-unit$(NC)        - 运行单元测试"
	@echo "  $(GREEN)test-integration$(NC) - 运行集成测试"
	@echo ""
	@echo "部署:"
	@echo "  $(GREEN)deploy$(NC)           - 部署到生产环境"
	@echo "  $(GREEN)deploy-staging$(NC)    - 部署到测试环境"
	@echo "  $(GREEN)rollback$(NC)         - 回滚部署"
	@echo ""
	@echo "维护:"
	@echo "  $(GREEN)clean$(NC)            - 清理所有构建文件"
	@echo "  $(GREEN)logs$(NC)             - 查看应用日志"
	@echo "  $(GREEN)health$(NC)           - 健康检查"
	@echo ""
	@echo "信息:"
	@echo "  $(GREEN)info$(NC)             - 显示项目信息"
	@echo "  $(GREEN)version$(NC)          - 显示版本信息"
	@echo ""
	@echo "使用 'make help' 查看此帮助信息"

# =============================================================================
# 开发环境
# =============================================================================

.PHONY: dev-start
dev-start:
	@echo "$(BLUE)启动开发环境...$(NC)"
	@./scripts/dev-startup.sh

.PHONY: dev-stop
dev-stop:
	@echo "$(BLUE)停止开发环境...$(NC)"
	@./scripts/stop-dev.sh

.PHONY: dev-restart
dev-restart:
	@echo "$(BLUE)重启开发环境...$(NC)"
	@./scripts/stop-dev.sh
	@sleep 3
	@./scripts/dev-startup.sh

.PHONY: dev-status
dev-status:
	@echo "$(BLUE)开发环境状态...$(NC)"
	@ps aux | grep -E "(node|go)" | grep -v grep | head -10
	@echo ""
	@echo "$(BLUE)端口占用情况...$(NC)"
	@netstat -an | grep -E ":(3000|8080|8081|5432|6379)" | head -10

# =============================================================================
# 客户端构建
# =============================================================================

.PHONY: build-client
build-client:
	@echo "$(BLUE)构建客户端应用...$(NC)"
	@./scripts/build-client.sh --version $(VERSION) --platforms win32,darwin,linux

.PHONY: build-clean
build-clean:
	@echo "$(BLUE)清理构建缓存...$(NC)"
	@./scripts/build-client.sh --clean

.PHONY: build-all
build-all:
	@echo "$(BLUE)构建所有平台客户端...$(NC)"
	@./scripts/build-client.sh --version $(VERSION) --platforms all

.PHONY: build-windows
build-windows:
	@echo "$(BLUE)构建 Windows 客户端...$(NC)"
	@./scripts/build-client.sh --version $(VERSION) --platforms win32

.PHONY: build-macos
build-macos:
	@echo "$(BLUE)构建 macOS 客户端...$(NC)"
	@./scripts/build-client.sh --version $(VERSION) --platforms darwin

.PHONY: build-linux
build-linux:
	@echo "$(BLUE)构建 Linux 客户端...$(NC)"
	@./scripts/build-client.sh --version $(VERSION) --platforms linux

# =============================================================================
# 服务端构建
# =============================================================================

.PHONY: build-server
build-server:
	@echo "$(BLUE)构建服务端应用...$(NC)"
	@cd $(SERVER_DIR) && go build -ldflags="-X main.Version=$(VERSION) -X main.BuildNumber=$(BUILD_NUMBER)" -o bin/device-maintenance-api cmd/api/main.go

.PHONY: build-api
build-api:
	@echo "$(BLUE)构建 API 服务...$(NC)"
	@cd $(SERVER_DIR) && go build -ldflags="-X main.Version=$(VERSION) -X main.BuildNumber=$(BUILD_NUMBER)" -o bin/device-maintenance-api cmd/api/main.go

.PHONY: build-worker
build-worker:
	@echo "$(BLUE)构建 Worker 服务...$(NC)"
	@cd $(SERVER_DIR) && go build -ldflags="-X main.Version=$(VERSION) -X main.BuildNumber=$(BUILD_NUMBER)" -o bin/device-maintenance-worker cmd/worker/main.go

# =============================================================================
# Docker 环境
# =============================================================================

.PHONY: docker-build
docker-build:
	@echo "$(BLUE)构建 Docker 镜像...$(NC)"
	@./scripts/docker-dev.sh build

.PHONY: docker-dev
docker-dev:
	@echo "$(BLUE)启动 Docker 开发环境...$(NC)"
	@./scripts/docker-dev.sh dev

.PHONY: docker-prod
docker-prod:
	@echo "$(BLUE)启动 Docker 生产环境...$(NC)"
	@./scripts/docker-dev.sh prod

.PHONY: docker-stop
docker-stop:
	@echo "$(BLUE)停止 Docker 服务...$(NC)"
	@./scripts/docker-dev.sh stop

.PHONY: docker-logs
docker-logs:
	@echo "$(BLUE)查看 Docker 日志...$(NC)"
	@./scripts/docker-dev.sh logs

# =============================================================================
# 测试
# =============================================================================

.PHONY: test
test:
	@echo "$(BLUE)运行所有测试...$(NC)"
	@cd $(SERVER_DIR) && go test ./... -v

.PHONY: test-unit
test-unit:
	@echo "$(BLUE)运行单元测试...$(NC)"
	@cd $(SERVER_DIR) && go test ./tests/unit/... -v

.PHONY: test-integration
test-integration:
	@echo "$(BLUE)运行集成测试...$(NC)"
	@cd $(SERVER_DIR) && go test ./tests/integration/... -v

.PHONY: test-coverage
test-coverage:
	@echo "$(BLUE)运行测试覆盖率...$(NC)"
	@cd $(SERVER_DIR) && go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out -o coverage.html

# =============================================================================
# 部署
# =============================================================================

.PHONY: deploy
deploy:
	@echo "$(BLUE)部署到生产环境...$(NC)"
	@DEPLOY_ENV=production ./scripts/deploy.sh deploy

.PHONY: deploy-staging
deploy-staging:
	@echo "$(BLUE)部署到测试环境...$(NC)"
	@DEPLOY_ENV=staging ./scripts/deploy.sh deploy

.PHONY: rollback
rollback:
	@echo "$(RED)回滚部署...$(NC)"
	@read -p "请输入要回滚的版本: " version; \
	./scripts/deploy.sh rollback $$version

# =============================================================================
# 维护
# =============================================================================

.PHONY: clean
clean:
	@echo "$(BLUE)清理构建文件...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DIST_DIR)
	@rm -rf $(CLIENT_DIR)/dist
	@rm -rf $(CLIENT_DIR)/node_modules
	@rm -rf $(SERVER_DIR)/bin
	@rm -f *.log
	@find . -name "*.log" -delete

.PHONY: logs
logs:
	@echo "$(BLUE)查看应用日志...$(NC)"
	@./scripts/deploy.sh logs

.PHONY: health
health:
	@echo "$(BLUE)健康检查...$(NC)"
	@./scripts/deploy.sh health

# =============================================================================
# 数据库
# =============================================================================

.PHONY: db-start
db-start:
	@echo "$(BLUE)启动数据库...$(NC)"
	@docker-compose up -d postgres redis

.PHONY: db-stop
db-stop:
	@echo "$(BLUE)停止数据库...$(NC)"
	@docker-compose down

.PHONY: db-migrate
db-migrate:
	@echo "$(BLUE)运行数据库迁移...$(NC)"
	@cd $(SERVER_DIR) && go run cmd/migrate/main.go

.PHONY: db-backup
db-backup:
	@echo "$(BLUE)备份数据库...$(NC)"
	@./scripts/deploy.sh backup

# =============================================================================
# 信息
# =============================================================================

.PHONY: info
info:
	@echo "$(BLUE)项目信息...$(NC)"
	@echo "项目名称: 设备运维管理系统"
	@echo "版本: $(VERSION)"
	@echo "构建号: $(BUILD_NUMBER)"
	@echo "项目根目录: $(PROJECT_ROOT)"
	@echo ""
	@echo "$(BLUE)目录结构...$(NC)"
	@ls -la $(PROJECT_ROOT) | head -10

.PHONY: version
version:
	@echo "$(BLUE)版本信息...$(NC)"
	@echo "版本: $(VERSION)"
	@echo "构建号: $(BUILD_NUMBER)"
	@echo "构建时间: $(shell date)"

# =============================================================================
# 快捷命令
# =============================================================================

.PHONY: quick-dev
quick-dev: dev-start
	@echo "$(GREEN)快速开发环境启动完成！$(NC)"
	@echo "客户端: http://localhost:3000"
	@echo "服务端: http://localhost:8080"
	@echo "API文档: http://localhost:8080/api/v1/docs"

.PHONY: quick-build
quick-build: build-client build-server
	@echo "$(GREEN)快速构建完成！$(NC)"
	@echo "客户端构建文件: $(DIST_DIR)"
	@echo "服务端二进制: $(SERVER_DIR)/bin"

# =============================================================================
# 安全和权限
# =============================================================================

.PHONY: fix-permissions
fix-permissions:
	@echo "$(BLUE)修复文件权限...$(NC)"
	@chmod +x scripts/*.sh
	@chmod +x Makefile
	@find . -name "*.sh" -exec chmod +x {} \;

# 防止使用Makefile的默认目标
.DEFAULT_GOAL := help

# 禁用内置规则
.SUFFIXES: