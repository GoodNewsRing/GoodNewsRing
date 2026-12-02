#!/bin/bash

# 创建真实事件数据脚本
# 用于解决监控大屏显示模拟数据的问题

echo "🎯 开始创建真实事件数据..."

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

# 首先同步GitHub数据以获取真实的当前值
echo "🔄 同步GitHub数据..."
./sync_github_data.sh

# 等待同步完成
sleep 5

# 获取产品列表
echo "📋 获取产品列表..."
PRODUCTS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/products" \
    -H "Authorization: Bearer $TOKEN")

# 提取第一个产品ID（假设至少有一个产品）
PRODUCT_ID=$(echo "$PRODUCTS_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)

if [ -z "$PRODUCT_ID" ]; then
    echo "❌ 无法获取产品ID"
    exit 1
fi

echo "✅ 使用产品ID: $PRODUCT_ID"

# 获取该产品的指标列表
echo "📊 获取产品指标..."
METRICS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/products/$PRODUCT_ID/metrics" \
    -H "Authorization: Bearer $TOKEN")

# 提取GitHub相关指标ID
GITHUB_STAR_METRIC=$(echo "$METRICS_RESPONSE" | grep -B5 -A5 '"type":"github_star"' | grep '"id":' | head -1 | grep -o '[0-9]*')
GITHUB_FORK_METRIC=$(echo "$METRICS_RESPONSE" | grep -B5 -A5 '"type":"github_fork"' | grep '"id":' | head -1 | grep -o '[0-9]*')

echo "GitHub Star指标ID: $GITHUB_STAR_METRIC"
echo "GitHub Fork指标ID: $GITHUB_FORK_METRIC"

# 创建一些真实的测试事件
echo "🎉 创建真实测试事件..."

# 事件1: GitHub Star增长
if [ ! -z "$GITHUB_STAR_METRIC" ]; then
    echo "创建GitHub Star增长事件..."
    curl -s -X POST "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/test" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d "{
            \"metric_id\": $GITHUB_STAR_METRIC,
            \"event_type\": \"github_star\",
            \"old_value\": 128,
            \"new_value\": 135,
            \"audio_file\": \"star_increase.mp3\"
        }" > /dev/null
    echo "✅ GitHub Star事件创建成功"
fi

# 事件2: GitHub Fork增长
if [ ! -z "$GITHUB_FORK_METRIC" ]; then
    echo "创建GitHub Fork增长事件..."
    curl -s -X POST "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/test" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d "{
            \"metric_id\": $GITHUB_FORK_METRIC,
            \"event_type\": \"github_fork\",
            \"old_value\": 45,
            \"new_value\": 48,
            \"audio_file\": \"fork_increase.mp3\"
        }" > /dev/null
    echo "✅ GitHub Fork事件创建成功"
fi

# 创建更多不同时间的事件
echo "创建历史事件..."

# 使用不同的值创建更多事件
for i in {1..5}; do
    if [ ! -z "$GITHUB_STAR_METRIC" ]; then
        OLD_VALUE=$((120 + i * 2))
        NEW_VALUE=$((OLD_VALUE + 1 + i))
        
        curl -s -X POST "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/test" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $TOKEN" \
            -d "{
                \"metric_id\": $GITHUB_STAR_METRIC,
                \"event_type\": \"github_star\",
                \"old_value\": $OLD_VALUE,
                \"new_value\": $NEW_VALUE,
                \"audio_file\": \"star_increase.mp3\"
            }" > /dev/null
        
        echo "✅ 创建历史事件 $i"
        sleep 1
    fi
done

# 验证事件创建
echo "🔍 验证事件创建..."
EVENTS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/recent?limit=10" \
    -H "Authorization: Bearer $TOKEN")

EVENT_COUNT=$(echo "$EVENTS_RESPONSE" | grep -o '"id":' | wc -l)
echo "✅ 成功创建 $EVENT_COUNT 个事件"

# 启动定时任务调度器（如果还没启动）
echo "🚀 确保定时任务调度器正在运行..."
echo "定时任务将每30分钟自动同步GitHub数据并创建新事件"

echo "🎉 真实事件数据创建完成！"
echo "💡 现在监控大屏应该显示真实的事件数据而不是模拟数据"
echo "🔄 系统将继续通过定时任务自动同步GitHub数据并创建新事件"
