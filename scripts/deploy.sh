#!/bin/bash

# =============================================================================
# 设备运维管理系统 - 自动化部署脚本
# =============================================================================

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# 配置
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEPLOY_ENV=${DEPLOY_ENV:-"development"}
DEPLOY_USER=${DEPLOY_USER:-"deploy"}
DEPLOY_HOST=${DEPLOY_HOST:-"192.168.1.100"}  # 固定的部署服务器地址
DEPLOY_PATH=${DEPLOY_PATH:-"/opt/device-maintenance"}
BACKUP_PATH=${BACKUP_PATH:-"/opt/backups/device-maintenance"}
HEALTH_CHECK_URL=${HEALTH_CHECK_URL:-"http://localhost:8080/health"}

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

log_deploy() {
    echo -e "${PURPLE}[DEPLOY]${NC} $1"
}

log_remote() {
    echo -e "${CYAN}[REMOTE]${NC} $1"
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "环境变量:"
    echo "  DEPLOY_ENV         - 部署环境 (development/staging/production)"
    echo "  DEPLOY_USER         - 部署用户"
    echo "  DEPLOY_HOST         - 部署主机"
    echo "  DEPLOY_PATH        - 部署路径"
    echo "  BACKUP_PATH        - 备份路径"
    echo "  HEALTH_CHECK_URL   - 健康检查URL"
    echo ""
    echo "命令:"
    echo "  build              - 构建应用"
    echo "  deploy             - 部署应用"
    echo "  rollback VERSION   - 回滚到指定版本"
    echo "  status             - 查看部署状态"
    echo "  logs               - 查看应用日志"
    echo "  restart            - 重启应用"
    echo "  stop               - 停止应用"
    echo "  backup             - 备份数据"
    echo "  restore BACKUP     - 恢复备份"
    echo "  health             - 健康检查"
    echo "  cleanup            - 清理旧版本"
    echo "  help               - 显示帮助信息"
    echo ""
    echo "示例:"
    echo "  DEPLOY_ENV=production DEPLOY_HOST=prod.example.com $0 deploy"
    echo "  $0 rollback v1.0.0"
    echo "  $0 logs --tail=100"
    echo ""
}

# 检查依赖
check_dependencies() {
    log_info "检查部署依赖..."

    # 检查 SSH
    if ! command -v ssh &> /dev/null; then
        log_error "SSH 未安装"
        exit 1
    fi

    # 检查 SCP
    if ! command -v scp &> /dev/null; then
        log_error "SCP 未安装"
        exit 1
    fi

    # 检查 rsync
    if ! command -v rsync &> /dev/null; then
        log_warning "rsync 未安装，将使用 SCP"
    fi

    log_success "依赖检查完成"
}

# 构建应用
build_application() {
    log_deploy "构建应用..."

    cd "$PROJECT_ROOT"

    # 构建服务端
    log_info "构建服务端..."
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/device-maintenance-api cmd/api/main.go

    # 构建客户端
    log_info "构建客户端..."
    ./scripts/build-client.sh --version $VERSION --platforms all

    log_success "应用构建完成"
}

# 准备部署文件
prepare_deployment() {
    log_deploy "准备部署文件..."

    cd "$PROJECT_ROOT"

    # 创建部署目录
    mkdir -p deployment

    # 复制二进制文件
    cp bin/device-maintenance-api deployment/

    # 复制配置文件
    cp -r configs/ deployment/
    cp -r deployments/ deployment/

    # 复制构建的客户端
    if [ -d "dist" ]; then
        cp -r dist/ deployment/
    fi

    # 复制更新包
    if [ -d "releases" ]; then
        cp -r releases/ deployment/
    fi

    # 创建部署脚本
    cat > deployment/deploy.sh << 'EOF'
#!/bin/bash
set -e

APP_NAME="device-maintenance"
APP_USER="device-maintenance"
APP_DIR="/opt/device-maintenance"
SERVICE_FILE="/etc/systemd/system/device-maintenance.service"

# 创建用户
if ! id "$APP_USER" &>/dev/null; then
    useradd -r -s /bin/false -d "$APP_DIR" "$APP_USER"
fi

# 创建目录
mkdir -p "$APP_DIR"
mkdir -p "$APP_DIR/logs"
mkdir -p "$APP_DIR/config"
mkdir -p "$APP_DIR/releases"

# 设置权限
chown -R "$APP_USER:$APP_USER" "$APP_DIR"
chmod +x "$APP_DIR/device-maintenance-api"

# 复制服务文件
if [ -f "device-maintenance.service" ]; then
    cp device-maintenance.service "$SERVICE_FILE"
    systemctl daemon-reload
    systemctl enable device-maintenance
fi

echo "部署准备完成"
EOF

    chmod +x deployment/deploy.sh

    log_success "部署文件准备完成"
}

# 部署到远程服务器
deploy_to_remote() {
    log_deploy "部署到远程服务器..."

    # 检查远程连接
    log_info "检查远程连接..."
    if ! ssh -o ConnectTimeout=5 -o BatchMode=yes -o StrictHostKeyChecking=no $DEPLOY_USER@$DEPLOY_HOST echo "Connected"; then
        log_error "无法连接到远程服务器: $DEPLOY_HOST"
        exit 1
    fi

    # 创建远程目录
    log_info "创建远程目录..."
    ssh $DEPLOY_USER@$DEPLOY_HOST "mkdir -p $DEPLOY_PATH/releases"

    # 上传部署文件
    log_info "上传部署文件..."
    if command -v rsync &> /dev/null; then
        rsync -avz --progress deployment/ $DEPLOY_USER@$DEPLOY_HOST:$DEPLOY_PATH/releases/$(date +%Y%m%d-%H%M%S)/
    else
        scp -r deployment/* $DEPLOY_USER@$DEPLOY_HOST:$DEPLOY_PATH/releases/$(date +%Y%m%d-%H%M%S)/
    fi

    # 在远程服务器上执行部署
    log_info "执行远程部署..."
    ssh $DEPLOY_USER@$DEPLOY_HOST "cd $DEPLOY_PATH/releases/$(date +%Y%m%d-%H%M%S) && ./deploy.sh"

    log_success "远程部署完成"
}

# 更新符号链接
update_symlinks() {
    log_deploy "更新符号链接..."

    # 更新当前版本符号链接
    ssh $DEPLOY_USER@$DEPLOY_HOST "
        cd $DEPLOY_PATH
        ln -sfn releases/$(date +%Y%m%d-%H%M%S) current
        chown -h $DEPLOY_USER:$DEPLOY_USER current
    "

    log_success "符号链接更新完成"
}

# 重启应用
restart_application() {
    log_deploy "重启应用..."

    # 重启服务
    ssh $DEPLOY_USER@$DEPLOY_HOST "
        systemctl daemon-reload
        systemctl restart device-maintenance
        systemctl status device-maintenance
    "

    # 等待服务启动
    log_info "等待服务启动..."
    sleep 10

    log_success "应用重启完成"
}

# 健康检查
health_check() {
    log_deploy "执行健康检查..."

    # 检查服务状态
    if ! ssh $DEPLOY_USER@$DEPLOY_HOST "systemctl is-active --quiet device-maintenance"; then
        log_error "服务未正常运行"
        return 1
    fi

    # 检查健康检查端点
    if command -v curl &> /dev/null; then
        if ! curl -f -s "$HEALTH_CHECK_URL" > /dev/null; then
            log_error "健康检查失败"
            return 1
        fi
    fi

    log_success "健康检查通过"
}

# 查看部署状态
show_status() {
    log_info "查看部署状态..."

    ssh $DEPLOY_USER@$DEPLOY_HOST "
        echo '=== 服务状态 ==='
        systemctl status device-maintenance --no-pager -l

        echo ''
        echo '=== 应用版本 ==='
        if [ -L $DEPLOY_PATH/current ]; then
            readlink -f $DEPLOY_PATH/current
        fi

        echo ''
        echo '=== 磁盘使用 ==='
        df -h $DEPLOY_PATH

        echo ''
        echo '=== 内存使用 ==='
        free -h

        echo ''
        echo '=== 最近日志 ==='
        journalctl -u device-maintenance --no-pager -n 20
    "
}

# 查看应用日志
show_logs() {
    log_info "查看应用日志..."

    ssh $DEPLOY_USER@$DEPLOY_HOST "journalctl -u device-maintenance -f $*"
}

# 回滚到指定版本
rollback_version() {
    if [ -z "$1" ]; then
        log_error "请指定要回滚的版本"
        exit 1
    fi

    log_deploy "回滚到版本: $1"

    # 检查版本是否存在
    if ! ssh $DEPLOY_USER@$DEPLOY_HOST "test -d $DEPLOY_PATH/releases/$1"; then
        log_error "版本不存在: $1"
        exit 1
    fi

    # 更新符号链接
    ssh $DEPLOY_USER@$DEPLOY_HOST "
        cd $DEPLOY_PATH
        ln -sfn releases/$1 current
        chown -h $DEPLOY_USER:$DEPLOY_USER current
    "

    # 重启应用
    restart_application

    log_success "回滚完成"
}

# 备份数据
backup_data() {
    log_deploy "备份数据..."

    BACKUP_NAME="backup-$(date +%Y%m%d-%H%M%S)"

    ssh $DEPLOY_USER@$DEPLOY_HOST "
        # 创建备份目录
        mkdir -p $BACKUP_PATH/$BACKUP_NAME

        # 备份数据库
        docker exec device-maintenance-postgres pg_dump -U admin device_maintenance > $BACKUP_PATH/$BACKUP_NAME/postgres.sql

        # 备份Redis
        docker exec device-maintenance-redis redis-cli SAVE
        docker cp device-maintenance-redis:/data/dump.rdb $BACKUP_PATH/$BACKUP_NAME/redis.rdb

        # 备份应用配置
        cp -r $DEPLOY_PATH/current/config $BACKUP_PATH/$BACKUP_NAME/

        # 压缩备份
        cd $BACKUP_PATH
        tar -czf $BACKUP_NAME.tar.gz $BACKUP_NAME/
        rm -rf $BACKUP_NAME/

        echo '备份完成: $BACKUP_PATH/$BACKUP_NAME.tar.gz'
    "

    log_success "数据备份完成"
}

# 恢复数据
restore_data() {
    if [ -z "$1" ]; then
        log_error "请指定要恢复的备份文件"
        exit 1
    fi

    log_deploy "恢复数据: $1"

    # 上传备份文件
    scp $1 $DEPLOY_USER@$DEPLOY_HOST:/tmp/

    # 恢复数据
    ssh $DEPLOY_USER@$DEPLOY_HOST "
        # 解压备份
        cd /tmp
        tar -xzf $(basename $1)

        # 恢复数据库
        docker exec -i device-maintenance-postgres psql -U admin device_maintenance < $(basename $1 .tar.gz)/postgres.sql

        # 恢复Redis
        docker cp $(basename $1 .tar.gz)/redis.rdb device-maintenance-redis:/data/dump.rdb
        docker restart device-maintenance-redis

        # 恢复配置
        cp -r $(basename $1 .tar.gz)/config/* $DEPLOY_PATH/current/config/

        # 清理临时文件
        rm -rf $(basename $1) $(basename $1 .tar.gz)

        echo '恢复完成'
    "

    log_success "数据恢复完成"
}

# 清理旧版本
cleanup_old_versions() {
    log_deploy "清理旧版本..."

    # 保留最近5个版本
    ssh $DEPLOY_USER@$DEPLOY_HOST "
        cd $DEPLOY_PATH/releases
        ls -t | tail -n +6 | xargs rm -rf
        echo '清理完成，保留最近5个版本'
    "

    log_success "旧版本清理完成"
}

# 主部署函数
deploy_application() {
    log_deploy "开始部署..."

    check_dependencies
    build_application
    prepare_deployment
    deploy_to_remote
    update_symlinks
    restart_application
    health_check

    log_success "部署完成！"
}

# 解析命令行参数
case "${1:-help}" in
    "build")
        check_dependencies
        build_application
        ;;
    "deploy")
        deploy_application
        ;;
    "rollback")
        shift
        rollback_version "$@"
        ;;
    "status")
        show_status
        ;;
    "logs")
        shift
        show_logs "$@"
        ;;
    "restart")
        restart_application
        ;;
    "stop")
        ssh $DEPLOY_USER@$DEPLOY_HOST "systemctl stop device-maintenance"
        ;;
    "backup")
        backup_data
        ;;
    "restore")
        shift
        restore_data "$@"
        ;;
    "health")
        health_check
        ;;
    "cleanup")
        cleanup_old_versions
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