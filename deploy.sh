#!/bin/bash

# GoodNewsRing 部署脚本
# 功能：从 GHCR 拉取镜像、远程部署、清理旧版本

set -e  # 遇到错误立即退出

# 配置变量
#
# 镜像仓库已从下线的私有 Harbor（443 端口不可达）
# 迁到 GHCR。镜像由各子仓库的 .github/workflows/ghcr.yml 构建推送；
# 本脚本不再本地构建、不再向仓库推送，只负责让服务器拉取并滚动重启。
#
# 发布流程：
#   1. 在要发布的子仓库打 tag 并推送：git tag v202612031200 && git push origin v202612031200
#      Actions 构建并推送 ghcr.io/goodnewsring/<包名>:<tag> 与 :latest
#   2. 在本仓库执行 ./deploy.sh，服务器从 GHCR 拉取 :latest 并重启容器
#
# 注意不能直接 ${REGISTRY}/${PROJECT}/${IMAGE_NAME} 拼：
# 各子仓库 workflow 里调的 metadata-action 已经拼好了完整的 ghcr.io/goodnewsring/<包名>，
# 本脚本照抄同一套名字即可。
REGISTRY="ghcr.io"
PROJECT="goodnewsring"
# 服务器上的 GHCR 凭据脚本（可选）。包公开后可匿名拉取，不再需要；
# 保留这个钩子是为了将来改回 private 时能继续用。
GHCR_LOGIN_SCRIPT="${GNR_GHCR_LOGIN_SCRIPT:-/root/ghcr-login.sh}"

# 运行时凭据一律从环境变量读取（仓库里不写死任何口令）。
: "${GNR_DB_PASSWORD:?请设置 GNR_DB_PASSWORD}"
: "${GNR_JWT_SECRET:?请设置 GNR_JWT_SECRET}"
GNR_DB_USER="${GNR_DB_USER:-root}"
GNR_DB_NAME="${GNR_DB_NAME:-goodnewsring}"
GNR_GITHUB_CLIENT_ID="${GNR_GITHUB_CLIENT_ID:-Ov23liUcRVge2EzA50Je}"
: "${GNR_GITHUB_CLIENT_SECRET:?请设置 GNR_GITHUB_CLIENT_SECRET}"
GNR_GITHUB_API_TOKEN="${GNR_GITHUB_API_TOKEN:-}"
GNR_CORS_ORIGIN="${GNR_CORS_ORIGIN:-https://www.goodnewsring.online}"
GNR_FRONTEND_URL="${GNR_FRONTEND_URL:-https://www.goodnewsring.online}"

# 前端镜像配置
FRONTEND_IMAGE_NAME="goodnewsring-frontend"
FRONTEND_FULL_IMAGE_NAME="${REGISTRY}/${PROJECT}/${FRONTEND_IMAGE_NAME}"
FRONTEND_CONTAINER_NAME="goodnewsring-frontend"
FRONTEND_CONTAINER_PORT="58307"

# 后端镜像配置
BACKEND_IMAGE_NAME="goodnewsring-backend"
BACKEND_FULL_IMAGE_NAME="${REGISTRY}/${PROJECT}/${BACKEND_IMAGE_NAME}"
BACKEND_CONTAINER_NAME="goodnewsring-backend"
BACKEND_CONTAINER_PORT="58306"

# PullGoat镜像配置
PULLGOAT_IMAGE_NAME="goodnewsring-pullgoat"
PULLGOAT_FULL_IMAGE_NAME="${REGISTRY}/${PROJECT}/${PULLGOAT_IMAGE_NAME}"
PULLGOAT_CONTAINER_NAME="goodnewsring-pullgoat"
PULLGOAT_CONTAINER_PORT="58308"

# PushGoat镜像配置
PUSHGOAT_IMAGE_NAME="goodnewsring-pushgoat"
PUSHGOAT_FULL_IMAGE_NAME="${REGISTRY}/${PROJECT}/${PUSHGOAT_IMAGE_NAME}"
PUSHGOAT_CONTAINER_NAME="goodnewsring-pushgoat"
PUSHGOAT_CONTAINER_PORT="58309"

# 部署目标主机从环境变量读取，不在仓库里写死真实服务器地址与跳板机。
# 例如：export GNR_SSH_SERVER='ssh -J root@jump-host root@app-host'
#       export GNR_SCP_SERVER='root@app-host'
#       export GNR_SCP_OPTIONS='-o ProxyJump=root@jump-host'
SSH_SERVER="${GNR_SSH_SERVER:?请设置 GNR_SSH_SERVER}"
SCP_SERVER="${GNR_SCP_SERVER:?请设置 GNR_SCP_SERVER}"
SCP_OPTIONS="${GNR_SCP_OPTIONS:-}"
# GHCR 上每个包保留的版本数由各子仓库 workflow 的 retain job 负责（当前 3）；
# 这里控制的是部署机上保留多少个本地版本。
KEEP_VERSIONS=3

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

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

# 检查Docker daemon状态
check_docker_daemon() {
    log_info "检查Docker daemon状态..."

    if ! docker info &> /dev/null; then
        log_warning "Docker daemon未运行，尝试启动..."

        # Linux系统启动Docker
        sudo systemctl start docker || {
            log_error "无法启动Docker daemon，请确保Docker已安装并检查权限"
            exit 1
        }

        # 等待Docker启动
        for i in {1..6}; do
            if docker info &> /dev/null; then
                log_success "Docker daemon已启动"
                return 0
            fi
            sleep 2
            echo -n "."
        done
        echo
        log_error "Docker daemon启动失败"
        exit 1
    else
        log_success "Docker daemon运行正常"
    fi
}

# 检查网络连接
check_network() {
    log_info "检查网络连接..."

    # GHCR 的 /v2/ 未认证时返回 401，能连上就算通；DNS/连接失败才是问题。
    if ! curl -s -o /dev/null --connect-timeout 10 "${REGISTRY}/v2/" &> /dev/null; then
        log_warning "无法连接 ${REGISTRY}，拉取镜像将使用重试机制"
        export NETWORK_UNSTABLE=true
    else
        log_success "镜像仓库 ${REGISTRY} 连接正常"
        export NETWORK_UNSTABLE=false
    fi
}

# 重试执行命令
retry_command() {
    local max_attempts=3
    local delay=5
    local command="$1"
    local attempt=1

    while [ $attempt -le $max_attempts ]; do
        log_info "执行命令 (尝试 $attempt/$max_attempts): $command"

        if eval "$command"; then
            return 0
        else
            if [ $attempt -eq $max_attempts ]; then
                log_error "命令执行失败，已达到最大重试次数"
                return 1
            fi

            log_warning "命令执行失败，${delay}秒后重试..."
            sleep $delay
            ((attempt++))
        fi
    done
}

# 检查必要的工具
check_requirements() {
    log_info "检查必要工具..."

    if ! command -v docker &> /dev/null; then
        log_error "Docker 未安装或不在 PATH 中"
        exit 1
    fi

    if ! command -v ssh &> /dev/null; then
        log_error "SSH 未安装或不在 PATH 中"
        exit 1
    fi

    if ! command -v jq &> /dev/null; then
        log_error "jq 未安装或不在 PATH 中，请安装 jq 用于处理 JSON 数据"
        log_info "安装方法："
        log_info "  Ubuntu/Debian: apt-get install jq"
        log_info "  CentOS/RHEL: yum install jq"
        exit 1
    fi

    if ! command -v curl &> /dev/null; then
        log_error "curl 未安装或不在 PATH 中"
        exit 1
    fi

    # 检查Docker daemon
    check_docker_daemon

    # 检查网络连接
    check_network

    log_success "必要工具检查完成"
}

# 拉取镜像
#
# 镜像由各子仓库的 GitHub Actions 在打 tag 时构建推送到 GHCR，本机不再构建。
# 包若为 private，服务器侧可用 GNR_GHCR_LOGIN_SCRIPT 指定的脚本登入后拉取。
pull_image() {
    local full_name=$1
    local label=$2

    log_info "拉取${label}镜像 ${full_name}:latest..."

    # 包是公开的，匿名即可拉取。只有把包改回 private 时才需要登入。
    if ${SSH_SERVER} "test -x ${GHCR_LOGIN_SCRIPT}"; then
        ${SSH_SERVER} "${GHCR_LOGIN_SCRIPT} >/dev/null"
    fi

    if retry_command "${SSH_SERVER} \"docker pull '${full_name}:latest'\""; then
        log_success "${label}镜像拉取完成"
    else
        log_error "${label}镜像拉取失败"
        exit 1
    fi
}

# 清理部署机上的旧镜像
#
# GHCR 包保留几个版本由各子仓库 workflow 的 retain job 负责（当前 3）。
# 这里只清理部署机上除 latest 之外的旧 tag，避免磁盘被历史版本占满。
cleanup_server_images() {
    log_info "清理部署机上的旧镜像（保留最近 ${KEEP_VERSIONS} 个版本）..."

    for entry in "前端:${FRONTEND_FULL_IMAGE_NAME}" \
                 "后端:${BACKEND_FULL_IMAGE_NAME}" \
                 "PullGoat:${PULLGOAT_FULL_IMAGE_NAME}" \
                 "PushGoat:${PUSHGOAT_FULL_IMAGE_NAME}"; do
        local label=${entry%%:*}
        local image=${entry#*:}

        # 只认语义化版本号形式的 tag（1.2.3 / 1.2 之类），latest 永不清理。
        ${SSH_SERVER} "
            tags=\$(docker images '${image}' --format '{{.Tag}}' | grep -v 'latest' | grep -E '^[0-9]+\\.[0-9]+' | sort -rV)
            count=0
            for tag in \$tags; do
                count=\$((count + 1))
                if [ \$count -gt ${KEEP_VERSIONS} ]; then
                    echo '删除部署机${label}旧镜像: ${image}:'\$tag
                    docker rmi '${image}:'\$tag || true
                else
                    echo '保留部署机${label}镜像: ${image}:'\$tag
                fi
            done
        "
    done
}

# 部署SSL证书
deploy_ssl_certificates() {
    log_info "部署SSL证书..."

    # 检查本地SSL证书文件是否存在
    if [ ! -f "ssl/cloudflare.pem" ] || [ ! -f "ssl/cloudflare.key" ]; then
        log_warning "SSL证书文件不存在，跳过SSL证书部署"
        return 0
    fi

    # 在远程服务器创建SSL目录
    ${SSH_SERVER} "mkdir -p /etc/nginx/ssl"

    # 上传SSL证书文件
    scp ${SCP_OPTIONS} ssl/cloudflare.pem ${SCP_SERVER}:/tmp/
    scp ${SCP_OPTIONS} ssl/cloudflare.key ${SCP_SERVER}:/tmp/
    ${SSH_SERVER} "sudo mv /tmp/cloudflare.pem /etc/nginx/ssl/"
    ${SSH_SERVER} "sudo mv /tmp/cloudflare.key /etc/nginx/ssl/"

    # 设置正确的文件权限
    ${SSH_SERVER} "chmod 644 /etc/nginx/ssl/cloudflare.pem"
    ${SSH_SERVER} "chmod 600 /etc/nginx/ssl/cloudflare.key"
    ${SSH_SERVER} "chown root:root /etc/nginx/ssl/cloudflare.*"

    log_success "SSL证书部署完成"
}

# 部署Nginx配置
deploy_nginx_config() {
    log_info "部署Nginx配置..."

    # 配置文件在 config/ 下（早先版本放在仓库根目录，已迁走）。
    local nginx_conf="config/nginx-goodnewsring.conf"
    if [ ! -f "${nginx_conf}" ]; then
        log_error "Nginx配置文件 ${nginx_conf} 不存在"
        exit 1
    fi

    # 确保Nginx已安装并启动
    ${SSH_SERVER} "
        # 检查nginx是否已安装
        if ! command -v nginx &> /dev/null; then
            echo '安装Nginx...'
            sudo apt-get update
            sudo apt-get install -y nginx
        fi

        # 确保nginx服务启动
        sudo systemctl enable nginx
        sudo systemctl start nginx

        # 创建必要的目录
        sudo mkdir -p /etc/nginx/sites-available
        sudo mkdir -p /etc/nginx/sites-enabled
    "

    # 上传nginx配置文件到临时位置，然后移动到目标位置
    scp ${SCP_OPTIONS} "${nginx_conf}" ${SCP_SERVER}:/tmp/goodnewsring.conf
    ${SSH_SERVER} "sudo rm -rf /etc/nginx/sites-available/goodnewsring.conf && sudo mv /tmp/goodnewsring.conf /etc/nginx/sites-available/goodnewsring.conf"

    # 删除默认站点配置（如果存在）
    ${SSH_SERVER} "sudo rm -f /etc/nginx/sites-enabled/default"

    # 创建软链接启用站点
    ${SSH_SERVER} "sudo ln -sf /etc/nginx/sites-available/goodnewsring.conf /etc/nginx/sites-enabled/"

    # 同时复制到conf.d目录（因为nginx主配置只包含conf.d）
    ${SSH_SERVER} "sudo cp /etc/nginx/sites-available/goodnewsring.conf /etc/nginx/conf.d/"

    # 测试nginx配置
    if ${SSH_SERVER} "sudo nginx -t"; then
        log_success "Nginx配置测试通过"
        # 重新加载nginx配置
        ${SSH_SERVER} "sudo systemctl reload nginx"
        log_success "Nginx配置重新加载完成"
    else
        log_error "Nginx配置测试失败"
        ${SSH_SERVER} "sudo nginx -t"
        exit 1
    fi

    log_success "Nginx配置部署完成"
}

# 检查远程数据库连接
check_remote_database() {
    log_info "检查远程数据库连接..."

    ${SSH_SERVER} "
        # 检查MySQL服务状态 (尝试不同的服务名)
        if systemctl is-active --quiet mysql; then
            echo 'MySQL服务已运行'
        elif systemctl is-active --quiet mysqld; then
            echo 'MySQL服务已运行 (mysqld)'
        else
            echo '启动MySQL服务...'
            if systemctl list-unit-files | grep -q mysql.service; then
                sudo systemctl start mysql
                sudo systemctl enable mysql
            elif systemctl list-unit-files | grep -q mysqld.service; then
                sudo systemctl start mysqld
                sudo systemctl enable mysqld
            else
                echo 'MySQL服务未找到，假设已通过其他方式运行'
            fi
        fi

        # 测试数据库连接
        mysql -h 127.0.0.1 -P 3306 -u '${GNR_DB_USER}' -p'${GNR_DB_PASSWORD}' -e 'SELECT 1;' &> /dev/null
    "

    if [ $? -eq 0 ]; then
        log_success "数据库连接正常"
    else
        log_error "数据库连接失败，请检查MySQL服务和密码配置"
        exit 1
    fi
}

# 远程部署
deploy_remote() {
    log_info "开始远程部署..."

    # 直接在远程执行部署命令，避免传输大文件
    ${SSH_SERVER} "
        set -e

        # 包是公开的，匿名拉取即可；仅在存在凭据脚本时才登入（为将来改回 private 保留）。
        if [ -x "${GHCR_LOGIN_SCRIPT}" ]; then ${GHCR_LOGIN_SCRIPT} >/dev/null; fi

        # 镜像已在 main() 里拉过，这里只需确保 :latest 是最新的
        docker pull '${FRONTEND_FULL_IMAGE_NAME}:latest'
        docker pull '${BACKEND_FULL_IMAGE_NAME}:latest'
        docker pull '${PULLGOAT_FULL_IMAGE_NAME}:latest'
        docker pull '${PUSHGOAT_FULL_IMAGE_NAME}:latest'

        # 停止并删除旧容器
        if docker ps -a --format 'table {{.Names}}' | grep -q '^${FRONTEND_CONTAINER_NAME}$'; then
            echo '停止旧前端容器...'
            docker stop ${FRONTEND_CONTAINER_NAME} || true
            docker rm ${FRONTEND_CONTAINER_NAME} || true
        fi

        if docker ps -a --format 'table {{.Names}}' | grep -q '^${BACKEND_CONTAINER_NAME}$'; then
            echo '停止旧后端容器...'
            docker stop ${BACKEND_CONTAINER_NAME} || true
            docker rm ${BACKEND_CONTAINER_NAME} || true
        fi

        if docker ps -a --format 'table {{.Names}}' | grep -q '^${PULLGOAT_CONTAINER_NAME}$'; then
            echo '停止旧PullGoat容器...'
            docker stop ${PULLGOAT_CONTAINER_NAME} || true
            docker rm ${PULLGOAT_CONTAINER_NAME} || true
        fi

        if docker ps -a --format 'table {{.Names}}' | grep -q '^${PUSHGOAT_CONTAINER_NAME}$'; then
            echo '停止旧PushGoat容器...'
            docker stop ${PUSHGOAT_CONTAINER_NAME} || true
            docker rm ${PUSHGOAT_CONTAINER_NAME} || true
        fi

        # 使用host网络，无需创建自定义网络

        # 启动后端容器
        echo '启动后端容器...'
        docker run -d \
            --name ${BACKEND_CONTAINER_NAME} \
            --network host \
            -v /app/data:/app/data \
            -v /app/logs:/app/logs \
            -e TZ=Asia/Shanghai \
            -e DB_HOST=127.0.0.1 \
            -e DB_PORT=3306 \
            -e DB_USER=${GNR_DB_USER} \
            -e DB_PASSWORD='${GNR_DB_PASSWORD}' \
            -e DB_NAME=${GNR_DB_NAME} \
            -e JWT_SECRET='${GNR_JWT_SECRET}' \
            -e JWT_EXPIRE_HOURS=24 \
            -e GITHUB_CLIENT_ID=${GNR_GITHUB_CLIENT_ID} \
            -e GITHUB_CLIENT_SECRET='${GNR_GITHUB_CLIENT_SECRET}' \
            -e GITHUB_API_TOKEN='${GNR_GITHUB_API_TOKEN}' \
            -e SERVER_PORT=58306 \
            -e CORS_ORIGIN=${GNR_CORS_ORIGIN} \
            -e FRONTEND_URL=${GNR_FRONTEND_URL} \
            -e AUDIO_FILES_PATH=./audio \
            --restart unless-stopped \
            '${BACKEND_FULL_IMAGE_NAME}:latest'

        # 等待后端启动
        sleep 10

        # 启动前端容器
        echo '启动前端容器...'
        # 镜像内 nginx 监听 58307（GoodNewsRingWebPage/nginx.conf）。之前映射到 :80
        # 会指向没人监听的端口，宿主机上的请求全部失败。
        # VITE_* 是构建期变量，运行时 -e 不起作用，已移除以免误导。
        docker run -d \
            --name ${FRONTEND_CONTAINER_NAME} \
            -p ${FRONTEND_CONTAINER_PORT}:${FRONTEND_CONTAINER_PORT} \
            -e TZ=Asia/Shanghai \
            --restart unless-stopped \
            '${FRONTEND_FULL_IMAGE_NAME}:latest'

        # 启动PullGoat容器
        echo '启动PullGoat容器...'
        docker run -d \
            --name ${PULLGOAT_CONTAINER_NAME} \
            -p ${PULLGOAT_CONTAINER_PORT}:62571 \
            -e TZ=Asia/Shanghai \
            -e PORT=62571 \
            -e HOST=0.0.0.0 \
            --restart unless-stopped \
            '${PULLGOAT_FULL_IMAGE_NAME}:latest'

        # 启动PushGoat容器
        echo '启动PushGoat容器...'
        docker run -d \
            --name ${PUSHGOAT_CONTAINER_NAME} \
            -p ${PUSHGOAT_CONTAINER_PORT}:62570 \
            -e TZ=Asia/Shanghai \
            -e SERVER_PORT=62570 \
            --restart unless-stopped \
            '${PUSHGOAT_FULL_IMAGE_NAME}:latest'

        # 等待容器启动
        sleep 10

        # 检查容器状态
        if docker ps --format 'table {{.Names}}' | grep -q '^${BACKEND_CONTAINER_NAME}$'; then
            echo '后端容器启动成功'
            docker logs --tail 20 ${BACKEND_CONTAINER_NAME}

            # 运行数据库迁移
            echo '运行数据库迁移...'
            docker exec ${BACKEND_CONTAINER_NAME} ./migrate || echo '数据库迁移完成（可能有警告）'
        else
            echo '后端容器启动失败'
            docker logs ${BACKEND_CONTAINER_NAME}
            exit 1
        fi

        if docker ps --format 'table {{.Names}}' | grep -q '^${FRONTEND_CONTAINER_NAME}$'; then
            echo '前端容器启动成功'
            docker logs --tail 20 ${FRONTEND_CONTAINER_NAME}
        else
            echo '前端容器启动失败'
            docker logs ${FRONTEND_CONTAINER_NAME}
            exit 1
        fi

        # 检查PullGoat容器状态
        if docker ps --format 'table {{.Names}}' | grep -q '^${PULLGOAT_CONTAINER_NAME}$'; then
            echo 'PullGoat容器启动成功'
            docker logs --tail 20 ${PULLGOAT_CONTAINER_NAME}
        else
            echo 'PullGoat容器启动失败'
            docker logs ${PULLGOAT_CONTAINER_NAME}
            exit 1
        fi

        # 检查PushGoat容器状态
        if docker ps --format 'table {{.Names}}' | grep -q '^${PUSHGOAT_CONTAINER_NAME}$'; then
            echo 'PushGoat容器启动成功'
            docker logs --tail 20 ${PUSHGOAT_CONTAINER_NAME}
        else
            echo 'PushGoat容器启动失败'
            docker logs ${PUSHGOAT_CONTAINER_NAME}
            exit 1
        fi

        echo '部署完成'
    "

    log_success "远程部署完成"
}

# 健康检查
health_check() {
    log_info "执行健康检查..."

    # 等待服务启动
    sleep 15

    # 检查后端服务是否响应
    if ${SSH_SERVER} "curl -f http://localhost:${BACKEND_CONTAINER_PORT}/health" &> /dev/null; then
        log_success "后端健康检查通过"
    else
        log_warning "后端健康检查失败，请手动检查服务状态"
        ${SSH_SERVER} "docker logs --tail 50 ${BACKEND_CONTAINER_NAME}"
    fi

    # 检查前端服务是否响应
    if ${SSH_SERVER} "curl -f http://localhost:${FRONTEND_CONTAINER_PORT}/" &> /dev/null; then
        log_success "前端健康检查通过"
    else
        log_warning "前端健康检查失败，请手动检查服务状态"
        ${SSH_SERVER} "docker logs --tail 50 ${FRONTEND_CONTAINER_NAME}"
    fi

    # 检查PullGoat服务是否响应
    if ${SSH_SERVER} "curl -f http://localhost:${PULLGOAT_CONTAINER_PORT}/api/health" &> /dev/null; then
        log_success "PullGoat健康检查通过"
    else
        log_warning "PullGoat健康检查失败，请手动检查服务状态"
        ${SSH_SERVER} "docker logs --tail 50 ${PULLGOAT_CONTAINER_NAME}"
    fi

    # 检查PushGoat服务是否响应
    if ${SSH_SERVER} "curl -f http://localhost:${PUSHGOAT_CONTAINER_PORT}/api/health" &> /dev/null; then
        log_success "PushGoat健康检查通过"
    else
        log_warning "PushGoat健康检查失败，请手动检查服务状态"
        ${SSH_SERVER} "docker logs --tail 50 ${PUSHGOAT_CONTAINER_NAME}"
    fi
}

# 显示使用说明
show_usage() {
    echo "GoodNewsRing 部署脚本"
    echo ""
    echo "使用方法:"
    echo "  $0                    # 完整部署（构建+推送+部署）"
    echo ""
}

# 主函数
main() {
    log_info "开始部署 GoodNewsRing..."

    # 检查环境
    check_requirements

    log_info "部署时间: $(date +"%Y-%m-%d %H:%M:%S")"

    # 镜像不在本机构建，由各子仓库的 GitHub Actions 推送到 GHCR，这里只拉取。
    pull_image "${FRONTEND_FULL_IMAGE_NAME}" "前端"
    pull_image "${BACKEND_FULL_IMAGE_NAME}" "后端"
    pull_image "${PULLGOAT_FULL_IMAGE_NAME}" "PullGoat"
    pull_image "${PUSHGOAT_FULL_IMAGE_NAME}" "PushGoat"

    # 清理部署机上的旧版本
    cleanup_server_images

    # 部署SSL证书
    deploy_ssl_certificates

    # 部署Nginx配置
    deploy_nginx_config

    # 检查远程数据库
    check_remote_database

    # 远程部署
    deploy_remote

    # 健康检查
    health_check

    log_success "部署完成！"
    log_info "前端镜像: ${FRONTEND_FULL_IMAGE_NAME}:latest"
    log_info "后端镜像: ${BACKEND_FULL_IMAGE_NAME}:latest"
    log_info "PullGoat镜像: ${PULLGOAT_FULL_IMAGE_NAME}:latest"
    log_info "PushGoat镜像: ${PUSHGOAT_FULL_IMAGE_NAME}:latest"
    log_info "HTTP访问地址: http://goodnewsring.online (将自动重定向到HTTPS)"
    log_info "HTTPS访问地址: https://goodnewsring.online"
    log_info "前端直接访问地址: http://服务器IP:${FRONTEND_CONTAINER_PORT}"
    log_info "后端直接访问地址: http://服务器IP:${BACKEND_CONTAINER_PORT}"
    log_info "PullGoat直接访问地址: http://服务器IP:${PULLGOAT_CONTAINER_PORT}"
    log_info "PushGoat直接访问地址: http://服务器IP:${PUSHGOAT_CONTAINER_PORT}"
}

# 显示帮助信息
show_help() {
    echo "GoodNewsRing 部署脚本"
    echo ""
    echo "用法: $0"
    echo ""
    echo "功能:"
    echo "  - 从 GHCR 拉取四个镜像（前端/后端/PullGoat/PushGoat）"
    echo "  - 远程部署到服务器（--network host + nginx）"
    echo "  - 自动清理部署机上的旧版本镜像"
    echo ""
    echo "镜像由各子仓库的 GitHub Actions 在打 v* tag 时构建并推送，本机不构建。"
    echo ""
    echo "依赖工具:"
    echo "  - docker (容器管理)"
    echo "  - ssh (远程连接)"
    echo "  - curl (HTTP请求)"
}

# 处理命令行参数
case "${1:-}" in
    -h|--help)
        show_help
        exit 0
        ;;
    -v|--version)
        echo "GoodNewsRing Deploy Script v1.0.0"
        exit 0
        ;;
    "")
        main
        ;;
    *)
        log_error "未知参数: $1"
        show_help
        exit 1
        ;;
esac
