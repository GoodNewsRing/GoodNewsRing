#!/bin/bash

# 捷音坊停止脚本
# 停止前端和后端服务

set -e

echo "🛑 捷音坊停止脚本开始执行..."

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

# 函数：停止指定端口的进程
stop_process_on_port() {
    local port=$1
    local service_name=$2
    
    if check_port $port; then
        print_message $YELLOW "正在停止 $service_name 服务 (端口: $port)..."
        local pids=$(lsof -ti:$port)
        if [ ! -z "$pids" ]; then
            echo $pids | xargs kill -9
            sleep 2
            print_message $GREEN "✅ $service_name 服务已停止"
        fi
    else
        print_message $BLUE "ℹ️  $service_name 服务未运行 (端口: $port)"
    fi
}

# 函数：通过PID文件停止进程
stop_process_by_pid_file() {
    local pid_file=$1
    local service_name=$2
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat $pid_file)
        if ps -p $pid > /dev/null 2>&1; then
            print_message $YELLOW "正在停止 $service_name 服务 (PID: $pid)..."
            kill -9 $pid
            sleep 2
            print_message $GREEN "✅ $service_name 服务已停止"
        else
            print_message $BLUE "ℹ️  $service_name 进程不存在 (PID: $pid)"
        fi
        rm -f $pid_file
    else
        print_message $BLUE "ℹ️  $service_name PID文件不存在"
    fi
}

# 函数：停止PM2托管的前端进程
stop_frontend_pm2() {
    if command -v pm2 &> /dev/null; then
        if PM2_HOME="$PM2_HOME_DIR" pm2 describe "$FRONTEND_PM2_NAME" >/dev/null 2>&1; then
            print_message $YELLOW "正在停止 PM2 前端服务 ($FRONTEND_PM2_NAME)..."
            PM2_HOME="$PM2_HOME_DIR" pm2 delete "$FRONTEND_PM2_NAME" >/dev/null 2>&1 || true
            print_message $GREEN "✅ PM2 前端服务已停止"
        else
            print_message $BLUE "ℹ️  未发现 PM2 前端服务 ($FRONTEND_PM2_NAME)"
        fi
    fi
}

# 函数：停止PM2托管的后端进程
stop_backend_pm2() {
    if command -v pm2 &> /dev/null; then
        if PM2_HOME="$PM2_HOME_DIR" pm2 describe "$BACKEND_PM2_NAME" >/dev/null 2>&1; then
            print_message $YELLOW "正在停止 PM2 后端服务 ($BACKEND_PM2_NAME)..."
            PM2_HOME="$PM2_HOME_DIR" pm2 delete "$BACKEND_PM2_NAME" >/dev/null 2>&1 || true
            print_message $GREEN "✅ PM2 后端服务已停止"
        else
            print_message $BLUE "ℹ️  未发现 PM2 后端服务 ($BACKEND_PM2_NAME)"
        fi
    fi
}

# 主函数
main() {
    print_message $GREEN "🎵 捷音坊 - 停止脚本"
    print_message $BLUE "=================================="
    
    # 通过PID文件停止进程
    print_message $YELLOW "🛑 停止服务进程..."
    stop_process_by_pid_file "backend.pid" "后端"
    stop_process_by_pid_file "frontend.pid" "前端"

    # 停止PM2托管服务（如启用）
    stop_backend_pm2
    stop_frontend_pm2
    
    # 通过端口停止进程（备用方案）
    print_message $YELLOW "🛑 检查端口占用..."
    stop_process_on_port $BACKEND_PORT "后端"
    stop_process_on_port $FRONTEND_PORT "前端"
    
    # 清理日志文件
    print_message $BLUE "🧹 清理临时文件..."
    rm -f backend.pid frontend.pid
    
    print_message $GREEN "🎉 捷音坊服务已全部停止！"
    print_message $BLUE "=================================="
    print_message $YELLOW "💡 提示："
    print_message $YELLOW "   - 使用 ./start.sh 重新启动服务"
    print_message $YELLOW "   - 日志文件保留在 backend.log 和 frontend.log"
}

# 执行主函数
main "$@"
