# Scripts 目录说明

本目录包含项目的各种工具脚本和SQL文件。

## 数据库相关脚本

### SQL 文件
- **create_dashboard_table.sql** - 创建仪表板相关表结构
- **fix_database_structure.sql** - 修复数据库结构问题
- **migrate_production.sql** - 生产环境数据库迁移脚本

### Shell 脚本
- **apply_db_fix.sh** - 应用数据库修复脚本
- **sync_db_structure.sh** - 同步数据库结构到生产环境

## 测试和数据生成脚本

- **create_real_events.sh** - 创建真实的事件数据用于测试
- **create_sample_products.sh** - 创建示例产品数据
- **insert_real_github_data.sh** - 插入真实的GitHub数据
- **sync_github_data.sh** - 同步GitHub仓库数据
- **test_app.sh** - 应用功能测试脚本
- **test_events_system.sh** - 事件系统测试脚本
- **test_github_task_history.js** - GitHub任务历史功能测试
- **test_team_members.js** - 团队成员功能测试

## OAuth 和配置脚本

- **fix_oauth.sh** - 修复OAuth配置问题
- **quick_setup_oauth.sh** - 快速设置OAuth（推荐用于新环境）
- **setup_dev_oauth.sh** - 设置开发环境的OAuth配置
- **fix_hardcoded_urls.sh** - 修复代码中的硬编码URL

## 使用说明

### 首次部署
```bash
# 1. 设置OAuth
./scripts/quick_setup_oauth.sh

# 2. 创建示例数据（可选）
./scripts/create_sample_products.sh
```

### 开发环境
```bash
# 设置开发环境的OAuth
./scripts/setup_dev_oauth.sh

# 测试应用
./scripts/test_app.sh
```

### 数据库维护
```bash
# 同步数据库结构
./scripts/sync_db_structure.sh

# 应用数据库修复
./scripts/apply_db_fix.sh
```

## 注意事项

1. 所有脚本执行前请确保：
   - 已配置正确的环境变量（.env文件）
   - 数据库服务正常运行
   - 有足够的执行权限

2. 生产环境操作前请务必备份数据

3. OAuth相关脚本会修改配置文件，请谨慎使用
