#!/bin/bash

# 数据库结构同步脚本
# 功能：将本地的数据库结构同步到生产服务器

set -e

# 配置变量
# 目标主机与数据库口令一律从环境变量读取，不在仓库里写死网络位置与凭据。
SSH_SERVER="${GNR_SSH_SERVER:?请设置 GNR_SSH_SERVER，例如 'ssh -J jump@host root@target'}"
REMOTE_DB_HOST="${GNR_DB_HOST:-127.0.0.1}"
REMOTE_DB_PORT="${GNR_DB_PORT:-3306}"
REMOTE_DB_USER="${GNR_DB_USER:?请设置 GNR_DB_USER}"
REMOTE_DB_PASSWORD="${GNR_DB_PASSWORD:?请设置 GNR_DB_PASSWORD}"
REMOTE_DB_NAME="${GNR_DB_NAME:-goodnewsring}"
# 调用测试 API 用的 JWT，也来自环境变量。
API_TOKEN="${GNR_API_TOKEN:-}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查缺失的字段并添加
fix_products_table() {
    log_info "修复 products 表结构..."
    
    ${SSH_SERVER} "
        mysql -h ${REMOTE_DB_HOST} -P ${REMOTE_DB_PORT} -u ${REMOTE_DB_USER} -p${REMOTE_DB_PASSWORD} ${REMOTE_DB_NAME} << 'EOF'
-- 检查并添加 webhook_token 字段
SET @column_exists = (
    SELECT COUNT(*)
    FROM INFORMATION_SCHEMA.COLUMNS
    WHERE TABLE_SCHEMA = '${REMOTE_DB_NAME}'
    AND TABLE_NAME = 'products'
    AND COLUMN_NAME = 'webhook_token'
);

SET @sql = IF(@column_exists = 0,
    'ALTER TABLE products ADD COLUMN webhook_token VARCHAR(255) NULL UNIQUE',
    'SELECT \"webhook_token column already exists\" as message'
);

PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加索引（如果不存在）
CREATE INDEX IF NOT EXISTS idx_products_webhook_token ON products(webhook_token);

SHOW COLUMNS FROM products;
EOF
    "
}

# 检查并创建缺失的表
check_and_create_tables() {
    log_info "检查并创建缺失的表..."
    
    ${SSH_SERVER} "
        mysql -h ${REMOTE_DB_HOST} -P ${REMOTE_DB_PORT} -u ${REMOTE_DB_USER} -p${REMOTE_DB_PASSWORD} ${REMOTE_DB_NAME} << 'EOF'
-- 检查 messages 表是否存在
CREATE TABLE IF NOT EXISTS messages (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    type VARCHAR(50) NOT NULL,
    sender_id BIGINT UNSIGNED NULL,
    receiver_id BIGINT UNSIGNED NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'unread',
    related_id BIGINT UNSIGNED NULL,
    related_type VARCHAR(50) NULL,
    extra_data JSON NULL,
    expires_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    INDEX idx_messages_sender_id (sender_id),
    INDEX idx_messages_receiver_id (receiver_id),
    INDEX idx_messages_status (status),
    INDEX idx_messages_related_id (related_id),
    INDEX idx_messages_deleted_at (deleted_at)
);

-- 检查 product_invitations 表是否存在
CREATE TABLE IF NOT EXISTS product_invitations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    product_id BIGINT UNSIGNED NOT NULL,
    inviter_id BIGINT UNSIGNED NOT NULL,
    invitee_email VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'member',
    status VARCHAR(20) DEFAULT 'pending',
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    INDEX idx_product_invitations_product_id (product_id),
    INDEX idx_product_invitations_inviter_id (inviter_id),
    INDEX idx_product_invitations_token (token),
    INDEX idx_product_invitations_deleted_at (deleted_at)
);

SHOW TABLES;
EOF
    "
}

# 验证修复结果
verify_fixes() {
    log_info "验证数据库结构修复结果..."
    
    ${SSH_SERVER} "
        mysql -h ${REMOTE_DB_HOST} -P ${REMOTE_DB_PORT} -u ${REMOTE_DB_USER} -p${REMOTE_DB_PASSWORD} ${REMOTE_DB_NAME} << 'EOF'
-- 检查 products 表结构
SELECT 'Products table structure:' as info;
DESCRIBE products;

-- 检查 messages 表结构
SELECT 'Messages table structure:' as info;
DESCRIBE messages;

-- 检查所有表
SELECT 'All tables:' as info;
SHOW TABLES;
EOF
    "
}

# 重启后端容器以应用更改
restart_backend() {
    log_info "重启后端容器..."
    
    ${SSH_SERVER} "
        docker restart goodnewsring-backend
        sleep 5
        docker logs --tail 10 goodnewsring-backend
    "
}

# 测试API
test_api() {
    log_info "测试API..."
    
    # 测试 messages API
    log_info "测试 messages API..."
    curl -s -H "Authorization: Bearer ${API_TOKEN:?请设置 GNR_API_TOKEN}" \
        https://api.goodnewsring.online/api/messages/unread-count || echo "Messages API failed"
    
    echo ""
    
    # 测试 dashboard API
    log_info "测试 dashboard API..."
    curl -s -H "Authorization: Bearer ${API_TOKEN:?请设置 GNR_API_TOKEN}" \
        https://api.goodnewsring.online/api/dashboard/stats || echo "Dashboard API failed"
}

# 主函数
main() {
    log_info "开始同步数据库结构..."
    
    # 修复 products 表
    fix_products_table
    
    # 检查并创建缺失的表
    check_and_create_tables
    
    # 验证修复结果
    verify_fixes
    
    # 重启后端容器
    restart_backend
    
    # 测试API
    test_api
    
    log_success "数据库结构同步完成！"
}

# 执行主函数
main
