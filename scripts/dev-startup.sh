#!/bin/bash

# =============================================================================
# 设备运维管理系统 - 开发环境启动脚本
# =============================================================================

set -e  # 遇到错误立即退出

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目路径
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLIENT_DIR="$PROJECT_ROOT/main"
SERVER_DIR="$PROJECT_ROOT"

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

# 检查依赖
check_dependencies() {
    log_info "检查系统依赖..."

    # 检查 Node.js
    if ! command -v node &> /dev/null; then
        log_error "Node.js 未安装，请先安装 Node.js 16+"
        exit 1
    fi

    # 检查 npm
    if ! command -v npm &> /dev/null; then
        log_error "npm 未安装"
        exit 1
    fi

    # 检查 Go
    if ! command -v go &> /dev/null; then
        log_error "Go 未安装，请先安装 Go 1.19+"
        exit 1
    fi

    # 检查 Docker (可选)
    if ! command -v docker &> /dev/null; then
        log_warning "Docker 未安装，某些功能可能不可用"
    fi

    log_success "依赖检查完成"
}

# 安装客户端依赖
install_client_deps() {
    log_info "安装客户端依赖..."

    cd "$CLIENT_DIR"

    # 检查是否已安装依赖
    if [ ! -d "node_modules" ]; then
        log_info "安装 Node.js 依赖..."
        npm install
        log_success "客户端依赖安装完成"
    else
        log_info "客户端依赖已存在，跳过安装"
    fi
}

# 安装服务端依赖
install_server_deps() {
    log_info "安装服务端依赖..."

    cd "$SERVER_DIR"

    # 检查 go.mod
    if [ ! -f "go.mod" ]; then
        log_error "go.mod 文件不存在"
        exit 1
    fi

    # 下载 Go 模块
    log_info "下载 Go 模块..."
    go mod download
    go mod tidy

    log_success "服务端依赖安装完成"
}

# 启动数据库服务
start_database() {
    log_info "启动数据库服务..."

    cd "$PROJECT_ROOT"

    # 检查 docker-compose 是否存在
    if [ ! -f "docker-compose.yml" ]; then
        log_warning "docker-compose.yml 不存在，跳过数据库启动"
        return
    fi

    # 启动数据库服务
    if command -v docker &> /dev/null; then
        log_info "启动 PostgreSQL 和 Redis..."
        docker-compose up -d postgres redis

        # 等待数据库启动
        log_info "等待数据库启动..."
        sleep 10

        log_success "数据库服务启动完成"
    else
        log_warning "Docker 未安装，请手动启动数据库服务"
    fi
}

# 运行数据库迁移
run_migrations() {
    log_info "运行数据库迁移..."

    cd "$SERVER_DIR"

    # 运行迁移
    if [ -f "cmd/migrate/main.go" ]; then
        go run cmd/migrate/main.go
        log_success "数据库迁移完成"
    else
        log_warning "迁移脚本不存在，跳过迁移"
    fi
}

# 启动服务端
start_server() {
    log_info "启动服务端..."

    cd "$SERVER_DIR"

    # 检查端口是否被占用
    if lsof -i :8080 >/dev/null 2>&1; then
        log_warning "端口 8080 已被占用，尝试使用端口 8081"
        export PORT=8081
    else
        export PORT=8080
    fi

    # 启动 API 服务器
    log_info "启动 API 服务器 (端口: $PORT)..."
    nohup go run cmd/api/main.go --port=$PORT --debug > server.log 2>&1 &
    SERVER_PID=$!

    # 等待服务启动
    sleep 5

    # 检查服务是否启动成功
    if curl -s http://localhost:$PORT/health >/dev/null 2>&1; then
        log_success "服务端启动成功 (PID: $SERVER_PID, 端口: $PORT)"
        echo $SERVER_PID > "$PROJECT_ROOT/.server.pid"
    else
        log_error "服务端启动失败"
        tail -n 20 server.log
        exit 1
    fi
}

# 启动客户端
start_client() {
    log_info "启动客户端..."

    cd "$CLIENT_DIR"

    # 检查是否已构建
    if [ ! -d "dist" ]; then
        log_info "构建客户端..."
        npm run build
    fi

    # 启动开发服务器
    log_info "启动客户端开发服务器..."
    nohup npm start > client.log 2>&1 &
    CLIENT_PID=$!

    # 等待客户端启动
    sleep 10

    log_success "客户端启动成功 (PID: $CLIENT_PID)"
    echo $CLIENT_PID > "$PROJECT_ROOT/.client.pid"
}

# 显示访问信息
show_access_info() {
    local server_port=${PORT:-8080}

    echo ""
    echo "===================================================================="
    echo "🚀 设备运维管理系统开发环境启动成功！"
    echo "===================================================================="
    echo ""
    echo "📊 服务端 API:"
    echo "   - 健康检查: http://localhost:$server_port/health"
    echo "   - API 文档: http://localhost:$server_port/api/v1/docs"
    echo "   - 设备管理: http://localhost:$server_port/api/v1/devices"
    echo ""
    echo "💻 客户端应用:"
    echo "   - 开发服务器: http://localhost:3000"
    echo "   - Electron 应用: 自动启动"
    echo ""
    echo "📝 日志文件:"
    echo "   - 服务端日志: $PROJECT_ROOT/server.log"
    echo "   - 客户端日志: $PROJECT_ROOT/client.log"
    echo ""
    echo "🛠️  管理命令:"
    echo "   - 查看进程: ps aux | grep -E '(node|go)'"
    echo "   - 停止服务: $PROJECT_ROOT/scripts/stop-dev.sh"
    echo "   - 查看日志: tail -f $PROJECT_ROOT/server.log"
    echo ""
    echo "⚡  快速测试:"
    echo "   - curl http://localhost:$server_port/health"
    echo "   - curl http://localhost:3000"
    echo ""
    echo "===================================================================="
}

# 主函数
main() {
    echo ""
    echo "🚀 设备运维管理系统 - 开发环境启动"
    echo "===================================================================="

    # 切换到项目根目录
    cd "$PROJECT_ROOT"

    # 执行启动步骤
    check_dependencies
    install_client_deps
    install_server_deps
    start_database
    run_migrations
    start_server
    start_client

    # 显示访问信息
    show_access_info

    log_success "开发环境启动完成！"
}

# 脚本选项
case "${1:-}" in
    "deps")
        log_info "仅安装依赖..."
        check_dependencies
        install_client_deps
        install_server_deps
        ;;
    "db")
        log_info "仅启动数据库..."
        start_database
        run_migrations
        ;;
    "server")
        log_info "仅启动服务端..."
        start_server
        ;;
    "client")
        log_info "仅启动客户端..."
        install_client_deps
        start_client
        ;;
    "help"|"-h"|"--help")
        echo "用法: $0 [选项]"
        echo ""
        echo "选项:"
        echo "  deps     - 仅安装依赖"
        echo "  db       - 仅启动数据库"
        echo "  server   - 仅启动服务端"
        echo "  client   - 仅启动客户端"
        echo "  help     - 显示帮助信息"
        echo ""
        echo "默认行为: 启动完整开发环境"
        ;;
    *)
        main
        ;;
esac