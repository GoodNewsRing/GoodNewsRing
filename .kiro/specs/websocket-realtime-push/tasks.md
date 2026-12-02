# Implementation Tasks

## Task 1: Backend - Message Protocol Foundation
- [x] 1.1 Create `internal/websocket/message_protocol.go` with Message struct and MessageType constants
- [x] 1.2 Implement message serialization/deserialization with JSON
- [x] 1.3 Add message ID generation using UUID
- [x] 1.4 Implement message compression for payloads > 1KB (gzip)
- [x] 1.5 Write unit tests for message protocol

**Requirements:** R4 (消息协议规范)

## Task 2: Backend - Enhanced Connection Manager
- [x] 2.1 Create `internal/websocket/connection.go` with Connection and ConnectionMetadata structs
- [x] 2.2 Create `internal/websocket/connection_manager.go` with enhanced ConnectionManager
- [x] 2.3 Implement connection ID generation and tracking
- [x] 2.4 Add connection limit per product (configurable, default 100)
- [x] 2.5 Implement connection statistics (total, active, per-product)
- [x] 2.6 Add connection_ack message on successful connection
- [x] 2.7 Write unit tests for connection manager

**Requirements:** R1 (WebSocket 连接管理增强)

## Task 3: Backend - Heartbeat Service
- [x] 3.1 Create `internal/websocket/heartbeat_service.go`
- [x] 3.2 Implement server-side ping sending (30s interval, configurable)
- [x] 3.3 Implement pong timeout detection (10s)
- [x] 3.4 Add missed ping counter and connection cleanup after 3 misses
- [x] 3.5 Write unit tests for heartbeat service

**Requirements:** R2 (心跳检测机制)


## Task 4: Backend - Subscription Manager
- [x] 4.1 Create `internal/websocket/subscription_manager.go`
- [x] 4.2 Implement subscription types: product, metric, screen_event
- [x] 4.3 Add subscribe/unsubscribe handlers
- [x] 4.4 Implement subscription_ack response
- [x] 4.5 Add automatic subscription cleanup on disconnect
- [x] 4.6 Write unit tests for subscription manager

**Requirements:** R5 (数据订阅机制)

## Task 5: Backend - Message Queue
- [x] 5.1 Create `internal/websocket/message_queue.go`
- [x] 5.2 Implement message buffering for disconnected clients (5 min TTL)
- [x] 5.3 Add configurable max queue size per connection (default 100)
- [x] 5.4 Implement message replay on reconnection
- [x] 5.5 Add queue cleanup for expired messages
- [x] 5.6 Write unit tests for message queue

**Requirements:** R6 (消息可靠性保证)

## Task 6: Backend - Rate Limiter
- [x] 6.1 Create `internal/websocket/rate_limiter.go`
- [x] 6.2 Implement IP-based connection rate limiting (10 conn/min)
- [x] 6.3 Add rate limit exceeded error response
- [x] 6.4 Write unit tests for rate limiter

**Requirements:** R10 (安全性增强)

## Task 7: Backend - WebSocket Handler Enhancement
- [x] 7.1 Update `internal/handlers/websocket_handler.go` to use new components
- [x] 7.2 Integrate enhanced ConnectionManager
- [x] 7.3 Add JWT token validation on connection
- [x] 7.4 Implement token_expired message and graceful close
- [x] 7.5 Add message throttling for high-frequency updates (10/s limit)
- [x] 7.6 Implement batched metric updates

**Requirements:** R7 (实时指标推送优化), R10 (安全性增强)


## Task 8: Backend - Stats Endpoint
- [x] 8.1 Create `internal/websocket/stats.go` with ConnectionStats struct
- [x] 8.2 Implement `/api/ws/stats` endpoint
- [x] 8.3 Add metrics: total_connections, connections_by_product, messages_per_minute, latency
- [x] 8.4 Implement error rate monitoring and warning logs (>10% in 5 min)

**Requirements:** R9 (连接状态监控)

## Task 9: Frontend - Message Protocol
- [x] 9.1 Create `src/utils/websocket/messageProtocol.ts` with TypeScript types
- [x] 9.2 Implement message parsing and validation
- [x] 9.3 Add message ID tracking for deduplication
- [x] 9.4 Write unit tests for message protocol

**Requirements:** R4 (消息协议规范)

## Task 10: Frontend - Reconnect Manager
- [x] 10.1 Create `src/utils/websocket/reconnectManager.ts`
- [x] 10.2 Implement exponential backoff (initial: 1s, max: 30s, multiplier: 2)
- [x] 10.3 Add configurable max retries
- [x] 10.4 Track reconnection attempts and next retry time
- [x] 10.5 Implement manual disconnect detection (no auto-reconnect)
- [x] 10.6 Write unit tests with property-based testing (fast-check)

**Requirements:** R3 (断线重连策略)

## Task 11: Frontend - useWebSocket Hook
- [x] 11.1 Create `src/hooks/useWebSocket.ts`
- [x] 11.2 Implement connection state management (connecting/connected/disconnected/reconnecting)
- [x] 11.3 Integrate reconnect manager
- [x] 11.4 Add client-side heartbeat (25s interval)
- [x] 11.5 Implement subscription management (subscribe/unsubscribe)
- [x] 11.6 Add automatic re-subscription on reconnect
- [x] 11.7 Implement message acknowledgment for critical messages
- [x] 11.8 Write unit tests for hook

**Requirements:** R2 (心跳检测机制), R3 (断线重连策略), R5 (数据订阅机制)


## Task 12: Frontend - Connection Status Indicator
- [x] 12.1 Create `src/components/ConnectionStatusIndicator.tsx`
- [x] 12.2 Display connection status (connected/connecting/disconnected)
- [x] 12.3 Show reconnection attempt count and next retry time
- [x] 12.4 Add manual reconnect button
- [x] 12.5 Style with theme support

**Requirements:** R3 (断线重连策略)

## Task 13: Frontend - WebSocket Context
- [x] 13.1 Create `src/contexts/WebSocketContext.tsx`
- [x] 13.2 Implement WebSocketProvider component
- [x] 13.3 Expose connection status, subscribe/unsubscribe, lastMessage
- [x] 13.4 Add useWebSocketContext hook

**Requirements:** R1 (WebSocket 连接管理增强)

## Task 14: Frontend - ProductDashboard Integration
- [x] 14.1 Update `ProductDashboard.tsx` to use useWebSocket hook
- [x] 14.2 Replace existing WebSocket code with new implementation
- [x] 14.3 Integrate ConnectionStatusIndicator component
- [x] 14.4 Update metric update handling with visual effects
- [x] 14.5 Update screen event handling with priority support
- [x] 14.6 Add client-side metrics reporting

**Requirements:** R7 (实时指标推送优化), R8 (大屏事件实时推送), R9 (连接状态监控)

## Task 15: Integration Testing
- [x] 15.1 Write integration tests for WebSocket connection flow
- [x] 15.2 Test heartbeat and timeout scenarios
- [x] 15.3 Test reconnection with message replay
- [x] 15.4 Test subscription and message delivery
- [x] 15.5 Test rate limiting and error handling

**Requirements:** All

## Task 16: Documentation and Cleanup
- [x] 16.1 Update API documentation with new WebSocket protocol
- [x] 16.2 Add configuration documentation
- [x] 16.3 Remove deprecated code
- [x] 16.4 Update README with WebSocket usage examples

**Requirements:** All
