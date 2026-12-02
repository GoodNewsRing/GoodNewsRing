#!/bin/bash

echo "🔧 GitHub OAuth 多环境配置助手"
echo "================================"
echo ""
echo "✅ 你的本地配置已正确："
echo "   前端: http://localhost:58307"
echo "   后端: http://localhost:58306"
echo ""
echo "📝 现在需要在 GitHub OAuth 应用中添加本地回调URL"
echo ""
echo "================================"
echo "操作步骤："
echo ""
echo "1️⃣  打开GitHub OAuth设置（3秒后自动打开浏览器）"
echo ""
echo "2️⃣  找到你的应用并编辑"
echo ""
echo "3️⃣  在 'Authorization callback URL' 中添加（保留原有的）："
echo ""
echo "   现有的: https://api.goodnewsring.online/api/auth/github/callback"
echo "   新增的: http://localhost:58306/api/auth/github/callback"
echo ""
echo "   ⚠️  注意：每行一个URL，不要删除线上的！"
echo ""
echo "4️⃣  点击 'Update application' 保存"
echo ""
echo "================================"
echo ""

sleep 3
echo "🌐 正在打开浏览器..."
open "https://github.com/settings/developers"

echo ""
echo "⏳ 配置完成后按回车继续..."
read

echo ""
echo "🔄 重启前端服务以应用配置..."
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
PM2_HOME_DIR="$ROOT_DIR/.pm2"
FRONTEND_PM2_NAME="gnr-frontend"

if ! command -v pm2 >/dev/null 2>&1; then
    echo "❌ 未检测到pm2，请先安装：npm install -g pm2"
    exit 1
fi

echo "使用PM2重启前端..."
mkdir -p "$PM2_HOME_DIR"
PM2_HOME="$PM2_HOME_DIR" pm2 delete "$FRONTEND_PM2_NAME" >/dev/null 2>&1 || true
PM2_HOME="$PM2_HOME_DIR" pm2 start npm \
    --name "$FRONTEND_PM2_NAME" \
    --cwd "$ROOT_DIR/GoodNewsRingWebPage" \
    --output "$ROOT_DIR/logs/frontend.log" \
    --error "$ROOT_DIR/logs/frontend.log" \
    -- run dev -- --host 0.0.0.0 --port 58307

sleep 3

echo ""
echo "================================"
echo "✅ 配置完成！"
echo ""
echo "🧪 测试登录："
echo "   1. 访问: http://localhost:58307"
echo "   2. 点击 '使用 GitHub 登录'"
echo "   3. 应该能正常跳转到GitHub授权页面"
echo ""
echo "🌐 正在打开应用..."
sleep 1
open "http://localhost:58307"

echo ""
echo "📋 查看详细文档:"
echo "   cat OAUTH_MULTI_ENV.md"
echo ""
echo "================================"
