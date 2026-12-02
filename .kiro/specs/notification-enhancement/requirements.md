# Requirements Document

## Introduction

增强捷音坊（GoodNewsRing）的通知推送系统，提供更可靠的通知发送机制、完整的推送记录追踪、以及灵活的触发条件配置。确保用户即使不在大屏监控页面，也能通过外部渠道（Server酱、钉钉、企业微信、飞书等）及时收到好消息通知。

## Glossary

- **Notification_Service**: 通知服务，负责向外部渠道发送通知消息
- **Notification_Record**: 通知记录，存储每次通知发送的详细信息和状态
- **Notification_Config**: 通知配置，定义通知渠道和相关参数
- **Trigger_Condition**: 触发条件，定义何时发送通知的规则
- **Retry_Policy**: 重试策略，定义通知发送失败后的重试机制
- **Metric_Report**: 指标报告，包含指标变化的数据

## Requirements

### Requirement 1: 通知发送记录

**User Story:** As a 用户, I want 查看通知发送的历史记录, so that 我可以了解通知是否成功发送以及发送的详细信息。

#### Acceptance Criteria

1. WHEN a notification is sent, THE Notification_Service SHALL create a Notification_Record with status, timestamp, and response details
2. WHEN a user requests notification history, THE System SHALL return paginated Notification_Records sorted by creation time descending
3. THE Notification_Record SHALL contain notification_config_id, metric_id, status, request_payload, response_payload, error_message, retry_count, and timestamps
4. WHEN viewing notification records, THE System SHALL support filtering by status, notification type, and time range

### Requirement 2: 通知发送重试机制

**User Story:** As a 用户, I want 通知发送失败时自动重试, so that 我不会因为临时网络问题而错过重要通知。

#### Acceptance Criteria

1. WHEN a notification fails to send, THE Notification_Service SHALL retry according to the configured Retry_Policy
2. THE Retry_Policy SHALL support configurable max_retries (default 3) and retry_interval (default exponential backoff starting at 30 seconds)
3. WHEN max_retries is exceeded, THE Notification_Service SHALL mark the Notification_Record as permanently failed
4. WHEN a retry succeeds, THE Notification_Service SHALL update the Notification_Record status to success and record the successful attempt
5. THE System SHALL NOT retry notifications that fail due to invalid configuration (e.g., invalid webhook URL format)

### Requirement 3: 通知触发条件配置

**User Story:** As a 用户, I want 配置通知的触发条件, so that 我只在满足特定条件时才收到通知，避免通知过多。

#### Acceptance Criteria

1. THE Notification_Config SHALL support trigger conditions including: any_change, absolute_threshold, and relative_threshold
2. WHEN trigger_condition is any_change, THE System SHALL send notification for any positive metric change
3. WHEN trigger_condition is absolute_threshold, THE System SHALL send notification only when change value exceeds the configured threshold
4. WHEN trigger_condition is relative_threshold, THE System SHALL send notification only when change percentage exceeds the configured threshold
5. THE System SHALL evaluate trigger conditions before attempting to send notifications

### Requirement 4: 通知状态查询

**User Story:** As a 用户, I want 查看通知配置的发送统计, so that 我可以了解通知渠道的健康状态。

#### Acceptance Criteria

1. WHEN a user views notification config details, THE System SHALL display total_sent, success_count, failure_count, and last_sent_at
2. THE System SHALL calculate and display success_rate as a percentage
3. WHEN success_rate drops below 80%, THE System SHALL mark the notification config as potentially unhealthy

### Requirement 5: 通知内容模板

**User Story:** As a 用户, I want 自定义通知消息的内容模板, so that 我可以收到更符合我需求的通知格式。

#### Acceptance Criteria

1. THE Notification_Config SHALL support custom title_template and content_template fields
2. THE System SHALL support template variables: ${product_name}, ${metric_name}, ${old_value}, ${new_value}, ${change_value}, ${change_percent}, ${unit}, ${timestamp}
3. WHEN custom templates are not configured, THE System SHALL use default templates
4. THE System SHALL validate template syntax before saving configuration

### Requirement 6: 通知静默期

**User Story:** As a 用户, I want 设置通知静默期, so that 我不会在短时间内收到同一指标的重复通知。

#### Acceptance Criteria

1. THE Notification_Config SHALL support a cooldown_minutes field (default 0, meaning no cooldown)
2. WHEN cooldown_minutes is set, THE System SHALL NOT send duplicate notifications for the same metric within the cooldown period
3. WHEN a notification is suppressed due to cooldown, THE System SHALL log this event but NOT create a failed Notification_Record
