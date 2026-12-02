#!/bin/bash

# 批量替换前端代码中的硬编码URL
# 将所有 'https://api.goodnewsring.online' 替换为使用环境变量

echo "开始修复前端硬编码URL..."

# 定义需要处理的文件列表
files=(
    "GoodNewsRingWebPage/src/components/Breadcrumb.tsx"
    "GoodNewsRingWebPage/src/pages/ProductCreate.tsx"
    "GoodNewsRingWebPage/src/pages/ProductMetrics.tsx"
    "GoodNewsRingWebPage/src/pages/MetricEdit.tsx"
    "GoodNewsRingWebPage/src/pages/MetricDetail.tsx"
    "GoodNewsRingWebPage/src/pages/ApiTokens.tsx"
    "GoodNewsRingWebPage/src/pages/ProductEdit.tsx"
    "GoodNewsRingWebPage/src/pages/ProductDetail.tsx"
    "GoodNewsRingWebPage/src/pages/MetricCreate.tsx"
    "GoodNewsRingWebPage/src/pages/MetricAlerts.tsx"
    "GoodNewsRingWebPage/src/pages/ApiDocs.tsx"
    "GoodNewsRingWebPage/src/pages/AlertCreate.tsx"
)

# 对每个文件进行处理
for file in "${files[@]}"; do
    if [ -f "$file" ]; then
        echo "处理文件: $file"
        
        # 检查文件是否已经导入了API配置
        if ! grep -q "import.*API.*from.*config/api" "$file"; then
            # 在import语句后添加API配置导入
            sed -i '' '/^import.*from.*react-router-dom/a\
import { API_BASE_URL, API_URL } from '\''../config/api'\'';
' "$file"
        fi
        
        # 替换硬编码的URL
        sed -i '' 's|https://api\.goodnewsring\.online/api|${API_URL}|g' "$file"
        sed -i '' 's|https://api\.goodnewsring\.online|${API_BASE_URL}|g' "$file"
        
        # 替换环境变量获取方式
        sed -i '' "s|import\.meta\.env\.VITE_API_BASE_URL || 'https://api\.goodnewsring\.online'|API_BASE_URL|g" "$file"
        
        echo "完成处理: $file"
    else
        echo "文件不存在: $file"
    fi
done

echo "批量修复完成！"
