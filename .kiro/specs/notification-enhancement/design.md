# Design Document: Notification Enhancement

## Overview

本设计文档描述了捷音坊通知推送系统的增强方案，主要包括：通知发送记录、重试机制、触发条件配置、状态统计、内容模板和静默期功能。

系统采用 Go 语言实现后端服务，使用 GORM 进行数据库操作，前端使用 React + TypeScript + Ant Design。

## Architecture

```mermaid
graph TB
    subgraph "触发层"
        MS[MetricService] -->|指标变化| NE[NotificationEvaluator]
    end
    
    subgraph "评估层"
        NE -->|检查触发条件| TC[TriggerConditionChecker]
        NE -->|检查静默期| CC[CooldownChecker]
    end
    
    subgraph "发送层"
        NE -->|满足条件| NS[NotificationSender]
        NS -->|发送通知| WH[Webhook Clients]
        NS -->|记录结果| NR[NotificationRecord]
    end
    
    subgraph "重试层"
        NR -->|失败记录| RQ[RetryQueue]
        RQ -->|定时重试| NS
    end
    
    subgraph "存储层"
        DB[(Database)]
        NR --> DB
        TC --> DB
        CC --> DB
    end
```

## Components and Interfaces

### 1. NotificationRecord Model

```go
// NotificationRecord 通知发送记录
type NotificationRecord struct {
    ID                   uint           `json:"id" gorm:"primaryKey"`
    NotificationConfigID uint           `json:"notification_config_id" gorm:"not null;index"`
    MetricID             uint           `json:"metric_id" gorm:"index"`
    MetricReportID       uint           `json:"metric_report_id" gorm:"index"`
    Status               string         `json:"status" gorm:"type:varchar(20);not null;index"` // pending, success, failed, retrying
    RequestPayload       string         `json:"request_payload" gorm:"type:text"`
    ResponsePayload      string         `json:"response_payload" gorm:"type:text"`
    ErrorMessage         string         `json:"error_message" gorm:"type:text"`
    RetryCount           int            `json:"retry_count" gorm:"default:0"`
    NextRetryAt          *time.Time     `json:"next_retry_at" gorm:"index"`
    CreatedAt            time.Time      `json:"created_at"`
    UpdatedAt            time.Time      `json:"updated_at"`
    
    // Relations
    NotificationConfig ProductNotification `json:"notification_config" gorm:"foreignKey:NotificationConfigID"`
    Metric             Metric              `json:"metric" gorm:"foreignKey:MetricID"`
}

const (
    NotificationStatusPending  = "pending"
    NotificationStatusSuccess  = "success"
    NotificationStatusFailed   = "failed"
    NotificationStatusRetrying = "retrying"
)
```

### 2. Enhanced ProductNotification Model

```go
// ProductNotification 增强的通知配置（扩展现有模型）
type ProductNotification struct {
    // ... existing fields ...
    
    // 触发条件
    TriggerType      string  `json:"trigger_type" gorm:"type:varchar(20);default:'any_change'"` // any_change, absolute, relative
    TriggerThreshold float64 `json:"trigger_threshold" gorm:"default:0"`
    
    // 静默期（分钟）
    CooldownMinutes int `json:"cooldown_minutes" gorm:"default:0"`
    
    // 自定义模板
    TitleTemplate   string `json:"title_template" gorm:"type:text"`
    ContentTemplate string `json:"content_template" gorm:"type:text"`
    
    // 重试配置
    MaxRetries    int `json:"max_retries" gorm:"default:3"`
    RetryInterval int `json:"retry_interval" gorm:"default:30"` // 初始重试间隔（秒）
    
    // 统计字段（计算字段，不存储）
    TotalSent    int64     `json:"total_sent" gorm:"-"`
    SuccessCount int64     `json:"success_count" gorm:"-"`
    FailureCount int64     `json:"failure_count" gorm:"-"`
    LastSentAt   time.Time `json:"last_sent_at" gorm:"-"`
    SuccessRate  float64   `json:"success_rate" gorm:"-"`
    IsHealthy    bool      `json:"is_healthy" gorm:"-"`
}
```

### 3. NotificationEvaluator Service

```go
type NotificationEvaluator struct {
    db                  *gorm.DB
    notificationService *NotificationService
}

// EvaluateAndSend 评估触发条件并发送通知
func (e *NotificationEvaluator) EvaluateAndSend(metric Metric, report MetricReport) error

// CheckTriggerCondition 检查是否满足触发条件
func (e *NotificationEvaluator) CheckTriggerCondition(config ProductNotification, oldValue, newValue float64) bool

// CheckCooldown 检查是否在静默期内
func (e *NotificationEvaluator) CheckCooldown(configID, metricID uint) bool
```

### 4. NotificationRecordService

```go
type NotificationRecordService struct {
    db *gorm.DB
}

// CreateRecord 创建通知记录
func (s *NotificationRecordService) CreateRecord(record *NotificationRecord) error

// UpdateRecord 更新通知记录
func (s *NotificationRecordService) UpdateRecord(recordID uint, updates map[string]interface{}) error

// GetRecordsByConfigID 获取配置的通知记录
func (s *NotificationRecordService) GetRecordsByConfigID(configID uint, page, pageSize int, filters map[string]interface{}) ([]NotificationRecord, int64, error)

// GetConfigStats 获取配置的统计信息
func (s *NotificationRecordService) GetConfigStats(configID uint) (*NotificationStats, error)

// GetPendingRetries 获取待重试的记录
func (s *NotificationRecordService) GetPendingRetries() ([]NotificationRecord, error)
```

### 5. RetryWorker

```go
type RetryWorker struct {
    recordService       *NotificationRecordService
    notificationService *NotificationService
    ticker              *time.Ticker
    stopChan            chan struct{}
}

// Start 启动重试工作器
func (w *RetryWorker) Start()

// Stop 停止重试工作器
func (w *RetryWorker) Stop()

// ProcessRetries 处理待重试的通知
func (w *RetryWorker) ProcessRetries()

// CalculateNextRetryTime 计算下次重试时间（指数退避）
func (w *RetryWorker) CalculateNextRetryTime(retryCount int, baseInterval int) time.Time
```

### 6. TemplateRenderer

```go
type TemplateRenderer struct{}

// RenderTemplate 渲染模板
func (r *TemplateRenderer) RenderTemplate(template string, vars TemplateVariables) (string, error)

// ValidateTemplate 验证模板语法
func (r *TemplateRenderer) ValidateTemplate(template string) error

// GetDefaultTitleTemplate 获取默认标题模板
func (r *TemplateRenderer) GetDefaultTitleTemplate() string

// GetDefaultContentTemplate 获取默认内容模板
func (r *TemplateRenderer) GetDefaultContentTemplate() string

type TemplateVariables struct {
    ProductName   string
    MetricName    string
    OldValue      float64
    NewValue      float64
    ChangeValue   float64
    ChangePercent float64
    Unit          string
    Timestamp     string
}
```

## Data Models

### Database Schema Changes

```sql
-- 新增通知记录表
CREATE TABLE notification_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    notification_config_id BIGINT UNSIGNED NOT NULL,
    metric_id BIGINT UNSIGNED,
    metric_report_id BIGINT UNSIGNED,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    request_payload TEXT,
    response_payload TEXT,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    next_retry_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_config_id (notification_config_id),
    INDEX idx_metric_id (metric_id),
    INDEX idx_status (status),
    INDEX idx_next_retry (next_retry_at),
    INDEX idx_created_at (created_at)
);

-- 扩展 product_notifications 表
ALTER TABLE product_notifications
ADD COLUMN trigger_type VARCHAR(20) DEFAULT 'any_change',
ADD COLUMN trigger_threshold DECIMAL(20,4) DEFAULT 0,
ADD COLUMN cooldown_minutes INT DEFAULT 0,
ADD COLUMN title_template TEXT,
ADD COLUMN content_template TEXT,
ADD COLUMN max_retries INT DEFAULT 3,
ADD COLUMN retry_interval INT DEFAULT 30;
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Notification Record Creation

*For any* notification send attempt, the system SHALL create a NotificationRecord containing all required fields (notification_config_id, metric_id, status, timestamps) before the send operation completes.

**Validates: Requirements 1.1, 1.3**

### Property 2: Record Pagination and Sorting

*For any* request for notification records with pagination parameters, the returned records SHALL be sorted by created_at descending, and the total count SHALL equal the actual number of matching records.

**Validates: Requirements 1.2**

### Property 3: Record Filtering

*For any* filter criteria (status, type, time range) applied to notification records, all returned records SHALL match the specified criteria.

**Validates: Requirements 1.4**

### Property 4: Retry on Failure

*For any* notification that fails with a retryable error and has retry_count < max_retries, the system SHALL schedule a retry with next_retry_at set according to exponential backoff.

**Validates: Requirements 2.1, 2.2**

### Property 5: Permanent Failure After Max Retries

*For any* notification where retry_count >= max_retries, the system SHALL mark the record status as "failed" and SHALL NOT schedule further retries.

**Validates: Requirements 2.3**

### Property 6: Successful Retry Updates Record

*For any* retry attempt that succeeds, the system SHALL update the NotificationRecord status to "success" and record the final retry_count.

**Validates: Requirements 2.4**

### Property 7: No Retry for Invalid Configuration

*For any* notification that fails due to invalid configuration (malformed URL, missing required fields), the system SHALL mark it as permanently failed without scheduling retries.

**Validates: Requirements 2.5**

### Property 8: Trigger Condition Evaluation

*For any* metric change and notification config with trigger conditions:
- If trigger_type is "any_change" and change > 0, notification SHALL be triggered
- If trigger_type is "absolute" and change >= threshold, notification SHALL be triggered
- If trigger_type is "relative" and change_percent >= threshold, notification SHALL be triggered
- Otherwise, notification SHALL NOT be triggered

**Validates: Requirements 3.2, 3.3, 3.4, 3.5**

### Property 9: Statistics Calculation

*For any* notification config with N total records, S successful records, and F failed records:
- total_sent SHALL equal N
- success_count SHALL equal S
- failure_count SHALL equal F
- success_rate SHALL equal (S / N) * 100 when N > 0, else 0
- is_healthy SHALL be true when success_rate >= 80 or N == 0

**Validates: Requirements 4.1, 4.2, 4.3**

### Property 10: Template Variable Replacement

*For any* template containing variables ${product_name}, ${metric_name}, ${old_value}, ${new_value}, ${change_value}, ${change_percent}, ${unit}, ${timestamp}, the rendered output SHALL contain the actual values with no unreplaced variables.

**Validates: Requirements 5.2**

### Property 11: Template Validation

*For any* template with invalid syntax (unclosed braces, unknown variables), the validation SHALL return an error and the configuration SHALL NOT be saved.

**Validates: Requirements 5.4**

### Property 12: Cooldown Enforcement

*For any* notification config with cooldown_minutes > 0, if a notification was sent for the same metric within the last cooldown_minutes, the new notification SHALL be suppressed.

**Validates: Requirements 6.2**

### Property 13: Suppressed Notification Logging

*For any* notification suppressed due to cooldown, the system SHALL NOT create a NotificationRecord with status "failed", but MAY log the suppression event.

**Validates: Requirements 6.3**

## Error Handling

### Retryable Errors
- Network timeout
- HTTP 5xx responses
- Connection refused
- DNS resolution failure

### Non-Retryable Errors
- HTTP 4xx responses (except 429 Too Many Requests)
- Invalid webhook URL format
- Invalid configuration JSON
- Missing required configuration fields

### Error Response Format
```go
type NotificationError struct {
    Code      string `json:"code"`
    Message   string `json:"message"`
    Retryable bool   `json:"retryable"`
}
```

## Testing Strategy

### Unit Tests
- TriggerConditionChecker: Test each trigger type with boundary values
- CooldownChecker: Test cooldown logic with various time scenarios
- TemplateRenderer: Test variable replacement and validation
- RetryWorker: Test exponential backoff calculation

### Property-Based Tests
- Use `gopter` library for Go property-based testing
- Minimum 100 iterations per property test
- Focus on:
  - Record creation invariants
  - Trigger condition evaluation
  - Statistics calculation accuracy
  - Template rendering completeness

### Integration Tests
- End-to-end notification flow with mock webhook server
- Retry mechanism with simulated failures
- Database operations with test database

## API Endpoints

### Notification Records
- `GET /api/notifications/:id/records` - 获取通知配置的发送记录
- `GET /api/notifications/:id/stats` - 获取通知配置的统计信息

### Enhanced Notification Config
- `PUT /api/notifications/:id` - 更新通知配置（包含新字段）
- `POST /api/notifications/test-template` - 测试模板渲染
