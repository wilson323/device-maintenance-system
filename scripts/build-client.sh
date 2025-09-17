#!/bin/bash

# =============================================================================
# 设备运维管理系统 - 客户端打包脚本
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
CLIENT_DIR="$PROJECT_ROOT/main"
BUILD_DIR="$PROJECT_ROOT/build"
DIST_DIR="$PROJECT_ROOT/dist"

# 版本信息
VERSION=${VERSION:-"1.0.0"}
BUILD_NUMBER=${BUILD_NUMBER:-"1"}
BUILD_DATE=$(date +"%Y%m%d-%H%M%S")

# 构建配置
NODE_ENV=${NODE_ENV:-"production"}
PLATFORMS=${PLATFORMS:-"win32,darwin,linux"}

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

log_build() {
    echo -e "${PURPLE}[BUILD]${NC} $1"
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -v, --version VERSION    指定版本号 (默认: 1.0.0)"
    echo "  -b, --build-number NUM    指定构建号 (默认: 1)"
    echo "  -p, --platforms PLATFORMS 指定构建平台 (默认: win32,darwin,linux)"
    echo "  -e, --env ENV            指定构建环境 (默认: production)"
    echo "  --publish                发布到GitHub Releases"
    echo "  -c, --clean              清理构建缓存"
    echo "  -h, --help               显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 --version 1.0.1 --platforms win32,darwin"
    echo "  $0 --publish --version 1.0.1"
    echo "  $0 --clean --env development"
    echo ""
    echo "平台选项:"
    echo "  win32    - Windows x64"
    echo "  darwin   - macOS x64"
    echo "  linux    - Linux x64"
    echo "  all      - 所有平台"
    echo ""
    echo "GitHub发布:"
    echo "  需要设置 GITHUB_TOKEN 环境变量"
    echo "  发布到仓库: electron/electron-quick-start"
}

# 清理构建目录
clean_build() {
    log_info "清理构建目录..."

    cd "$PROJECT_ROOT"

    # 删除构建目录
    if [ -d "$BUILD_DIR" ]; then
        rm -rf "$BUILD_DIR"
        log_info "已清理构建目录: $BUILD_DIR"
    fi

    # 删除客户端构建缓存
    if [ -d "$CLIENT_DIR/dist" ]; then
        rm -rf "$CLIENT_DIR/dist"
        log_info "已清理客户端构建缓存"
    fi

    # 删除客户端 node_modules
    if [ -d "$CLIENT_DIR/node_modules" ]; then
        rm -rf "$CLIENT_DIR/node_modules"
        log_info "已清理客户端依赖"
    fi

    log_success "构建目录清理完成"
}

# 安装客户端依赖
install_deps() {
    log_info "安装客户端依赖..."

    cd "$CLIENT_DIR"

    # 安装依赖
    npm ci --only=production

    log_success "客户端依赖安装完成"
}

# 构建客户端React应用
build_react_app() {
    log_build "构建React应用..."

    cd "$CLIENT_DIR"

    # 设置环境变量
    export NODE_ENV=$NODE_ENV
    export REACT_APP_VERSION=$VERSION
    export REACT_APP_BUILD_NUMBER=$BUILD_NUMBER
    export REACT_APP_BUILD_DATE=$BUILD_DATE

    # 构建React应用
    npm run build

    if [ ! -d "dist" ]; then
        log_error "React应用构建失败"
        exit 1
    fi

    log_success "React应用构建完成"
}

# 更新package.json版本
update_package_version() {
    log_build "更新package.json版本..."

    cd "$CLIENT_DIR"

    # 更新版本号
    if command -v jq &> /dev/null; then
        jq ".version = \"$VERSION\"" package.json > package.json.tmp
        mv package.json.tmp package.json
    else
        log_warning "jq 未安装，跳过版本更新"
    fi

    log_success "package.json版本更新完成"
}

# 更新main.ts中的版本信息
update_main_version() {
    log_build "更新main.ts版本信息..."

    cd "$CLIENT_DIR/src"

    # 备份原文件
    cp main.ts main.ts.backup

    # 更新版本信息
    sed -i.tmp "s/currentVersion: '1.0.0'/currentVersion: '$VERSION'/g" main.ts
    rm -f main.ts.tmp

    log_success "main.ts版本信息更新完成"
}

# 创建图标和资源
create_resources() {
    log_build "创建应用资源..."

    cd "$CLIENT_DIR"

    # 创建资源目录
    mkdir -p build/resources

    # 创建图标（如果存在）
    if [ -f "public/icon.ico" ]; then
        cp public/icon.ico build/resources/
    fi

    if [ -f "public/icon.icns" ]; then
        cp public/icon.icns build/resources/
    fi

    if [ -f "public/icon.png" ]; then
        cp public/icon.png build/resources/
    fi

    log_success "应用资源创建完成"
}

# 构建Electron应用
build_electron_app() {
    log_build "构建Electron应用..."

    cd "$CLIENT_DIR"

    # 设置环境变量
    export VERSION=$VERSION
    export BUILD_NUMBER=$BUILD_NUMBER
    export BUILD_DATE=$BUILD_DATE

    # 构建Electron应用
    if [ "$PLATFORMS" = "all" ]; then
        npx electron-builder --publish never
    else
        npx electron-builder --publish never --$PLATFORMS
    fi

    log_success "Electron应用构建完成"
}

# 打包为不同平台
package_for_platforms() {
    log_build "打包应用..."

    cd "$CLIENT_DIR"

    # 创建输出目录
    mkdir -p "$DIST_DIR"

    # 移动构建文件
    if [ -d "dist_electron" ]; then
        # 创建版本目录
        VERSION_DIR="$DIST_DIR/v$VERSION"
        mkdir -p "$VERSION_DIR"

        # 复制构建文件
        cp -r dist_electron/* "$VERSION_DIR/"

        log_success "应用打包完成: $VERSION_DIR"
    else
        log_error "Electron构建文件不存在"
        exit 1
    fi
}

# 创建更新包
create_update_package() {
    log_build "创建更新包..."

    cd "$DIST_DIR"

    # 查找最新版本目录
    VERSION_DIR="v$VERSION"

    if [ -d "$VERSION_DIR" ]; then
        # 创建更新包目录
        UPDATE_DIR="$PROJECT_ROOT/releases"
        mkdir -p "$UPDATE_DIR"

        # 复制文件到更新包目录
        cd "$VERSION_DIR"

        # 根据平台创建更新包
        for platform in *; do
            if [ -d "$platform" ]; then
                platform_dir="$UPDATE_DIR/$platform"
                mkdir -p "$platform_dir"

                # 复制安装文件
                if [ "$platform" = "win32" ]; then
                    cp *.exe "$platform_dir/" 2>/dev/null || true
                elif [ "$platform" = "darwin" ]; then
                    cp -r *.app "$platform_dir/" 2>/dev/null || true
                elif [ "$platform" = "linux" ]; then
                    cp *.AppImage "$platform_dir/" 2>/dev/null || true
                fi

                log_success "更新包创建完成: $platform_dir"
            fi
        done
    fi
}

# 发布到GitHub
publish_to_github() {
    log_build "发布到GitHub..."

    cd "$CLIENT_DIR"

    # 检查是否配置了GitHub token
    if [ -z "$GITHUB_TOKEN" ]; then
        log_warning "未设置 GITHUB_TOKEN 环境变量，跳过GitHub发布"
        log_info "要启用GitHub发布，请设置: export GITHUB_TOKEN=your_token"
        return 0
    fi

    # 设置环境变量
    export GH_TOKEN="$GITHUB_TOKEN"

    # 创建GitHub release
    log_info "创建GitHub Release..."
    gh release create "v$VERSION" \
        --title "ZKOVPS Client v$VERSION" \
        --notes "自动构建版本 v$VERSION

**构建信息:**
- 构建号: $BUILD_NUMBER
- 构建日期: $BUILD_DATE
- 构建环境: $NODE_ENV
- 支持平台: $PLATFORMS

**发布文件:**
$(cd "$DIST_DIR/v$VERSION" && find . -name "*.exe" -o -name "*.app" -o -name "*.AppImage" | sed 's/^\.\//- /')" \
        --repo "electron/electron-quick-start"

    log_success "GitHub发布完成"
}

# 生成构建信息
generate_build_info() {
    log_build "生成构建信息..."

    cd "$DIST_DIR"

    # 创建构建信息文件
    cat > build-info.json << EOF
{
  "version": "$VERSION",
  "buildNumber": "$BUILD_NUMBER",
  "buildDate": "$BUILD_DATE",
  "nodeEnv": "$NODE_ENV",
  "platforms": "$PLATFORMS",
  "buildScript": "build-client.sh",
  "gitCommit": "$(git rev-parse HEAD 2>/dev/null || echo 'unknown')",
  "gitBranch": "$(git branch --show-current 2>/dev/null || echo 'unknown')",
  "githubRepo": "electron/electron-quick-start"
}
EOF

    log_success "构建信息生成完成"
}

# 显示构建结果
show_build_result() {
    echo ""
    echo "===================================================================="
    echo "📦 设备运维管理系统客户端构建完成！"
    echo "===================================================================="
    echo ""
    echo "📋 构建信息:"
    echo "   - 版本: $VERSION"
    echo "   - 构建号: $BUILD_NUMBER"
    echo "   - 构建日期: $BUILD_DATE"
    echo "   - 构建环境: $NODE_ENV"
    echo "   - 构建平台: $PLATFORMS"
    echo ""
    echo "📁 输出目录:"
    echo "   - 构建文件: $DIST_DIR/v$VERSION"
    echo "   - 更新包: $PROJECT_ROOT/releases"
    echo ""
    echo "📦 可分发文件:"

    # 列出构建文件
    if [ -d "$DIST_DIR/v$VERSION" ]; then
        cd "$DIST_DIR/v$VERSION"
        for platform in *; do
            if [ -d "$platform" ]; then
                echo "   - $platform:"
                find "$platform" -name "*.exe" -o -name "*.app" -o -name "*.AppImage" | head -5 | sed 's/^/     /'
            fi
        done
    fi

    echo ""
    echo "🚀 下一步:"
    echo "   - 测试应用: 运行构建文件"
    echo "   - 上传版本: 使用管理界面上传更新包"
    echo "   - 发布更新: 通过更新管理系统发布"
    echo ""
    echo "===================================================================="
}

# 主函数
main() {
    echo ""
    echo "📦 设备运维管理系统 - 客户端构建"
    echo "===================================================================="
    echo ""
    echo "📋 构建配置:"
    echo "   - 版本: $VERSION"
    echo "   - 构建号: $BUILD_NUMBER"
    echo "   - 构建日期: $BUILD_DATE"
    echo "   - 构建环境: $NODE_ENV"
    echo "   - 构建平台: $PLATFORMS"
    echo ""

    # 切换到项目根目录
    cd "$PROJECT_ROOT"

    # 执行构建步骤
    clean_build
    install_deps
    update_package_version
    update_main_version
    build_react_app
    create_resources
    build_electron_app
    package_for_platforms
    create_update_package
    generate_build_info

    # 发布到GitHub（可选）
    if [ "$PUBLISH_TO_GITHUB" = true ]; then
        publish_to_github
    fi

    # 显示构建结果
    show_build_result

    log_success "客户端构建完成！"
}

# 解析命令行参数
PUBLISH_TO_GITHUB=false
while [[ $# -gt 0 ]]; do
    case $1 in
        -v|--version)
            VERSION="$2"
            shift 2
            ;;
        -b|--build-number)
            BUILD_NUMBER="$2"
            shift 2
            ;;
        -p|--platforms)
            PLATFORMS="$2"
            shift 2
            ;;
        -e|--env)
            NODE_ENV="$2"
            shift 2
            ;;
        --publish)
            PUBLISH_TO_GITHUB=true
            shift 1
            ;;
        -c|--clean)
            clean_build
            exit 0
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            log_error "未知选项: $1"
            show_help
            exit 1
            ;;
    esac
done

# 执行主函数
main