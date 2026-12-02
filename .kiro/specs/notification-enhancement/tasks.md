# Implementation Plan: Notification Enhancement

## Overview

本实现计划将通知增强功能分解为可执行的编码任务，按照数据模型 → 核心服务 → API接口 → 前端界面的顺序实现。

## Tasks

- [x] 1. 数据模型和数据库迁移
  - [x] 1.1 创建 NotificationRecord 模型
    - 在 `internal/models/notification_record.go` 创建通知记录模型
    - 包含所有必需字段：notification_config_id, metric_id, status, request_payload, response_payload, error_message, retry_count, next_retry_at, timestamps
    - 定义状态常量：pending, success, failed, retrying
    - _Requirements: 1.1, 1.3_
  - [x] 1.2 扩展 ProductNotification 模型
    - 在 `internal/models/product_notification.go` 添加新字段
    - 添加触发条件字段：trigger_type, trigger_threshold
    - 添加静默期字段：cooldown_minutes
    - 添加模板字段：title_template, content_template
    - 添加重试配置：max_retries, retry_interval
    - 添加统计计算字段（非持久化）
    - _Requirements: 3.1, 5.1, 6.1_
  - [x] 1.3 创建数据库迁移
    - 在 `internal/database/migrations.go` 添加自动迁移
    - 确保新表和字段正确创建
    - _Requirements: 1.3_

- [x] 2. 核心服务实现
  - [x] 2.1 实现 TemplateRenderer 服务
    - 创建 `internal/services/template_renderer.go`
    - 实现 RenderTemplate 方法，支持变量替换
    - 实现 ValidateTemplate 方法，验证模板语法
    - 提供默认模板
    - _Requirements: 5.2, 5.3, 5.4_
  - [x] 2.2 编写 TemplateRenderer 属性测试
    - **Property 10: Template Variable Replacement**
    - **Property 11: Template Validation**
    - **Validates: Requirements 5.2, 5.4**
  - [x] 2.3 实现 NotificationRecordService 服务
    - 创建 `internal/services/notification_record_service.go`
    - 实现 CreateRecord, UpdateRecord 方法
    - 实现 GetRecordsByConfigID 方法（支持分页和过滤）
    - 实现 GetConfigStats 方法（计算统计信息）
    - 实现 GetPendingRetries 方法
    - _Requirements: 1.1, 1.2, 1.4, 4.1, 4.2, 4.3_
  - [x] 2.4 编写 NotificationRecordService 属性测试
    - **Property 1: Notification Record Creation**
    - **Property 2: Record Pagination and Sorting**
    - **Property 3: Record Filtering**
    - **Property 9: Statistics Calculation**
    - **Validates: Requirements 1.1, 1.2, 1.3, 1.4, 4.1, 4.2, 4.3**
  - [x] 2.5 实现 NotificationEvaluator 服务
    - 创建 `internal/services/notification_evaluator.go`
    - 实现 CheckTriggerCondition 方法（支持 any_change, absolute, relative）
    - 实现 CheckCooldown 方法
    - 实现 EvaluateAndSend 方法（整合评估和发送逻辑）
    - _Requirements: 3.2, 3.3, 3.4, 3.5, 6.2, 6.3_
  - [x] 2.6 编写 NotificationEvaluator 属性测试
    - **Property 8: Trigger Condition Evaluation**
    - **Property 12: Cooldown Enforcement**
    - **Property 13: Suppressed Notification Logging**
    - **Validates: Requirements 3.2, 3.3, 3.4, 3.5, 6.2, 6.3**

- [x] 3. Checkpoint - 核心服务测试
  - 确保所有核心服务测试通过
  - 如有问题请询问用户

- [x] 4. 重试机制实现
  - [x] 4.1 增强 NotificationService 错误处理
    - 修改 `internal/services/notification_service.go`
    - 区分可重试和不可重试错误
    - 返回结构化的错误信息
    - _Requirements: 2.5_
  - [x] 4.2 实现 RetryWorker 服务
    - 创建 `internal/services/retry_worker.go`
    - 实现指数退避算法计算下次重试时间
    - 实现 ProcessRetries 方法处理待重试记录
    - 实现 Start/Stop 方法管理后台任务
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  - [x] 4.3 编写 RetryWorker 属性测试
    - **Property 4: Retry on Failure**
    - **Property 5: Permanent Failure After Max Retries**
    - **Property 6: Successful Retry Updates Record**
    - **Property 7: No Retry for Invalid Configuration**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 2.5**

- [x] 5. 集成现有通知流程
  - [x] 5.1 修改 MetricService 集成新通知流程
    - 修改 `internal/services/metric_service.go`
    - 将 sendMetricChangeNotifications 替换为使用 NotificationEvaluator
    - 确保所有通知都经过评估和记录
    - _Requirements: 1.1, 3.5_
  - [x] 5.2 在应用启动时初始化 RetryWorker
    - 修改 `cmd/server/main.go` 或相应的启动文件
    - 启动时创建并启动 RetryWorker
    - 优雅关闭时停止 RetryWorker
    - _Requirements: 2.1_

- [x] 6. Checkpoint - 集成测试
  - 确保通知流程正常工作
  - 测试重试机制
  - 如有问题请询问用户

- [x] 7. API 接口实现
  - [x] 7.1 实现通知记录 API Handler
    - 创建或扩展 `internal/handlers/notification_record_handler.go`
    - 实现 GET /api/notifications/:id/records 接口
    - 实现 GET /api/notifications/:id/stats 接口
    - _Requirements: 1.2, 1.4, 4.1_
  - [x] 7.2 扩展通知配置 API
    - 修改 `internal/handlers/product_notification_handler.go`
    - 更新创建/更新接口支持新字段
    - 实现 POST /api/notifications/test-template 接口
    - _Requirements: 3.1, 5.1, 5.4, 6.1_
  - [x] 7.3 注册新路由
    - 修改 `internal/routes/routes.go`
    - 添加新的 API 路由
    - _Requirements: 1.2, 4.1_

- [x] 8. Checkpoint - API 测试
  - 使用 curl 或 Postman 测试所有新 API
  - 确保权限验证正常
  - 如有问题请询问用户

- [x] 9. 前端界面实现
  - [x] 9.1 扩展通知配置表单
    - 修改 `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx`
    - 添加触发条件配置（类型选择、阈值输入）
    - 添加静默期配置
    - 添加自定义模板配置
    - 添加重试配置
    - _Requirements: 3.1, 5.1, 6.1_
  - [x] 9.2 实现通知记录列表页面
    - 创建通知记录查看组件
    - 支持分页和过滤
    - 显示发送状态、时间、错误信息
    - _Requirements: 1.2, 1.4_
  - [x] 9.3 实现通知统计展示
    - 在通知配置详情中显示统计信息
    - 显示成功率、健康状态
    - _Requirements: 4.1, 4.2, 4.3_

- [x] 10. Final Checkpoint - 全面测试
  - 确保所有功能正常工作
  - 测试端到端通知流程
  - 如有问题请询问用户

## Notes

- All tasks including property-based tests are required
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests use `gopter` library for Go
