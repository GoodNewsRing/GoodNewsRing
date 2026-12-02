#!/bin/bash

# 捷音坊一键启动脚本
# 自动杀死之前的进程，保证单实例启动

# 注意：不使用 set -e，避免后台进程启动时脚本意外退出

echo "🚀 捷音坊启动脚本开始执行..."

# 定义颜色
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 定义端口
FRONTEND_PORT=58307
BACKEND_PORT=58306
ROOT_DIR=$(pwd)
PM2_HOME_DIR="$ROOT_DIR/.pm2"
FRONTEND_PM2_NAME="gnr-frontend"
BACKEND_PM2_NAME="gnr-backend"

# 游客模式开关（默认启用，方便本地开发）
GUEST_MODE_ENABLED=true

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        --guest-mode|-g)
            GUEST_MODE_ENABLED=true
            shift
            ;;
        --no-guest-mode)
            GUEST_MODE_ENABLED=false
            shift
            ;;
        --help|-h)
            echo "用法: $0 [选项]"
            echo "选项:"
            echo "  --guest-mode, -g      启用游客模式（默认）"
            echo "  --no-guest-mode       禁用游客模式"
            echo "  --help, -h            显示帮助信息"
            exit 0
            ;;
        *)
            echo "未知选项: $1"
            echo "使用 --help 查看帮助信息"
            exit 1
            ;;
    esac
done

# 函数：打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 函数：检查端口是否被占用
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
        return 0  # 端口被占用
    else
        return 1  # 端口未被占用
    fi
}

# 函数：杀死指定端口的进程
kill_process_on_port() {
    local port=$1
    local service_name=$2
    
    if check_port $port; then
        print_message $YELLOW "发现 $service_name 进程占用端口 $port，正在停止..."
        local pids=$(lsof -ti:$port)
        if [ ! -z "$pids" ]; then
            echo $pids | xargs kill -9
            sleep 2
            print_message $GREEN "$service_name 进程已停止"
        fi
    else
        print_message $BLUE "$service_name 端口 $port 未被占用"
    fi
}

# 函数：启动后端服务
start_backend() {
    print_message $BLUE "🔧 启动后端服务..."
    
    if [ ! -d "GoodNewsRingApiServer" ]; then
        print_message $RED "错误：后端目录 GoodNewsRingApiServer 不存在"
        exit 1
    fi
    
    cd GoodNewsRingApiServer
    
    # 检查Go是否安装
    if ! command -v go &> /dev/null; then
        print_message $RED "错误：Go未安装，请先安装Go"
        exit 1
    fi
    
    # 设置Go代理（解决网络问题）
    print_message $BLUE "🔧 设置Go代理..."
    go env -w GOPROXY=https://goproxy.cn,direct
    
    # 下载依赖
    print_message $BLUE "📦 下载Go依赖..."
    go mod download
    go mod tidy
    
    # 设置游客模式环境变量
    export GUEST_MODE_ENABLED=$GUEST_MODE_ENABLED
    
    # 启动后端服务
    print_message $GREEN "🚀 启动后端服务 (端口: $BACKEND_PORT)..."
    if [ "$GUEST_MODE_ENABLED" = true ]; then
        print_message $GREEN "🎭 游客模式已启用"
    else
        print_message $YELLOW "🎭 游客模式已禁用"
    fi
    
    # 确保日志目录存在
    mkdir -p ../logs
    
    if command -v pm2 &> /dev/null; then
        print_message $BLUE "🧭 检测到PM2，使用PM2托管后端进程..."
        mkdir -p "$PM2_HOME_DIR"
        PM2_HOME="$PM2_HOME_DIR" pm2 delete "$BACKEND_PM2_NAME" >/dev/null 2>&1 || true
        GUEST_MODE_ENABLED=$GUEST_MODE_ENABLED PM2_HOME="$PM2_HOME_DIR" pm2 start go \
            --name "$BACKEND_PM2_NAME" \
            --cwd "$(pwd)" \
            --output "$ROOT_DIR/logs/backend.log" \
            --error "$ROOT_DIR/logs/backend.log" \
            -- run cmd/server/main.go
        BACKEND_PID=$(PM2_HOME="$PM2_HOME_DIR" pm2 pid "$BACKEND_PM2_NAME" | head -n 1)
        echo $BACKEND_PID > ../backend.pid
        print_message $GREEN "✅ 后端服务已由PM2托管 (PID: $BACKEND_PID)"
    else
        # 使用nohup避免会话结束后进程被挂断
        nohup env GUEST_MODE_ENABLED=$GUEST_MODE_ENABLED go run cmd/server/main.go >> ../logs/backend.log 2>&1 < /dev/null &
        BACKEND_PID=$!
        echo $BACKEND_PID > ../backend.pid
        print_message $GREEN "✅ 后端服务已在后台启动 (PID: $BACKEND_PID)"
    fi
    print_message $BLUE "   等待后端服务启动..."
    
    # 快速检查后端是否开始启动（最多等待5秒）
    local count=0
    while [ $count -lt 5 ]; do
        if check_port $BACKEND_PORT; then
            print_message $GREEN "   ✓ 后端服务已成功监听端口 $BACKEND_PORT"
            break
        fi
        sleep 1
        count=$((count + 1))
    done
    
    if [ $count -eq 5 ]; then
        print_message $YELLOW "   ⏳ 后端服务正在后台启动中，请稍后查看日志：tail -f logs/backend.log"
    fi

    cd ..
}

# 函数：启动前端服务
start_frontend() {
    print_message $BLUE "🎨 启动前端服务..."
    
    if [ ! -d "GoodNewsRingWebPage" ]; then
        print_message $RED "错误：前端目录 GoodNewsRingWebPage 不存在"
        exit 1
    fi
    
    cd GoodNewsRingWebPage
    
    # 检查Node.js是否安装
    if ! command -v node &> /dev/null; then
        print_message $RED "错误：Node.js未安装，请先安装Node.js"
        exit 1
    fi
    
    # 检查npm是否安装
    if ! command -v npm &> /dev/null; then
        print_message $RED "错误：npm未安装，请先安装npm"
        exit 1
    fi
    
    # 安装依赖
    print_message $BLUE "📦 安装前端依赖..."
    npm install
    
    # 启动前端服务
    print_message $GREEN "🚀 启动前端服务 (端口: $FRONTEND_PORT)..."
    
    # 确保日志目录存在
    mkdir -p ../logs
    
    # 前端统一使用PM2托管，避免会话退出导致服务中断
    if ! command -v pm2 &> /dev/null; then
        print_message $RED "错误：未检测到pm2，请先安装：npm install -g pm2"
        exit 1
    fi
    print_message $BLUE "🧭 使用PM2托管前端进程..."
    mkdir -p "$PM2_HOME_DIR"
    PM2_HOME="$PM2_HOME_DIR" pm2 delete "$FRONTEND_PM2_NAME" >/dev/null 2>&1 || true
    PM2_HOME="$PM2_HOME_DIR" pm2 start npm \
        --name "$FRONTEND_PM2_NAME" \
        --cwd "$(pwd)" \
        --output "$ROOT_DIR/logs/frontend.log" \
        --error "$ROOT_DIR/logs/frontend.log" \
        -- run dev -- --host 0.0.0.0 --port "$FRONTEND_PORT"
    FRONTEND_PID=$(PM2_HOME="$PM2_HOME_DIR" pm2 pid "$FRONTEND_PM2_NAME" | head -n 1)
    echo $FRONTEND_PID > ../frontend.pid
    print_message $GREEN "✅ 前端服务已由PM2托管 (PID: $FRONTEND_PID)"
    print_message $BLUE "   等待前端服务启动..."
    
    # 快速检查前端是否开始启动（最多等待5秒）
    local count=0
    while [ $count -lt 5 ]; do
        if check_port $FRONTEND_PORT; then
            print_message $GREEN "   ✓ 前端服务已成功监听端口 $FRONTEND_PORT"
            break
        fi
        sleep 1
        count=$((count + 1))
    done
    
    if [ $count -eq 5 ]; then
        print_message $YELLOW "   ⏳ 前端服务正在后台启动中，请稍后查看日志：tail -f logs/frontend.log"
    fi

    cd ..
}

# 主函数
main() {
    print_message $GREEN "🎵 捷音坊 - 一键启动脚本"
    print_message $BLUE "=================================="
    
    # 停止之前的进程
    print_message $YELLOW "🛑 停止之前的进程..."
    kill_process_on_port $BACKEND_PORT "后端"
    kill_process_on_port $FRONTEND_PORT "前端"
    
    # 清理旧的PID文件
    rm -f backend.pid frontend.pid
    
    # 启动后端
    start_backend
    
    # 启动前端
    start_frontend
    
    print_message $GREEN "🎉 捷音坊启动完成！"
    print_message $BLUE "=================================="
    print_message $GREEN "🌐 前端地址: http://localhost:$FRONTEND_PORT"
    print_message $GREEN "🔧 后端地址: http://localhost:$BACKEND_PORT"
    print_message $GREEN "📊 健康检查: http://localhost:$BACKEND_PORT/health"
    print_message $BLUE "=================================="
    if [ "$GUEST_MODE_ENABLED" = true ]; then
        print_message $GREEN "🎭 游客模式：已启用（可直接以游客身份登录）"
    else
        print_message $YELLOW "🎭 游客模式：已禁用（需要GitHub账号登录）"
    fi
    print_message $BLUE "=================================="
    print_message $YELLOW "💡 提示："
    print_message $YELLOW "   - 服务已在后台运行，可直接访问上述地址"
    print_message $YELLOW "   - 使用 ./stop.sh 停止所有服务"
    if command -v pm2 &> /dev/null; then
        print_message $YELLOW "   - PM2状态：PM2_HOME=$PM2_HOME_DIR pm2 ls"
    fi
    print_message $YELLOW "   - 查看日志："
    print_message $YELLOW "     后端: tail -f logs/backend.log"
    print_message $YELLOW "     前端: tail -f logs/frontend.log"
    print_message $YELLOW "   - 进程ID保存在 backend.pid 和 frontend.pid 文件中"
    print_message $YELLOW "   - 检查服务状态：lsof -i:$BACKEND_PORT 和 lsof -i:$FRONTEND_PORT"
    if [ "$GUEST_MODE_ENABLED" = true ]; then
        print_message $YELLOW "   - 游客模式：可使用'游客登录'按钮快速体验系统"
    fi
    print_message $BLUE "=================================="
}

# 执行主函数
main "$@"
