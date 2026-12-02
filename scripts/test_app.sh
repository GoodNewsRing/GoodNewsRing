#!/bin/bash

# 捷音坊应用测试脚本

# 不使用set -e，让所有测试都能执行

echo "🧪 开始测试捷音坊应用..."
echo "================================"

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 测试计数
PASSED=0
FAILED=0

# 测试函数
test_endpoint() {
    local test_name=$1
    local url=$2
    local expected_code=$3
    
    echo -n "测试: $test_name ... "
    
    http_code=$(curl -s -o /dev/null -w "%{http_code}" "$url")
    
    if [ "$http_code" = "$expected_code" ]; then
        echo -e "${GREEN}✓ PASSED${NC} (HTTP $http_code)"
        ((PASSED++))
    else
        echo -e "${RED}✗ FAILED${NC} (Expected $expected_code, got $http_code)"
        ((FAILED++))
    fi
}

# 1. 测试后端健康检查
echo ""
echo "📊 后端API测试"
echo "--------------------------------"
test_endpoint "后端健康检查" "http://localhost:58306/health" "200"

# 2. 测试认证相关接口（未授权应返回401或400）
test_endpoint "产品列表接口（需授权）" "http://localhost:58306/api/products" "401"
test_endpoint "用户信息接口（需授权）" "http://localhost:58306/api/user" "401"

# 3. 测试前端页面
echo ""
echo "🎨 前端页面测试"
echo "--------------------------------"
test_endpoint "前端首页" "http://localhost:58307" "200"
test_endpoint "前端静态资源" "http://localhost:58307/favicon.ico" "200"

# 4. 测试数据库连接
echo ""
echo "💾 数据库测试"
echo "--------------------------------"
echo -n "测试: 数据库连接 ... "
if mysql -u root -pREDACTED_DB_PASSWORD -e "USE goodnewsring; SELECT 1;" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ PASSED${NC}"
    ((PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    ((FAILED++))
fi

echo -n "测试: 数据库表结构 ... "
table_count=$(mysql -u root -pREDACTED_DB_PASSWORD -e "USE goodnewsring; SHOW TABLES;" 2>/dev/null | wc -l)
if [ $table_count -gt 10 ]; then
    echo -e "${GREEN}✓ PASSED${NC} (共 $((table_count-1)) 张表)"
    ((PASSED++))
else
    echo -e "${RED}✗ FAILED${NC} (表数量不足)"
    ((FAILED++))
fi

# 5. 测试服务进程
echo ""
echo "⚙️  服务进程测试"
echo "--------------------------------"
echo -n "测试: 后端进程运行 ... "
if lsof -Pi :58306 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${GREEN}✓ PASSED${NC}"
    ((PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    ((FAILED++))
fi

echo -n "测试: 前端进程运行 ... "
if lsof -Pi :58307 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${GREEN}✓ PASSED${NC}"
    ((PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    ((FAILED++))
fi

# 测试总结
echo ""
echo "================================"
echo "📋 测试总结"
echo "--------------------------------"
echo -e "通过: ${GREEN}$PASSED${NC}"
echo -e "失败: ${RED}$FAILED${NC}"
echo -e "总计: $((PASSED + FAILED))"
echo "================================"

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}🎉 所有测试通过！${NC}"
    exit 0
else
    echo -e "${RED}❌ 部分测试失败${NC}"
    exit 1
fi
