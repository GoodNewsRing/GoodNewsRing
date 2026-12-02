#!/bin/bash

# 手动同步GitHub数据脚本
# 用于修复虚假数据问题

echo "🔄 开始手动同步GitHub数据..."

# 获取有效的JWT Token
echo "📝 生成JWT Token..."
cd GoodNewsRingApiServer
TOKEN_OUTPUT=$(go run cmd/generate_test_token/main.go 2>&1)
TOKEN=$(echo "$TOKEN_OUTPUT" | grep -A1 "Generated JWT Token:" | tail -n1)
cd ..

if [ -z "$TOKEN" ]; then
    echo "❌ 无法生成JWT Token"
    echo "Token输出: $TOKEN_OUTPUT"
    exit 1
fi

echo "✅ JWT Token生成成功"

# 同步每个指标的GitHub数据
echo "🔄 开始同步指标数据..."

# 指标ID列表
METRIC_IDS=(1 2 3 4)
METRIC_NAMES=("GitHub Stars" "GitHub Forks" "GitHub Issues" "GitHub Pull Requests")

for i in "${!METRIC_IDS[@]}"; do
    METRIC_ID=${METRIC_IDS[$i]}
    METRIC_NAME=${METRIC_NAMES[$i]}
    
    echo "🔄 同步指标 $METRIC_ID: $METRIC_NAME"
    
    # 调用同步API
    RESPONSE=$(curl -s -X POST "http://localhost:58306/api/metrics/$METRIC_ID/sync-github" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN")
    
    # 检查响应
    if echo "$RESPONSE" | grep -q "error"; then
        echo "❌ 同步失败: $RESPONSE"
    else
        echo "✅ 同步成功: $METRIC_NAME"
    fi
    
    # 添加延迟避免API限制
    sleep 2
done

echo "🔄 检查同步结果..."

# 检查数据库中的指标报告
REPORT_COUNT=$(mysql -h localhost -u root -pREDACTED_DB_PASSWORD goodnewsring -e "SELECT COUNT(*) FROM metric_reports WHERE metric_id IN (1,2,3,4);" 2>/dev/null | tail -n 1)

echo "📊 指标报告数量: $REPORT_COUNT"

if [ "$REPORT_COUNT" -gt 0 ]; then
    echo "✅ GitHub数据同步成功！"
    
    # 显示最新的数据
    echo "📊 最新的指标数据:"
    mysql -h localhost -u root -pREDACTED_DB_PASSWORD goodnewsring -e "
        SELECT 
            m.name as metric_name,
            mr.value,
            mr.change,
            mr.created_at
        FROM metrics m 
        LEFT JOIN metric_reports mr ON m.id = mr.metric_id 
        WHERE m.product_id = 3 
        AND mr.id IN (
            SELECT MAX(id) FROM metric_reports 
            WHERE metric_id = m.id
        )
        ORDER BY m.id;
    " 2>/dev/null
else
    echo "❌ 同步后仍然没有数据，请检查错误信息"
fi

echo "🎉 GitHub数据同步脚本执行完成！"
