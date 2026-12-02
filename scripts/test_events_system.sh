#!/bin/bash

# 测试事件系统并创建真实数据
echo "🧪 测试事件系统..."

# 检查API服务器是否运行
echo "🔍 检查API服务器状态..."
if ! curl -s http://localhost:58306/health > /dev/null; then
    echo "❌ API服务器未运行，请先启动API服务器"
    echo "💡 运行命令: cd GoodNewsRingApiServer && go run cmd/server/main.go"
    exit 1
fi

echo "✅ API服务器正在运行"

# 生成JWT Token
echo "📝 生成JWT Token..."
cd GoodNewsRingApiServer
TOKEN_OUTPUT=$(go run cmd/generate_test_token/main.go 2>&1)
TOKEN=$(echo "$TOKEN_OUTPUT" | grep -A1 "Generated JWT Token:" | tail -n1)
cd ..

if [ -z "$TOKEN" ]; then
    echo "❌ 无法生成JWT Token"
    exit 1
fi

echo "✅ JWT Token生成成功"

# 获取产品列表
echo "📋 获取产品列表..."
PRODUCTS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/products" \
    -H "Authorization: Bearer $TOKEN")

echo "产品响应: $PRODUCTS_RESPONSE"

# 提取第一个产品ID
PRODUCT_ID=$(echo "$PRODUCTS_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)

if [ -z "$PRODUCT_ID" ]; then
    echo "❌ 无法获取产品ID，请确保数据库中有产品数据"
    exit 1
fi

echo "✅ 使用产品ID: $PRODUCT_ID"

# 获取该产品的指标列表
echo "📊 获取产品指标..."
METRICS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/products/$PRODUCT_ID/metrics" \
    -H "Authorization: Bearer $TOKEN")

echo "指标响应: $METRICS_RESPONSE"

# 提取第一个指标ID
METRIC_ID=$(echo "$METRICS_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)

if [ -z "$METRIC_ID" ]; then
    echo "❌ 无法获取指标ID，请确保产品中有指标数据"
    exit 1
fi

echo "✅ 使用指标ID: $METRIC_ID"

# 创建测试事件
echo "🎉 创建测试事件..."
EVENT_RESPONSE=$(curl -s -X POST "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/test" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $TOKEN" \
    -d "{
        \"metric_id\": $METRIC_ID,
        \"event_type\": \"github_star\",
        \"old_value\": 100,
        \"new_value\": 105,
        \"audio_file\": \"star_increase.mp3\"
    }")

echo "事件创建响应: $EVENT_RESPONSE"

if echo "$EVENT_RESPONSE" | grep -q "error"; then
    echo "❌ 创建事件失败: $EVENT_RESPONSE"
else
    echo "✅ 测试事件创建成功"
fi

# 创建更多测试事件
echo "📈 创建更多测试事件..."
for i in {1..5}; do
    OLD_VALUE=$((100 + i * 5))
    NEW_VALUE=$((OLD_VALUE + i + 2))
    
    curl -s -X POST "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/test" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $TOKEN" \
        -d "{
            \"metric_id\": $METRIC_ID,
            \"event_type\": \"github_star\",
            \"old_value\": $OLD_VALUE,
            \"new_value\": $NEW_VALUE,
            \"audio_file\": \"star_increase.mp3\"
        }" > /dev/null
    
    echo "✅ 创建事件 $i"
    sleep 1
done

# 验证事件创建
echo "🔍 验证事件创建..."
EVENTS_RESPONSE=$(curl -s -X GET "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/recent?limit=10" \
    -H "Authorization: Bearer $TOKEN")

echo "最近事件响应: $EVENTS_RESPONSE"

EVENT_COUNT=$(echo "$EVENTS_RESPONSE" | grep -o '"id":' | wc -l)
echo "✅ 当前有 $EVENT_COUNT 个事件"

# 测试前端API
echo "🌐 测试前端事件获取..."
FRONTEND_EVENTS=$(curl -s -X GET "http://localhost:58306/api/screen-events/products/$PRODUCT_ID/recent?limit=5" \
    -H "Authorization: Bearer $TOKEN")

echo "前端事件数据: $FRONTEND_EVENTS"

echo "🎯 事件系统测试完成！"
echo "💡 现在可以在监控大屏上看到真实的事件数据"
echo "🔗 访问: http://localhost:58307/products/$PRODUCT_ID/dashboard"
