#!/bin/bash

# =============================================================================
# 设备运维管理系统 - 开发环境停止脚本
# =============================================================================

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目路径
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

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

# 停止服务端
stop_server() {
    log_info "停止服务端..."

    # 从 PID 文件读取进程 ID
    if [ -f "$PROJECT_ROOT/.server.pid" ]; then
        SERVER_PID=$(cat "$PROJECT_ROOT/.server.pid")

        # 检查进程是否存在
        if ps -p $SERVER_PID > /dev/null 2>&1; then
            kill $SERVER_PID
            log_success "服务端已停止 (PID: $SERVER_PID)"
        else
            log_warning "服务端进程不存在"
        fi

        # 删除 PID 文件
        rm -f "$PROJECT_ROOT/.server.pid"
    else
        # 尝试通过进程名查找
        SERVER_PIDS=$(ps aux | grep "go run cmd/api/main.go" | grep -v grep | awk '{print $2}')
        if [ -n "$SERVER_PIDS" ]; then
            echo "$SERVER_PIDS" | xargs kill -9
            log_success "服务端已停止"
        else
            log_warning "未找到运行中的服务端进程"
        fi
    fi
}

# 停止客户端
stop_client() {
    log_info "停止客户端..."

    # 从 PID 文件读取进程 ID
    if [ -f "$PROJECT_ROOT/.client.pid" ]; then
        CLIENT_PID=$(cat "$PROJECT_ROOT/.client.pid")

        # 检查进程是否存在
        if ps -p $CLIENT_PID > /dev/null 2>&1; then
            kill $CLIENT_PID
            log_success "客户端已停止 (PID: $CLIENT_PID)"
        else
            log_warning "客户端进程不存在"
        fi

        # 删除 PID 文件
        rm -f "$PROJECT_ROOT/.client.pid"
    else
        # 尝试通过进程名查找
        CLIENT_PIDS=$(ps aux | grep "npm start" | grep -v grep | awk '{print $2}')
        if [ -n "$CLIENT_PIDS" ]; then
            echo "$CLIENT_PIDS" | xargs kill -9
            log_success "客户端已停止"
        else
            log_warning "未找到运行中的客户端进程"
        fi
    fi

    # 停止 Electron 进程
    ELECTRON_PIDS=$(ps aux | grep "Electron" | grep -v grep | awk '{print $2}')
    if [ -n "$ELECTRON_PIDS" ]; then
        echo "$ELECTRON_PIDS" | xargs kill -9
        log_success "Electron 进程已停止"
    fi
}

# 停止数据库
stop_database() {
    log_info "停止数据库..."

    cd "$PROJECT_ROOT"

    if [ -f "docker-compose.yml" ] && command -v docker &> /dev/null; then
        docker-compose down
        log_success "数据库服务已停止"
    else
        log_warning "Docker 或 docker-compose.yml 不存在"
    fi
}

# 清理日志文件
cleanup_logs() {
    log_info "清理日志文件..."

    cd "$PROJECT_ROOT"

    # 清理日志文件
    if [ -f "server.log" ]; then
        rm -f server.log
        log_info "已清理服务端日志"
    fi

    if [ -f "client.log" ]; then
        rm -f client.log
        log_info "已清理客户端日志"
    fi

    # 清理 PID 文件
    rm -f .server.pid .client.pid

    log_success "日志文件清理完成"
}

# 显示停止状态
show_status() {
    echo ""
    echo "===================================================================="
    echo "🛑 设备运维管理系统开发环境已停止"
    echo "===================================================================="
    echo ""
    echo "✅ 已停止所有服务"
    echo "🧹 已清理日志文件"
    echo "🔄 重新启动: $PROJECT_ROOT/scripts/dev-startup.sh"
    echo ""
    echo "===================================================================="
}

# 主函数
main() {
    echo ""
    echo "🛑 设备运维管理系统 - 开发环境停止"
    echo "===================================================================="

    # 执行停止步骤
    stop_client
    stop_server
    stop_database
    cleanup_logs

    # 显示停止状态
    show_status

    log_success "开发环境停止完成！"
}

# 脚本选项
case "${1:-}" in
    "server")
        log_info "仅停止服务端..."
        stop_server
        ;;
    "client")
        log_info "仅停止客户端..."
        stop_client
        ;;
    "db")
        log_info "仅停止数据库..."
        stop_database
        ;;
    "logs")
        log_info "仅清理日志..."
        cleanup_logs
        ;;
    "help"|"-h"|"--help")
        echo "用法: $0 [选项]"
        echo ""
        echo "选项:"
        echo "  server   - 仅停止服务端"
        echo "  client   - 仅停止客户端"
        echo "  db       - 仅停止数据库"
        echo "  logs     - 仅清理日志"
        echo "  help     - 显示帮助信息"
        echo ""
        echo "默认行为: 停止所有服务并清理"
        ;;
    *)
        main
        ;;
esac