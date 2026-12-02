#!/bin/bash

# 直接从GitHub API获取真实数据并插入数据库
# 用于修复虚假数据问题

echo "🔄 开始获取GitHub真实数据..."

# GitHub仓库信息
REPO_OWNER="todo-for-ai"
REPO_NAME="todo-for-ai"
REPO_URL="https://api.github.com/repos/$REPO_OWNER/$REPO_NAME"

echo "📡 从GitHub API获取仓库数据: $REPO_OWNER/$REPO_NAME"

# 调用GitHub API获取仓库信息
REPO_DATA=$(curl -s "$REPO_URL")

# 检查API调用是否成功
if echo "$REPO_DATA" | grep -q "message"; then
    echo "❌ GitHub API调用失败:"
    echo "$REPO_DATA"
    exit 1
fi

# 解析数据
STARS=$(echo "$REPO_DATA" | grep '"stargazers_count"' | cut -d':' -f2 | cut -d',' -f1 | tr -d ' ')
FORKS=$(echo "$REPO_DATA" | grep '"forks_count"' | cut -d':' -f2 | cut -d',' -f1 | tr -d ' ')
WATCHERS=$(echo "$REPO_DATA" | grep '"watchers_count"' | cut -d':' -f2 | cut -d',' -f1 | tr -d ' ')
OPEN_ISSUES=$(echo "$REPO_DATA" | grep '"open_issues_count"' | cut -d':' -f2 | cut -d',' -f1 | tr -d ' ')

echo "📊 获取到的数据:"
echo "  ⭐ Stars: $STARS"
echo "  🍴 Forks: $FORKS"
echo "  👀 Watchers: $WATCHERS"
echo "  🐛 Open Issues: $OPEN_ISSUES"

# 获取Pull Requests数量（需要单独API调用）
PR_URL="https://api.github.com/repos/$REPO_OWNER/$REPO_NAME/pulls?state=open"
PR_DATA=$(curl -s "$PR_URL")
OPEN_PRS=$(echo "$PR_DATA" | grep -o '"number"' | wc -l | tr -d ' ')

echo "  📝 Open PRs: $OPEN_PRS"

# 当前时间戳
CURRENT_TIME=$(date '+%Y-%m-%d %H:%M:%S')

echo "💾 插入数据到数据库..."

# 插入指标报告数据
mysql -h localhost -u root -pREDACTED_DB_PASSWORD goodnewsring << EOF
-- 插入GitHub Stars数据
INSERT INTO metric_reports (metric_id, product_id, user_id, value, change, message, created_at, updated_at)
VALUES (1, 3, 1, $STARS, 0, 'Real GitHub data sync', '$CURRENT_TIME', '$CURRENT_TIME');

-- 插入GitHub Forks数据
INSERT INTO metric_reports (metric_id, product_id, user_id, value, change, message, created_at, updated_at)
VALUES (2, 3, 1, $FORKS, 0, 'Real GitHub data sync', '$CURRENT_TIME', '$CURRENT_TIME');

-- 插入GitHub Issues数据
INSERT INTO metric_reports (metric_id, product_id, user_id, value, change, message, created_at, updated_at)
VALUES (3, 3, 1, $OPEN_ISSUES, 0, 'Real GitHub data sync', '$CURRENT_TIME', '$CURRENT_TIME');

-- 插入GitHub Pull Requests数据
INSERT INTO metric_reports (metric_id, product_id, user_id, value, change, message, created_at, updated_at)
VALUES (4, 3, 1, $OPEN_PRS, 0, 'Real GitHub data sync', '$CURRENT_TIME', '$CURRENT_TIME');
EOF

if [ $? -eq 0 ]; then
    echo "✅ 数据插入成功！"
else
    echo "❌ 数据插入失败！"
    exit 1
fi

# 验证插入的数据
echo "🔍 验证插入的数据..."
mysql -h localhost -u root -pREDACTED_DB_PASSWORD goodnewsring -e "
    SELECT 
        m.name as metric_name,
        mr.value,
        mr.message,
        mr.created_at
    FROM metrics m 
    JOIN metric_reports mr ON m.id = mr.metric_id 
    WHERE m.product_id = 3 
    ORDER BY mr.created_at DESC, m.id
    LIMIT 4;
" 2>/dev/null

echo "🎉 GitHub真实数据插入完成！"
echo "💡 现在可以刷新前端页面查看真实数据了"
