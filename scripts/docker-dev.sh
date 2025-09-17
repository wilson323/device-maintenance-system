#!/bin/bash

# =============================================================================
# 设备运维管理系统 - Docker 开发环境脚本
# =============================================================================

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

# 项目路径
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_DIR="$PROJECT_ROOT/deployments/docker"

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_docker() {
    echo -e "${PURPLE}[DOCKER]${NC} $1"
}

# 检查 Docker
check_docker() {
    log_info "检查 Docker 环境..."

    if ! command -v docker &> /dev/null; then
        log_error "Docker 未安装，请先安装 Docker"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null; then
        log_error "Docker Compose 未安装，请先安装 Docker Compose"
        exit 1
    fi

    # 检查 Docker 是否运行
    if ! docker info >/dev/null 2>&1; then
        log_error "Docker 服务未运行，请启动 Docker 服务"
        exit 1
    fi

    log_success "Docker 环境检查完成"
}

# 创建 Docker 网络
create_network() {
    log_docker "创建 Docker 网络..."

    cd "$PROJECT_ROOT"

    # 创建网络
    if ! docker network inspect device-maintenance-network >/dev/null 2>&1; then
        docker network create device-maintenance-network
        log_success "Docker 网络创建完成"
    else
        log_info "Docker 网络已存在"
    fi
}

# 构建服务端镜像
build_server_image() {
    log_docker "构建服务端镜像..."

    cd "$PROJECT_ROOT"

    # 检查 Dockerfile 是否存在
    if [ ! -f "Dockerfile" ]; then
        log_error "Dockerfile 不存在"
        exit 1
    fi

    # 构建镜像
    docker build -t device-maintenance-server:latest .

    log_success "服务端镜像构建完成"
}

# 构建客户端镜像
build_client_image() {
    log_docker "构建客户端镜像..."

    cd "$PROJECT_ROOT"

    # 检查客户端 Dockerfile 是否存在
    if [ ! -f "Dockerfile.client" ]; then
        log_warning "客户端 Dockerfile 不存在，跳过客户端镜像构建"
        return
    fi

    # 构建镜像
    docker build -f Dockerfile.client -t device-maintenance-client:latest .

    log_success "客户端镜像构建完成"
}

# 启动开发环境
start_dev_environment() {
    log_docker "启动开发环境..."

    cd "$COMPOSE_DIR"

    # 检查 docker-compose.yml 是否存在
    if [ ! -f "docker-compose.dev.yml" ]; then
        log_error "docker-compose.dev.yml 不存在"
        exit 1
    fi

    # 启动服务
    docker-compose -f docker-compose.dev.yml up -d

    # 等待服务启动
    log_info "等待服务启动..."
    sleep 30

    log_success "开发环境启动完成"
}

# 启动生产环境
start_prod_environment() {
    log_docker "启动生产环境..."

    cd "$COMPOSE_DIR"

    # 检查 docker-compose.yml 是否存在
    if [ ! -f "docker-compose.prod.yml" ]; then
        log_error "docker-compose.prod.yml 不存在"
        exit 1
    fi

    # 启动服务
    docker-compose -f docker-compose.prod.yml up -d

    # 等待服务启动
    log_info "等待服务启动..."
    sleep 30

    log_success "生产环境启动完成"
}

# 停止所有服务
stop_services() {
    log_docker "停止所有服务..."

    cd "$COMPOSE_DIR"

    # 停止所有服务
    docker-compose down

    log_success "所有服务已停止"
}

# 清理 Docker 资源
cleanup_docker() {
    log_docker "清理 Docker 资源..."

    # 停止所有容器
    cd "$COMPOSE_DIR"
    docker-compose down -v --remove-orphans

    # 删除未使用的镜像
    docker image prune -f

    # 删除未使用的网络
    docker network prune -f

    log_success "Docker 资源清理完成"
}

# 查看服务状态
show_status() {
    log_docker "查看服务状态..."

    cd "$COMPOSE_DIR"

    # 显示容器状态
    docker-compose ps

    echo ""
    echo "🔍 详细信息:"
    echo "   - 查看日志: docker-compose logs -f"
    echo "   - 进入容器: docker-compose exec <service> bash"
    echo "   - 重启服务: docker-compose restart <service>"
    echo ""
}

# 查看服务日志
show_logs() {
    log_docker "查看服务日志..."

    cd "$COMPOSE_DIR"

    # 显示日志
    docker-compose logs -f "$@"
}

# 更新服务
update_services() {
    log_docker "更新服务..."

    # 重新构建镜像
    build_server_image
    build_client_image

    # 重新启动服务
    cd "$COMPOSE_DIR"
    docker-compose up -d --force-recreate

    log_success "服务更新完成"
}

# 备份数据库
backup_database() {
    log_docker "备份数据库..."

    cd "$PROJECT_ROOT"

    # 创建备份目录
    mkdir -p backups

    # 备份 PostgreSQL
    docker exec device-maintenance-postgres pg_dump -U admin device_maintenance > backups/postgres-$(date +%Y%m%d-%H%M%S).sql

    # 备份 Redis
    docker exec device-maintenance-redis redis-cli SAVE
    docker cp device-maintenance-redis:/data/dump.rdb backups/redis-$(date +%Y%m%d-%H%M%S).rdb

    log_success "数据库备份完成"
}

# 恢复数据库
restore_database() {
    log_docker "恢复数据库..."

    if [ -z "$1" ]; then
        log_error "请指定备份文件路径"
        exit 1
    fi

    # 恢复 PostgreSQL
    docker exec -i device-maintenance-postgres psql -U admin device_maintenance < "$1"

    log_success "数据库恢复完成"
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  dev          - 启动开发环境"
    echo "  prod         - 启动生产环境"
    echo "  stop         - 停止所有服务"
    echo "  restart      - 重启所有服务"
    echo "  status       - 查看服务状态"
    echo "  logs         - 查看服务日志"
    echo "  update       - 更新服务"
    echo "  backup       - 备份数据库"
    echo "  restore FILE - 恢复数据库"
    echo "  cleanup      - 清理 Docker 资源"
    echo "  build        - 构建镜像"
    echo "  network      - 创建 Docker 网络"
    echo "  help         - 显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 dev"
    echo "  $0 logs --tail=100 api"
    echo "  $0 backup"
    echo "  $0 restore backups/postgres-20231201-120000.sql"
}

# 主函数
main() {
    case "${1:-help}" in
        "dev")
            check_docker
            create_network
            build_server_image
            build_client_image
            start_dev_environment
            show_status
            ;;
        "prod")
            check_docker
            create_network
            build_server_image
            start_prod_environment
            show_status
            ;;
        "stop")
            stop_services
            ;;
        "restart")
            stop_services
            sleep 5
            start_dev_environment
            show_status
            ;;
        "status")
            show_status
            ;;
        "logs")
            shift
            show_logs "$@"
            ;;
        "update")
            update_services
            ;;
        "backup")
            backup_database
            ;;
        "restore")
            shift
            restore_database "$@"
            ;;
        "cleanup")
            cleanup_docker
            ;;
        "build")
            check_docker
            build_server_image
            build_client_image
            ;;
        "network")
            check_docker
            create_network
            ;;
        "help"|"-h"|"--help")
            show_help
            ;;
        *)
            log_error "未知命令: $1"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"