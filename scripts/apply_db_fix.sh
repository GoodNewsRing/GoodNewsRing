#!/bin/bash

# 简单的数据库修复脚本

# 目标主机与口令从环境变量读取，不在仓库里写死真实服务器地址与凭据。
: "${GNR_SSH_SERVER:?请设置 GNR_SSH_SERVER}"
: "${GNR_SCP_SERVER:?请设置 GNR_SCP_SERVER}"
: "${GNR_DB_PASSWORD:?请设置 GNR_DB_PASSWORD}"
: "${GNR_API_TOKEN:?请设置 GNR_API_TOKEN}"
SCP_OPTIONS="${GNR_SCP_OPTIONS:-}"

echo "🔧 开始修复数据库结构..."

# 上传SQL文件到服务器并执行
scp ${SCP_OPTIONS} fix_database_structure.sql "${GNR_SCP_SERVER}:/tmp/"

echo "📤 SQL文件已上传到服务器"

# 在服务器上执行SQL文件
${GNR_SSH_SERVER} "
    echo '🗄️ 执行数据库修复...'
    mysql -h 127.0.0.1 -u root -p${GNR_DB_PASSWORD} < /tmp/fix_database_structure.sql
    
    echo '🔄 重启后端容器...'
    docker restart goodnewsring-backend
    
    echo '⏳ 等待容器启动...'
    sleep 10
    
    echo '📋 检查容器状态...'
    docker ps | grep goodnewsring-backend
    
    echo '📝 查看最新日志...'
    docker logs --tail 5 goodnewsring-backend
    
    echo '🧹 清理临时文件...'
    rm -f /tmp/fix_database_structure.sql
"

echo "✅ 数据库结构修复完成！"

echo "🧪 测试API..."

# 测试 messages API
echo "测试 messages API:"
curl -s -H "Authorization: Bearer ${GNR_API_TOKEN}" \
    https://api.goodnewsring.online/api/messages/unread-count

echo ""

# 测试 dashboard API
echo "测试 dashboard API:"
curl -s -H "Authorization: Bearer ${GNR_API_TOKEN}" \
    https://api.goodnewsring.online/api/dashboard/stats

echo ""
echo "🎉 所有操作完成！"
