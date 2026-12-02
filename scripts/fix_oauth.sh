#!/bin/bash

# GitHub OAuth 快速修复脚本

echo "🔧 GitHub OAuth 配置修复助手"
echo "================================"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# 读取当前配置
if [ -f "GoodNewsRingApiServer/.env" ]; then
    CLIENT_ID=$(grep GITHUB_CLIENT_ID GoodNewsRingApiServer/.env | cut -d '=' -f2)
    echo -e "${BLUE}📋 当前配置信息:${NC}"
    echo "   Client ID: ${CYAN}${CLIENT_ID}${NC}"
    echo ""
else
    echo -e "${RED}❌ 未找到 .env 文件${NC}"
    exit 1
fi

echo -e "${YELLOW}⚠️  检测到 redirect_uri 错误${NC}"
echo ""
echo -e "${BLUE}需要在 GitHub OAuth 应用中配置正确的回调地址:${NC}"
echo ""
echo -e "${GREEN}正确的 Authorization callback URL:${NC}"
echo -e "   ${CYAN}http://localhost:58306/api/auth/github/callback${NC}"
echo ""

echo "================================"
echo -e "${BLUE}📝 配置步骤:${NC}"
echo ""
echo "1. 打开 GitHub OAuth 应用设置页面"
echo "2. 找到 'Authorization callback URL' 字段"
echo "3. 填写或更新为: http://localhost:58306/api/auth/github/callback"
echo "4. 点击 'Update application' 保存"
echo "5. 返回终端，按回车继续"
echo ""
echo "================================"
echo ""

# 询问是否打开浏览器
read -p "是否自动打开 GitHub OAuth 设置页面？(y/n) " -n 1 -r
echo ""

if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${GREEN}🌐 正在打开浏览器...${NC}"
    open "https://github.com/settings/developers"
    echo ""
    echo -e "${YELLOW}💡 提示: 如果页面已打开，请找到你的应用并编辑${NC}"
fi

echo ""
echo "================================"
echo ""
read -p "配置完成后按回车继续..." 

echo ""
echo -e "${BLUE}🔄 重启后端服务...${NC}"

# 检查后端是否在运行
if [ -f "backend.pid" ]; then
    BACKEND_PID=$(cat backend.pid)
    if ps -p $BACKEND_PID > /dev/null 2>&1; then
        echo -e "${YELLOW}停止旧的后端进程 (PID: $BACKEND_PID)...${NC}"
        kill $BACKEND_PID
        sleep 2
    fi
fi

# 重启后端
cd GoodNewsRingApiServer
echo -e "${GREEN}启动后端服务...${NC}"
nohup go run cmd/server/main.go > ../backend.log 2>&1 &
BACKEND_PID=$!
echo $BACKEND_PID > ../backend.pid
cd ..

sleep 3

# 验证服务
echo -e "${BLUE}🔍 验证服务状态...${NC}"
if curl -s http://localhost:58306/health > /dev/null; then
    echo -e "${GREEN}✅ 后端服务运行正常${NC}"
else
    echo -e "${RED}❌ 后端服务启动失败，请查看日志: tail -f backend.log${NC}"
    exit 1
fi

echo ""
echo "================================"
echo -e "${GREEN}✅ 配置完成！${NC}"
echo ""
echo -e "${BLUE}📱 现在可以尝试登录:${NC}"
echo -e "   ${CYAN}http://localhost:58307${NC}"
echo ""
echo -e "${YELLOW}💡 如果还有问题，请查看详细教程:${NC}"
echo -e "   ${CYAN}cat GITHUB_OAUTH_SETUP.md${NC}"
echo ""
echo "================================"
