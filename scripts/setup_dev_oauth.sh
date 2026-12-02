#!/bin/bash

# 开发环境 OAuth 配置助手

echo "🔧 开发环境 GitHub OAuth 配置助手"
echo "================================"
echo ""
echo "⚠️  重要说明："
echo "   GitHub OAuth Apps 不支持多个回调URL"
echo "   需要为开发环境创建单独的 OAuth 应用"
echo ""
echo "================================"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${BLUE}📋 当前生产环境配置:${NC}"
echo "   Client ID: Ov23liUcRVge2EzA50Je"
echo "   回调URL: https://api.goodnewsring.online/api/auth/github/callback"
echo ""

echo -e "${YELLOW}👉 你需要创建一个新的开发环境 OAuth 应用${NC}"
echo ""

echo "================================"
echo -e "${BLUE}🌐 步骤1: 创建新的 OAuth 应用${NC}"
echo "================================"
echo ""
echo "即将打开 GitHub OAuth Apps 创建页面..."
echo ""
echo "请按照以下信息填写："
echo ""
echo -e "${CYAN}Application name:${NC}"
echo "   捷音坊 - 开发环境"
echo ""
echo -e "${CYAN}Homepage URL:${NC}"
echo "   http://localhost:58307"
echo ""
echo -e "${CYAN}Authorization callback URL:${NC}"
echo "   http://localhost:58306/api/auth/github/callback"
echo ""
echo -e "${CYAN}Application description (可选):${NC}"
echo "   本地开发环境"
echo ""

read -p "准备好后按回车打开浏览器..." 

echo "🌐 正在打开浏览器..."
open "https://github.com/settings/applications/new"

echo ""
echo "================================"
echo -e "${BLUE}⏳ 等待你创建 OAuth 应用...${NC}"
echo "================================"
echo ""
echo "创建完成后，你会看到："
echo "  - Client ID"
echo "  - 一个生成 Client Secret 的按钮"
echo ""
echo "请点击 'Generate a new client secret' 生成密钥"
echo ""

read -p "创建完成后按回车继续..." 

echo ""
echo "================================"
echo -e "${BLUE}🔑 步骤2: 配置 Client ID 和 Secret${NC}"
echo "================================"
echo ""

read -p "请输入新创建的 Client ID: " DEV_CLIENT_ID
echo ""
read -p "请输入 Client Secret: " DEV_CLIENT_SECRET

if [ -z "$DEV_CLIENT_ID" ] || [ -z "$DEV_CLIENT_SECRET" ]; then
    echo -e "${RED}❌ Client ID 和 Secret 不能为空${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}✅ 收到配置信息${NC}"
echo ""

# 更新后端配置
echo "📝 更新后端配置..."
if [ -f "GoodNewsRingApiServer/.env" ]; then
    # 备份原文件
    cp GoodNewsRingApiServer/.env GoodNewsRingApiServer/.env.backup
    
    # 更新配置
    sed -i '' "s/^GITHUB_CLIENT_ID=.*/GITHUB_CLIENT_ID=$DEV_CLIENT_ID/" GoodNewsRingApiServer/.env
    sed -i '' "s/^GITHUB_CLIENT_SECRET=.*/GITHUB_CLIENT_SECRET=$DEV_CLIENT_SECRET/" GoodNewsRingApiServer/.env
    
    echo -e "${GREEN}✅ 后端配置已更新${NC}"
else
    echo -e "${RED}❌ 未找到 GoodNewsRingApiServer/.env${NC}"
    exit 1
fi

# 更新前端配置
echo "📝 更新前端配置..."
if [ -f "GoodNewsRingWebPage/.env" ]; then
    # 备份原文件
    cp GoodNewsRingWebPage/.env GoodNewsRingWebPage/.env.backup
    
    # 更新配置
    sed -i '' "s/^VITE_GITHUB_CLIENT_ID=.*/VITE_GITHUB_CLIENT_ID=$DEV_CLIENT_ID/" GoodNewsRingWebPage/.env
    
    echo -e "${GREEN}✅ 前端配置已更新${NC}"
else
    echo -e "${RED}❌ 未找到 GoodNewsRingWebPage/.env${NC}"
    exit 1
fi

echo ""
echo "📋 配置文件已备份："
echo "   GoodNewsRingApiServer/.env.backup"
echo "   GoodNewsRingWebPage/.env.backup"
echo ""

echo "================================"
echo -e "${BLUE}🔄 步骤3: 重启服务${NC}"
echo "================================"
echo ""

echo "正在重启服务..."
./stop.sh
sleep 2
./start.sh

echo ""
echo "================================"
echo -e "${GREEN}✅ 配置完成！${NC}"
echo "================================"
echo ""
echo -e "${BLUE}📋 新的配置信息:${NC}"
echo "   开发 Client ID: ${CYAN}$DEV_CLIENT_ID${NC}"
echo ""
echo -e "${BLUE}🧪 测试登录:${NC}"
echo "   1. 访问: ${CYAN}http://localhost:58307${NC}"
echo "   2. 点击 '使用 GitHub 登录'"
echo "   3. 授权后应该能成功登录"
echo ""

read -p "按回车打开应用测试..." 
open "http://localhost:58307"

echo ""
echo "================================"
echo -e "${YELLOW}💡 提示:${NC}"
echo "   - 开发环境现在使用独立的 OAuth 应用"
echo "   - 生产环境不受影响，继续使用原有配置"
echo "   - 配置文件已备份，如需恢复可以查看 .backup 文件"
echo ""
echo "📚 查看详细文档:"
echo "   cat OAUTH_CORRECT_SETUP.md"
echo ""
echo "================================"
