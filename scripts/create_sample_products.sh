#!/bin/bash

# 批量创建示例产品脚本

API_URL="http://localhost:58306/api"
PRODUCT_COUNT=100

echo "🚀 开始批量创建 ${PRODUCT_COUNT} 个示例产品..."

# 获取游客登录token
echo "📝 获取游客登录token..."
TOKEN=$(curl -s -X POST "${API_URL}/auth/guest/login" | grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
    echo "❌ 获取token失败"
    exit 1
fi

echo "✅ Token获取成功"

# 产品类型和描述模板
declare -a PRODUCT_TYPES=(
    "SaaS平台"
    "移动应用"
    "电商平台"
    "企业管理系统"
    "数据分析平台"
    "社交网络"
    "在线教育平台"
    "云服务平台"
    "IoT智能设备"
    "金融科技应用"
)

declare -a DESCRIPTIONS=(
    "专注于提升用户体验和业务增长的创新产品"
    "通过数据驱动决策，优化产品核心指标"
    "打造行业领先的数字化解决方案"
    "为用户提供高效便捷的服务体验"
    "助力企业实现数字化转型升级"
    "基于AI技术的智能化产品平台"
    "构建完整的生态系统，赋能合作伙伴"
    "以用户为中心的产品设计理念"
    "持续创新，引领行业发展趋势"
    "数据安全可靠，性能稳定高效"
)

# 开始创建产品
SUCCESS_COUNT=0
FAIL_COUNT=0

for i in $(seq 1 $PRODUCT_COUNT); do
    # 随机选择产品类型和描述
    TYPE_INDEX=$((RANDOM % ${#PRODUCT_TYPES[@]}))
    DESC_INDEX=$((RANDOM % ${#DESCRIPTIONS[@]}))
    
    PRODUCT_TYPE="${PRODUCT_TYPES[$TYPE_INDEX]}"
    DESCRIPTION="${DESCRIPTIONS[$DESC_INDEX]}"
    
    # 生成产品名称
    PRODUCT_NAME="${PRODUCT_TYPE} v${i}"
    
    # 生成产品首页URL
    HOMEPAGE="https://product${i}.example.com"
    
    # 创建产品
    RESPONSE=$(curl -s -X POST "${API_URL}/products" \
        -H "Authorization: Bearer ${TOKEN}" \
        -H "Content-Type: application/json" \
        -d "{
            \"name\": \"${PRODUCT_NAME}\",
            \"description\": \"${DESCRIPTION}\",
            \"homepage\": \"${HOMEPAGE}\"
        }")
    
    # 检查是否成功
    if echo "$RESPONSE" | grep -q '"id"'; then
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        echo "✅ [$SUCCESS_COUNT/$PRODUCT_COUNT] 创建成功: ${PRODUCT_NAME}"
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
        echo "❌ [$i/$PRODUCT_COUNT] 创建失败: ${PRODUCT_NAME}"
    fi
    
    # 每10个产品显示一次进度
    if [ $((i % 10)) -eq 0 ]; then
        echo "📊 进度: $i/$PRODUCT_COUNT (成功: $SUCCESS_COUNT, 失败: $FAIL_COUNT)"
    fi
    
    # 短暂延迟，避免请求过快
    sleep 0.1
done

echo ""
echo "🎉 批量创建完成！"
echo "===================================="
echo "✅ 成功创建: $SUCCESS_COUNT 个产品"
echo "❌ 失败: $FAIL_COUNT 个产品"
echo "📊 总计: $PRODUCT_COUNT 个产品"
echo "===================================="
