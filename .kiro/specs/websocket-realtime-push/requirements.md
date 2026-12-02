# Requirements Document

## Introduction

本功能旨在增强捷音坊（GoodNewsRing）大屏监控系统的实时数据推送能力。通过优化 WebSocket 通信机制，实现更可靠、更高效的实时数据同步，提升大屏监控的实时性和用户体验。当前系统已有基础的 WebSocket 实现，本次升级将增强连接管理、消息协议、断线重连、数据订阅等核心能力。

## Glossary

- **WebSocket_Service**: 后端 WebSocket 服务，负责管理连接和消息推送
- **WebSocket_Client**: 前端 WebSocket 客户端，负责建立连接和接收消息
- **Connection_Manager**: 连接管理器，管理所有 WebSocket 连接的生命周期
- **Message_Protocol**: 消息协议，定义客户端和服务端之间的通信格式
- **Heartbeat_Service**: 心跳服务，负责检测连接活性
- **Reconnection_Strategy**: 重连策略，定义断线后的重连机制
- **Subscription_Manager**: 订阅管理器，管理客户端的数据订阅
- **Message_Queue**: 消息队列，缓存待发送的消息

## Requirements

### Requirement 1: WebSocket 连接管理增强

**User Story:** As a 用户, I want WebSocket 连接更加稳定可靠, so that 我可以持续接收实时数据更新而不会频繁断线。

#### Acceptance Criteria

1. WHEN a client connects to WebSocket, THE Connection_Manager SHALL assign a unique connection ID and track connection metadata (user_id, product_id, connected_at)
2. THE WebSocket_Service SHALL support connection pooling with configurable max connections per product (default 100)
3. WHEN connection count exceeds the limit, THE WebSocket_Service SHALL reject new connections with appropriate error message
4. THE Connection_Manager SHALL maintain connection statistics including total_connections, active_connections, and connections_per_product
5. WHEN a connection is established, THE WebSocket_Service SHALL send a connection_ack message with connection_id and server_time

### Requirement 2: 心跳检测机制

**User Story:** As a 系统管理员, I want 自动检测和清理无效连接, so that 服务器资源不会被僵尸连接占用。

#### Acceptance Criteria

1. THE Heartbeat_Service SHALL send ping messages to clients every 30 seconds (configurable)
2. WHEN a client receives a ping, THE WebSocket_Client SHALL respond with a pong message within 10 seconds
3. IF a client fails to respond to 3 consecutive pings, THEN THE Connection_Manager SHALL close the connection and clean up resources
4. THE WebSocket_Client SHALL send client-side heartbeat every 25 seconds to detect connection issues proactively
5. WHEN heartbeat fails, THE WebSocket_Client SHALL trigger reconnection immediately

### Requirement 3: 断线重连策略

**User Story:** As a 用户, I want 断线后自动重连, so that 我不需要手动刷新页面来恢复实时数据。

#### Acceptance Criteria

1. WHEN WebSocket connection is lost, THE Reconnection_Strategy SHALL attempt to reconnect using exponential backoff (initial: 1s, max: 30s, multiplier: 2)
2. THE WebSocket_Client SHALL display connection status indicator (connected/connecting/disconnected) in the UI
3. WHEN reconnecting, THE WebSocket_Client SHALL show reconnection attempt count and next retry time
4. THE Reconnection_Strategy SHALL support configurable max_retries (default: unlimited) and max_backoff_time (default: 30s)
5. WHEN reconnection succeeds, THE WebSocket_Client SHALL re-subscribe to all previous subscriptions automatically
6. IF user manually disconnects, THEN THE Reconnection_Strategy SHALL NOT attempt automatic reconnection

### Requirement 4: 消息协议规范

**User Story:** As a 开发者, I want 统一的消息协议, so that 前后端通信更加规范和可扩展。

#### Acceptance Criteria

1. THE Message_Protocol SHALL define standard message structure: { type, payload, timestamp, message_id, correlation_id }
2. THE Message_Protocol SHALL support message types: metric_update, screen_event, system_notification, heartbeat, subscription_ack, error
3. WHEN sending messages, THE WebSocket_Service SHALL include message_id for tracking and deduplication
4. THE WebSocket_Client SHALL acknowledge received messages for critical message types (metric_update, screen_event)
5. THE Message_Protocol SHALL support message compression for payloads larger than 1KB using gzip
6. IF message parsing fails, THEN THE receiver SHALL send an error message with details

### Requirement 5: 数据订阅机制

**User Story:** As a 用户, I want 订阅特定产品或指标的更新, so that 我只接收关心的数据，减少不必要的网络流量。

#### Acceptance Criteria

1. THE Subscription_Manager SHALL support subscribing to: product updates, specific metric updates, screen events
2. WHEN a client subscribes, THE Subscription_Manager SHALL validate subscription permissions based on user access
3. THE WebSocket_Client SHALL send subscription request after connection is established
4. WHEN subscription is successful, THE Subscription_Manager SHALL send subscription_ack with subscription_id
5. THE Subscription_Manager SHALL support unsubscribe operation to stop receiving specific updates
6. WHEN a client disconnects, THE Subscription_Manager SHALL clean up all subscriptions for that connection

### Requirement 6: 消息可靠性保证

**User Story:** As a 用户, I want 确保不会错过重要的指标更新, so that 大屏监控数据始终准确。

#### Acceptance Criteria

1. THE Message_Queue SHALL buffer messages for disconnected clients for up to 5 minutes (configurable)
2. WHEN a client reconnects, THE WebSocket_Service SHALL deliver buffered messages in order
3. THE WebSocket_Client SHALL track last_received_message_id and request missed messages on reconnection
4. THE WebSocket_Service SHALL support message replay from a specific message_id
5. IF message delivery fails after 3 retries, THEN THE WebSocket_Service SHALL log the failure and discard the message
6. THE Message_Queue SHALL have configurable max_queue_size per connection (default: 100 messages)

### Requirement 7: 实时指标推送优化

**User Story:** As a 用户, I want 指标更新能够即时显示在大屏上, so that 我可以第一时间看到数据变化。

#### Acceptance Criteria

1. WHEN a metric value changes, THE WebSocket_Service SHALL push update within 100ms
2. THE metric_update message SHALL include: metric_id, metric_name, old_value, new_value, change, change_percent, timestamp
3. WHEN multiple metrics update simultaneously, THE WebSocket_Service SHALL batch updates into a single message
4. THE WebSocket_Client SHALL update UI immediately upon receiving metric_update without waiting for next render cycle
5. THE WebSocket_Client SHALL apply visual effects (highlight, animation) when metric values change
6. IF metric update rate exceeds 10 updates/second for same metric, THEN THE WebSocket_Service SHALL throttle to prevent flooding

### Requirement 8: 大屏事件实时推送

**User Story:** As a 用户, I want 大屏事件能够实时显示, so that 我可以及时了解产品动态。

#### Acceptance Criteria

1. WHEN a screen event is created, THE WebSocket_Service SHALL push event to all subscribed clients immediately
2. THE screen_event message SHALL include: event_id, event_type, title, content, audio_config, created_at
3. WHEN receiving screen_event, THE WebSocket_Client SHALL add event to EventList component in real-time
4. THE WebSocket_Client SHALL trigger audio playback if audio_config is present and voice is enabled
5. THE WebSocket_Service SHALL support event priority levels (normal, important, critical) for different visual treatments

### Requirement 9: 连接状态监控

**User Story:** As a 系统管理员, I want 监控 WebSocket 连接状态, so that 我可以了解系统健康状况。

#### Acceptance Criteria

1. THE WebSocket_Service SHALL expose metrics endpoint: /api/ws/stats
2. THE stats endpoint SHALL return: total_connections, connections_by_product, messages_sent_per_minute, messages_received_per_minute, average_latency
3. THE WebSocket_Service SHALL log connection events: connect, disconnect, error, reconnect
4. WHEN connection error rate exceeds 10% in 5 minutes, THE WebSocket_Service SHALL emit warning log
5. THE WebSocket_Client SHALL report client-side metrics: connection_duration, messages_received, reconnection_count

### Requirement 10: 安全性增强

**User Story:** As a 系统管理员, I want WebSocket 连接安全可靠, so that 未授权用户无法接收敏感数据。

#### Acceptance Criteria

1. THE WebSocket_Service SHALL validate JWT token on connection establishment
2. WHEN token expires during active connection, THE WebSocket_Service SHALL send token_expired message and close connection gracefully
3. THE WebSocket_Client SHALL refresh token before expiration and re-authenticate if needed
4. THE WebSocket_Service SHALL validate user permission for each subscription request
5. THE WebSocket_Service SHALL rate limit connection attempts per IP (max 10 connections/minute)
6. THE WebSocket_Service SHALL support WSS (WebSocket Secure) in production environment

