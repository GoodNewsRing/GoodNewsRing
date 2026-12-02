# Technical Design Document

## Introduction

本设计文档描述 WebSocket 实时数据推送功能的技术架构和实现方案。基于现有的 WebSocket 基础实现，增强连接管理、消息协议、断线重连、数据订阅等核心能力，提升大屏监控的实时性和可靠性。

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend (React)                          │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │ WebSocketClient │  │ ReconnectManager│  │ SubscriptionMgr │  │
│  │   (Hook)        │◄─┤                 │◄─┤                 │  │
│  └────────┬────────┘  └─────────────────┘  └─────────────────┘  │
│           │                                                      │
│  ┌────────▼────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │ MessageHandler  │  │ HeartbeatClient │  │ ConnectionState │  │
│  │                 │  │                 │  │   Indicator     │  │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                              │ WSS
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                        Backend (Go/Gin)                          │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │ WebSocketHandler│  │ConnectionManager│  │SubscriptionMgr  │  │
│  │   (Enhanced)    │◄─┤   (Enhanced)    │◄─┤                 │  │
│  └────────┬────────┘  └─────────────────┘  └─────────────────┘  │
│           │                                                      │
│  ┌────────▼────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │ MessageProtocol │  │ HeartbeatService│  │  MessageQueue   │  │
│  │                 │  │                 │  │                 │  │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

## Components and Interfaces


### 1. Backend Components

#### 1.1 Enhanced ConnectionManager

```go
// internal/websocket/connection_manager.go

type ConnectionMetadata struct {
    ConnectionID   string    `json:"connection_id"`
    UserID         uint      `json:"user_id"`
    ProductID      uint      `json:"product_id"`
    ConnectedAt    time.Time `json:"connected_at"`
    LastPingAt     time.Time `json:"last_ping_at"`
    MissedPings    int       `json:"missed_pings"`
    Subscriptions  []string  `json:"subscriptions"`
}

type ConnectionManager struct {
    connections    map[string]*Connection           // connectionID -> Connection
    productConns   map[uint]map[string]bool         // productID -> connectionIDs
    userConns      map[uint]map[string]bool         // userID -> connectionIDs
    maxConnsPerProduct int
    mutex          sync.RWMutex
}

type Connection struct {
    ID       string
    Conn     *websocket.Conn
    Metadata ConnectionMetadata
    SendChan chan []byte
    Done     chan struct{}
}

// Interface methods
func (cm *ConnectionManager) AddConnection(conn *websocket.Conn, userID, productID uint) (*Connection, error)
func (cm *ConnectionManager) RemoveConnection(connectionID string)
func (cm *ConnectionManager) GetConnection(connectionID string) *Connection
func (cm *ConnectionManager) GetProductConnections(productID uint) []*Connection
func (cm *ConnectionManager) GetStats() ConnectionStats
func (cm *ConnectionManager) BroadcastToProduct(productID uint, message *Message)
```

#### 1.2 HeartbeatService

```go
// internal/websocket/heartbeat_service.go

type HeartbeatConfig struct {
    PingInterval    time.Duration  // default: 30s
    PongTimeout     time.Duration  // default: 10s
    MaxMissedPings  int            // default: 3
}

type HeartbeatService struct {
    connManager *ConnectionManager
    config      HeartbeatConfig
}

func (hs *HeartbeatService) Start()
func (hs *HeartbeatService) Stop()
func (hs *HeartbeatService) CheckConnection(conn *Connection) bool
```

#### 1.3 SubscriptionManager

```go
// internal/websocket/subscription_manager.go

type SubscriptionType string

const (
    SubTypeProduct     SubscriptionType = "product"
    SubTypeMetric      SubscriptionType = "metric"
    SubTypeScreenEvent SubscriptionType = "screen_event"
)

type Subscription struct {
    ID           string           `json:"subscription_id"`
    ConnectionID string           `json:"connection_id"`
    Type         SubscriptionType `json:"type"`
    TargetID     uint             `json:"target_id"`
    CreatedAt    time.Time        `json:"created_at"`
}

type SubscriptionManager struct {
    subscriptions map[string]*Subscription  // subscriptionID -> Subscription
    connSubs      map[string][]string       // connectionID -> subscriptionIDs
    targetSubs    map[string][]string       // "type:targetID" -> subscriptionIDs
    mutex         sync.RWMutex
}

func (sm *SubscriptionManager) Subscribe(connID string, subType SubscriptionType, targetID uint) (*Subscription, error)
func (sm *SubscriptionManager) Unsubscribe(subscriptionID string) error
func (sm *SubscriptionManager) GetSubscribers(subType SubscriptionType, targetID uint) []string
func (sm *SubscriptionManager) CleanupConnection(connectionID string)
```

#### 1.4 MessageQueue

```go
// internal/websocket/message_queue.go

type MessageQueueConfig struct {
    MaxQueueSize    int           // default: 100
    BufferDuration  time.Duration // default: 5 minutes
}

type QueuedMessage struct {
    Message   *Message
    QueuedAt  time.Time
    Attempts  int
}

type MessageQueue struct {
    queues map[string][]*QueuedMessage  // connectionID -> messages
    config MessageQueueConfig
    mutex  sync.RWMutex
}

func (mq *MessageQueue) Enqueue(connectionID string, message *Message) error
func (mq *MessageQueue) Dequeue(connectionID string) []*QueuedMessage
func (mq *MessageQueue) GetPendingCount(connectionID string) int
func (mq *MessageQueue) Cleanup()
```


### 2. Frontend Components

#### 2.1 useWebSocket Hook

```typescript
// src/hooks/useWebSocket.ts

interface WebSocketConfig {
  url: string;
  token: string;
  productId: number;
  onMessage?: (message: WebSocketMessage) => void;
  onConnectionChange?: (status: ConnectionStatus) => void;
  reconnectConfig?: ReconnectConfig;
}

interface ReconnectConfig {
  initialDelay: number;      // default: 1000ms
  maxDelay: number;          // default: 30000ms
  multiplier: number;        // default: 2
  maxRetries?: number;       // default: unlimited
}

type ConnectionStatus = 'connecting' | 'connected' | 'disconnected' | 'reconnecting';

interface UseWebSocketReturn {
  status: ConnectionStatus;
  connectionId: string | null;
  reconnectAttempt: number;
  nextRetryIn: number | null;
  send: (message: WebSocketMessage) => void;
  subscribe: (type: SubscriptionType, targetId: number) => void;
  unsubscribe: (subscriptionId: string) => void;
  disconnect: () => void;
  reconnect: () => void;
}

function useWebSocket(config: WebSocketConfig): UseWebSocketReturn
```

#### 2.2 ConnectionStatusIndicator Component

```typescript
// src/components/ConnectionStatusIndicator.tsx

interface ConnectionStatusIndicatorProps {
  status: ConnectionStatus;
  reconnectAttempt?: number;
  nextRetryIn?: number | null;
  onReconnect?: () => void;
}

function ConnectionStatusIndicator(props: ConnectionStatusIndicatorProps): JSX.Element
```

#### 2.3 WebSocketProvider Context

```typescript
// src/contexts/WebSocketContext.tsx

interface WebSocketContextValue {
  status: ConnectionStatus;
  connectionId: string | null;
  subscribe: (type: SubscriptionType, targetId: number) => Promise<string>;
  unsubscribe: (subscriptionId: string) => void;
  lastMessage: WebSocketMessage | null;
}

const WebSocketContext = React.createContext<WebSocketContextValue | null>(null);

function WebSocketProvider({ children, productId }: { children: React.ReactNode; productId: number }): JSX.Element
function useWebSocketContext(): WebSocketContextValue
```

## Data Models


### Message Protocol

```typescript
// Shared message structure (TypeScript)
interface WebSocketMessage {
  type: MessageType;
  payload: any;
  timestamp: string;        // ISO 8601 format
  message_id: string;       // UUID
  correlation_id?: string;  // For request-response patterns
}

type MessageType = 
  | 'connection_ack'      // Server -> Client: Connection established
  | 'heartbeat_ping'      // Server -> Client: Ping request
  | 'heartbeat_pong'      // Client -> Server: Pong response
  | 'subscribe'           // Client -> Server: Subscribe request
  | 'subscription_ack'    // Server -> Client: Subscription confirmed
  | 'unsubscribe'         // Client -> Server: Unsubscribe request
  | 'metric_update'       // Server -> Client: Metric value changed
  | 'screen_event'        // Server -> Client: New screen event
  | 'message_ack'         // Client -> Server: Message received
  | 'error'               // Server -> Client: Error occurred
  | 'token_expired';      // Server -> Client: JWT token expired

// Go equivalent
type Message struct {
    Type          string                 `json:"type"`
    Payload       map[string]interface{} `json:"payload"`
    Timestamp     time.Time              `json:"timestamp"`
    MessageID     string                 `json:"message_id"`
    CorrelationID string                 `json:"correlation_id,omitempty"`
}
```

### Message Payloads

```typescript
// connection_ack payload
interface ConnectionAckPayload {
  connection_id: string;
  server_time: string;
  config: {
    heartbeat_interval: number;
    max_subscriptions: number;
  };
}

// metric_update payload
interface MetricUpdatePayload {
  metric_id: number;
  metric_name: string;
  old_value: number;
  new_value: number;
  change: number;
  change_percent: number;
  product_id: number;
}

// screen_event payload
interface ScreenEventPayload {
  event_id: number;
  event_type: string;
  title: string;
  content: string;
  audio_config?: {
    type: 'speech' | 'audio_file';
    text?: string;
    voice_type?: string;
    file_url?: string;
  };
  priority: 'normal' | 'important' | 'critical';
  created_at: string;
}

// subscribe payload
interface SubscribePayload {
  subscription_type: 'product' | 'metric' | 'screen_event';
  target_id: number;
}

// subscription_ack payload
interface SubscriptionAckPayload {
  subscription_id: string;
  subscription_type: string;
  target_id: number;
}

// error payload
interface ErrorPayload {
  code: string;
  message: string;
  details?: any;
}
```

### Connection Statistics Model

```go
// ConnectionStats for monitoring endpoint
type ConnectionStats struct {
    TotalConnections      int            `json:"total_connections"`
    ActiveConnections     int            `json:"active_connections"`
    ConnectionsByProduct  map[uint]int   `json:"connections_by_product"`
    MessagesSentPerMin    int            `json:"messages_sent_per_minute"`
    MessagesReceivedPerMin int           `json:"messages_received_per_minute"`
    AverageLatencyMs      float64        `json:"average_latency_ms"`
    ErrorRate             float64        `json:"error_rate"`
}
```

## Correctness Properties


### Property 1: Connection ID Uniqueness
每个 WebSocket 连接必须有唯一的 connection_id，不同连接的 ID 不能重复。

### Property 2: Connection Limit Enforcement
当产品连接数达到上限时，新连接请求必须被拒绝并返回适当的错误消息。

### Property 3: Heartbeat Timeout Detection
如果客户端连续 N 次未响应心跳 ping，连接必须被关闭并清理资源。

### Property 4: Exponential Backoff Correctness
重连延迟必须按指数增长：delay = min(initialDelay * multiplier^attempt, maxDelay)。

### Property 5: Subscription Cleanup on Disconnect
当连接断开时，该连接的所有订阅必须被自动清理。

### Property 6: Message Ordering Guarantee
同一连接的消息必须按发送顺序到达，缓冲消息在重连后必须按原始顺序重放。

### Property 7: Message Deduplication
客户端必须能够通过 message_id 识别并忽略重复消息。

### Property 8: Token Validation
无效或过期的 JWT token 必须导致连接被拒绝或关闭。

### Property 9: Rate Limiting
同一 IP 的连接尝试必须受到速率限制，超过限制的请求必须被拒绝。

### Property 10: Message Queue Bounds
每个连接的消息队列大小不能超过配置的最大值，超出时旧消息应被丢弃。

## Error Handling


### Error Codes

| Code | Description | Client Action |
|------|-------------|---------------|
| `E001` | Invalid token | Redirect to login |
| `E002` | Token expired | Refresh token and reconnect |
| `E003` | Connection limit exceeded | Show error, retry later |
| `E004` | Product not found | Show error |
| `E005` | Subscription failed | Retry or show error |
| `E006` | Permission denied | Show error |
| `E007` | Rate limit exceeded | Wait and retry |
| `E008` | Invalid message format | Log and ignore |
| `E009` | Internal server error | Reconnect |

### Error Response Format

```json
{
  "type": "error",
  "payload": {
    "code": "E002",
    "message": "Token has expired",
    "details": {
      "expired_at": "2024-01-15T10:30:00Z"
    }
  },
  "timestamp": "2024-01-15T10:35:00Z",
  "message_id": "uuid-here"
}
```

### Graceful Degradation

1. **连接失败**: 前端显示离线状态，使用轮询作为降级方案
2. **心跳超时**: 自动触发重连，保持 UI 响应
3. **消息丢失**: 重连后请求缺失的消息
4. **服务端过载**: 客户端实现退避策略，减少请求频率

## Testing Strategy


### Unit Tests

#### Backend (Go)
- `connection_manager_test.go`: 连接添加/移除、并发安全、连接限制
- `heartbeat_service_test.go`: 心跳发送、超时检测、连接清理
- `subscription_manager_test.go`: 订阅/取消订阅、权限验证、清理
- `message_queue_test.go`: 入队/出队、队列限制、过期清理
- `message_protocol_test.go`: 消息序列化/反序列化、压缩

#### Frontend (TypeScript)
- `useWebSocket.test.ts`: Hook 状态管理、消息处理
- `reconnectManager.test.ts`: 指数退避、重试逻辑
- `messageHandler.test.ts`: 消息解析、去重

### Integration Tests

- WebSocket 连接建立和认证流程
- 心跳检测和超时断开
- 订阅和消息推送
- 断线重连和消息恢复

### Property-Based Tests (fast-check)

```typescript
// 指数退避属性测试
fc.assert(
  fc.property(
    fc.integer({ min: 0, max: 20 }),
    fc.integer({ min: 100, max: 5000 }),
    fc.integer({ min: 10000, max: 60000 }),
    fc.integer({ min: 1, max: 3 }),
    (attempt, initialDelay, maxDelay, multiplier) => {
      const delay = calculateBackoffDelay(attempt, { initialDelay, maxDelay, multiplier });
      const expected = Math.min(initialDelay * Math.pow(multiplier, attempt), maxDelay);
      return delay === expected && delay >= initialDelay && delay <= maxDelay;
    }
  )
);

// 消息 ID 唯一性测试
fc.assert(
  fc.property(
    fc.integer({ min: 1, max: 1000 }),
    (count) => {
      const ids = Array.from({ length: count }, () => generateMessageId());
      const uniqueIds = new Set(ids);
      return uniqueIds.size === count;
    }
  )
);
```

### Load Tests

- 并发连接测试 (100+ 连接)
- 消息吞吐量测试
- 长时间运行稳定性测试

## File Structure


### Backend Files

```
GoodNewsRingApiServer/
├── internal/
│   ├── websocket/
│   │   ├── connection.go           # Connection struct and methods
│   │   ├── connection_manager.go   # Enhanced connection manager
│   │   ├── heartbeat_service.go    # Heartbeat detection service
│   │   ├── subscription_manager.go # Subscription management
│   │   ├── message_queue.go        # Message buffering
│   │   ├── message_protocol.go     # Message types and serialization
│   │   ├── rate_limiter.go         # Connection rate limiting
│   │   └── stats.go                # Connection statistics
│   ├── handlers/
│   │   └── websocket_handler.go    # Enhanced (existing file)
│   └── middleware/
│       └── ws_auth.go              # WebSocket JWT authentication
```

### Frontend Files

```
GoodNewsRingWebPage/
├── src/
│   ├── hooks/
│   │   ├── useWebSocket.ts         # Main WebSocket hook
│   │   └── useWebSocket.test.ts    # Hook tests
│   ├── contexts/
│   │   └── WebSocketContext.tsx    # WebSocket context provider
│   ├── components/
│   │   └── ConnectionStatusIndicator.tsx  # Status UI component
│   ├── utils/
│   │   ├── websocket/
│   │   │   ├── messageProtocol.ts  # Message types and helpers
│   │   │   ├── reconnectManager.ts # Reconnection logic
│   │   │   └── messageHandler.ts   # Message processing
│   │   └── websocket.test.ts       # WebSocket utility tests
│   └── pages/
│       └── ProductDashboard.tsx    # Updated to use new WebSocket
```

## Migration Strategy

### Phase 1: Backend Enhancement
1. 创建新的 websocket 包，实现增强的连接管理
2. 保持现有 API 兼容，逐步迁移
3. 添加新的消息协议支持

### Phase 2: Frontend Refactoring
1. 实现 useWebSocket hook
2. 创建 WebSocketContext
3. 更新 ProductDashboard 使用新实现

### Phase 3: Feature Completion
1. 实现订阅机制
2. 添加消息队列和重放
3. 完善监控和统计

### Backward Compatibility
- 新旧消息格式并存，服务端同时支持
- 前端检测服务端版本，自动适配
- 渐进式迁移，不影响现有功能
