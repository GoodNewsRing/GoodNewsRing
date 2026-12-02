# Research: MCP Skills 封装接口覆盖度评估

**Question:** 当前 MCP Plan 中的 13 个 Tool 是否已足够覆盖 API 的全部核心能力？哪些端点缺少封装，优先级如何？

**Context:** Plan `2026-05-19-goodnewsring-agent-skills-repo.md` 定义了 13 个 MCP Tool，映射约 17 个 API 端点。API Server 共有 132 个端点。需要评估缺口大小和优先级，决定是否需要补充 Tool。

**Deliverable:** 覆盖度矩阵 + 缺口分析 + 补充建议

**Scope:** Medium

---

## 1. 覆盖度总览

| 维度 | 数量 |
|------|------|
| API 总端点数 | 132 |
| MCP Plan 已覆盖端点 | ~17 |
| 覆盖率 | **12.9%** |
| MCP Tool 数量 | 13 |

**说明：** 12.9% 的覆盖率并不意味着 87% 缺失。132 个端点中包含大量重复模式（CRUD 的 Get/Update/Delete），以及 Admin 专用端点。对 Agent 而言，真正需要封装的是**Agent 常用操作**，而非全部端点。

---

## 2. 按模块逐项分析

### 2.1 产品模块 — 覆盖度: 中

| API 端点 | MCP Tool | 状态 |
|---------|---------|------|
| `GET /api/products` (列表) | `list_products` | ✅ 已覆盖 |
| `GET /api/products/:id` (详情) | `get_product` | ✅ 已覆盖 |
| `POST /api/products` (创建) | `create_product` | ✅ 已覆盖 |
| `PUT /api/products/:id` (更新) | — | ❌ 缺失 |
| `DELETE /api/products/:id` (删除) | — | ❌ 缺失 |
| `GET /api/products/:id/members` | — | ❌ 缺失 |
| `POST /api/products/:id/members` | — | ❌ 缺失 |
| `DELETE /api/products/:id/members/:member_id` | — | ❌ 缺失 |
| `GET /api/products/:id/webhook-url` | — | ❌ 缺失 |
| `GET /api/products/:id/dashboard-metrics` (公开大屏) | — | ❌ 缺失 |

**缺口评估：**
- `update_product` / `delete_product` — **中优先级**。Agent 可能需要修改产品名称/描述，或清理测试产品
- 成员管理 (add/remove member) — **低优先级**。属于后台管理操作，Agent 很少触发
- webhook-url — **低优先级**。Agent 不直接消费 webhook
- 公开大屏 — **低优先级**。只读展示，Agent 不需要

### 2.2 指标模块 — 覆盖度: 中高

| API 端点 | MCP Tool | 状态 |
|---------|---------|------|
| `GET /api/metrics/:metric_id` | `query_metrics` (metric_id 模式) | ✅ 已覆盖 |
| `GET /api/metrics/:metric_id/history` | `query_metrics` (include_history) | ✅ 已覆盖 |
| `GET /api/products/:id/metrics` | `query_metrics` (product_id 模式) | ✅ 已覆盖 |
| `POST /api/metrics/:metric_id/report` | `report_metric` | ✅ 已覆盖 |
| `POST /api/metrics/:metric_id/trigger-pull` | `trigger_pull` | ✅ 已覆盖 |
| `POST /api/products/:id/metrics` (创建) | — | ❌ 缺失 |
| `PUT /api/metrics/:metric_id` (更新) | — | ❌ 缺失 |
| `DELETE /api/metrics/:metric_id` (删除) | — | ❌ 缺失 |
| `PATCH /api/metrics/:metric_id/status` (启停) | — | ❌ 缺失 |
| `POST /api/metrics/:metric_id/sync-github` | — | ❌ 缺失 |
| `GET /api/products/:id/metrics/history` (批量历史) | — | ❌ 缺失 |

**缺口评估：**
- `create_metric` — **高优先级**。Agent 需要为新产品创建指标，这是核心工作流
- `update_metric` / `toggle_metric_status` — **中优先级**。Agent 可能需要修改指标配置
- `sync_github` — **中优先级**。与 `fetch_github_repo` 相关，Agent 可能需要主动同步
- `delete_metric` — **低优先级**。破坏性操作，Agent 不常触发

### 2.3 通知模块 — 覆盖度: 中高

| API 端点 | MCP Tool | 状态 |
|---------|---------|------|
| `POST /api/products/:id/notifications` | `send_notification` | ✅ 已覆盖 |
| `GET /api/products/:id/notifications` | `list_notifications` | ✅ 已覆盖 |
| `POST /api/notifications/:id/test` | `test_notification` | ✅ 已覆盖 |
| `GET /api/notifications/:id` | — | ❌ 缺失 |
| `PUT /api/notifications/:id` (更新) | — | ❌ 缺失 |
| `DELETE /api/notifications/:id` (删除) | — | ❌ 缺失 |
| `POST /api/notifications/test-config` | — | ❌ 缺失 |
| `POST /api/notifications/test-template` | — | ❌ 缺失 |
| `GET /api/notifications/:id/records` | — | ❌ 缺失 |
| `GET /api/notifications/:id/stats` | — | ❌ 缺失 |
| `GET /api/notification-records/:id` | — | ❌ 缺失 |

**缺口评估：**
- `update_notification` / `delete_notification` — **中优先级**。Agent 可能需要调整通知配置
- 通知记录/统计 — **低优先级**。偏运维查看，Agent 不常用
- test-config / test-template — **低优先级**。调试工具，非核心

### 2.4 GitHub 模块 — 覆盖度: 中

| API 端点 | MCP Tool | 状态 |
|---------|---------|------|
| `POST /api/github/fetch` | `fetch_github_repo` | ✅ 已覆盖 |
| `GET /api/github/repos/by-name/:full_name/history` | `fetch_github_repo` (include_history) | ✅ 已覆盖 |
| `GET /api/github-api-tokens` | `list_github_tokens` | ✅ 已覆盖 |
| `POST /api/github/refresh` | — | ❌ 缺失 |
| `POST /api/github/batch-fetch` | — | ❌ 缺失 |
| `GET /api/github/repos/by-id/:repo_id/history` | — | ❌ 缺失 |
| `POST /api/github/trigger-update` | — | ❌ 缺失 |
| `POST /api/github-api-tokens` (创建) | — | ❌ 缺失 |
| `PUT /api/github-api-tokens/:id` (更新) | — | ❌ 缺失 |
| `DELETE /api/github-api-tokens/:id` (删除) | — | ❌ 缺失 |
| `POST /api/github-api-tokens/:id/test` | — | ❌ 缺失 |
| `GET /api/github-api-tokens/:id/logs` | — | ❌ 缺失 |
| `GET /api/github-api-tokens/active` | — | ❌ 缺失 |

**缺口评估：**
- `batch_fetch` / `refresh` — **中优先级**。Agent 批量监控多仓库时需要
- GitHub Token CRUD — **低优先级**。一次性配置，Agent 不常操作
- `trigger-update` — **低优先级**。与 `refresh` 功能重叠

### 2.5 大屏事件模块 — 覆盖度: 低

| API 端点 | MCP Tool | 状态 |
|---------|---------|------|
| `GET /api/screen-events/products/:id/recent` | `list_screen_events` | ✅ 已覆盖 |
| `GET /api/screen-events/products/:id/stats` | `get_event_stats` | ✅ 已覆盖 |
| `GET /api/screen-events/products/:id/unread` | — | ❌ 缺失 |
| `GET /api/screen-events/products/:id/range` | — | ❌ 缺失 |
| `GET /api/screen-events/products/:id/type/:event_type` | — | ❌ 缺失 |
| `PUT /api/screen-events/:event_id/read` | — | ❌ 缺失 |
| `PUT /api/screen-events/products/:id/read-all` | — | ❌ 缺失 |
| `DELETE /api/screen-events/:id` | — | ❌ 缺失 |
| `GET /api/screen-events/:event_id` | — | ❌ 缺失 |
| `GET /api/screen-events/metrics/:metric_id` | — | ❌ 缺失 |
| `POST /api/screen-events/products/:id/test` | — | ❌ 缺失 |

**缺口评估：**
- 所有缺失项均为**低优先级**。大屏事件是展示层功能，Agent 主要消费 recent/stats 两类数据

### 2.6 完全未覆盖的模块

| 模块 | 端点数 | 优先级 | 理由 |
|------|--------|--------|------|
| **API Token 管理** | 7 | 🔴 高 | Agent 自身用 API Token 认证，需要管理自己的 Token 生命周期 |
| **用户模块** | 2 | 🟡 中 | 获取当前用户信息（确认身份、权限） |
| **Dashboard** | 1 | 🟢 低 | 汇总统计，Agent 可从其他 Tool 组合获取 |
| **消息模块** | 6 | 🟢 低 | 站内信功能，Agent 不消费 |
| **Pinned Products** | 5 | 🟢 低 | UI 个性化功能，Agent 不需要 |
| **邀请模块** | 6 | 🟢 低 | 协作功能，Agent 不触发 |
| **产品大屏设置** | 5 | 🟢 低 | UI 偏好，Agent 不消费 |
| **安全验证** | 1 | 🟢 低 | 内部工具 |
| **Scraper 调试** | 1 | 🟢 低 | 开发调试工具 |
| **Admin** | 16 | 🟢 低 | 管理后台，Agent 不应触碰 |
| **WebSocket** | 4 | 🟢 低 | 实时推送，MCP stdio 模式不适用 |
| **Setup** | 3 | 🟢 低 | 初始化流程，一次性 |

---

## 3. 高优先级缺口分析

### 缺口 1: API Token 管理 — 🔴 Critical

**现状：** MCP Server 使用 API Token 认证，但 Agent 无法通过 Tool 管理这些 Token。

**缺失端点：**
- `GET /api/api-tokens` — 查看已有 Token
- `POST /api/api-tokens/user` — 创建 user 级 Token
- `POST /api/api-tokens/product/:product_id` — 创建 product 级 Token
- `POST /api/api-tokens/metric/:metric_id` — 创建 metric 级 Token
- `POST /api/api-tokens/:token_id/renew` — 续期 Token
- `POST /api/api-tokens/:token_id/deactivate` — 停用 Token
- `DELETE /api/api-tokens/:token_id` — 删除 Token

**影响：**
- Agent 无法为不同操作创建不同 scope 的 Token（最小权限原则）
- Token 过期后无法自动续期
- 无法清理泄露的 Token

**建议新增 Tool：**
- `list_api_tokens` — 列出当前用户的 API Token
- `create_api_token` — 创建新 API Token（支持 user/product/metric 三种 scope）
- `manage_api_token` — 续期/停用/删除 Token

### 缺口 2: 指标创建 — 🔴 Critical

**现状：** Agent 可以查询和上报指标，但无法创建新指标。

**缺失端点：**
- `POST /api/products/:id/metrics` — 创建指标

**影响：**
- Agent 无法完成"创建产品 → 创建指标 → 配置通知"的完整工作流
- 这是 Agent 最常执行的操作链之一

**建议新增 Tool：**
- `create_metric` — 在指定产品下创建新指标

### 缺口 3: 告警配置 — 🟡 Medium

**现状：** Agent 可以发送通知，但无法配置自动告警规则。

**缺失端点：**
- `POST /api/metrics/:metric_id/alerts` — 创建告警规则
- `GET /api/metrics/:metric_id/alerts` — 查看告警规则
- `PUT /api/alerts/:alert_id` — 修改告警规则
- `DELETE /api/alerts/:alert_id` — 删除告警规则
- `PATCH /api/alerts/:alert_id/status` — 启停告警
- `POST /api/alerts/:alert_id/test` — 测试告警

**影响：**
- Agent 只能手动发通知，无法设置"指标超过阈值自动通知"的规则
- 这是用户期望 Agent 帮忙设置的常见场景

**建议新增 Tool：**
- `list_alerts` — 列出指标的告警规则
- `create_alert` — 创建告警规则
- `manage_alert` — 修改/删除/启停/测试告警

### 缺口 4: 用户身份确认 — 🟡 Medium

**现状：** Agent 无法确认当前操作者是谁、有什么权限。

**缺失端点：**
- `GET /api/user` — 获取当前用户信息

**影响：**
- Agent 在多用户环境下可能混淆身份
- 无法判断当前用户是否为管理员

**建议新增 Tool：**
- `get_current_user` — 获取当前认证用户的身份和权限信息

### 缺口 5: 指标更新/启停 — 🟡 Medium

**现状：** Agent 无法修改已有指标配置。

**缺失端点：**
- `PUT /api/metrics/:metric_id` — 更新指标
- `PATCH /api/metrics/:metric_id/status` — 启停指标

**影响：**
- Agent 创建指标后无法调整配置
- 无法临时停用有问题的指标

**建议新增 Tool：**
- `update_metric` — 更新指标配置
- `toggle_metric_status` — 启停指标

### 缺口 6: 通知配置管理 — 🟡 Medium

**现状：** Agent 可以发送和测试通知，但无法修改已有通知配置。

**缺失端点：**
- `GET /api/notifications/:id` — 查看通知详情
- `PUT /api/notifications/:id` — 更新通知配置
- `DELETE /api/notifications/:id` — 删除通知

**影响：**
- Agent 创建通知后无法调整配置
- 错误的通知配置无法清理

**建议新增 Tool：**
- `get_notification` — 查看通知配置详情
- `update_notification` — 更新通知配置
- `delete_notification` — 删除通知配置

---

## 4. 补充建议：新增 Tool 清单

按优先级排序，建议在 Plan 中新增以下 Tool：

### 第一优先级（Agent 核心工作流断链）

| # | Tool 名称 | 映射端点 | 理由 |
|---|----------|---------|------|
| 14 | `create_metric` | `POST /api/products/:id/metrics` | 补全"创建产品→创建指标→配置通知"工作流 |
| 15 | `list_api_tokens` | `GET /api/api-tokens` | Agent 需要查看可用的 API Token |
| 16 | `create_api_token` | `POST /api/api-tokens/user`, `product/:id`, `metric/:id` | Agent 需要创建 scoped Token |
| 17 | `manage_api_token` | `POST renew/deactivate`, `DELETE` | Agent 需要管理 Token 生命周期 |

### 第二优先级（Agent 常见配置操作）

| # | Tool 名称 | 映射端点 | 理由 |
|---|----------|---------|------|
| 18 | `list_alerts` | `GET /api/metrics/:id/alerts` | 查看告警规则 |
| 19 | `create_alert` | `POST /api/metrics/:id/alerts` | 创建自动告警规则 |
| 20 | `manage_alert` | `PUT/PATCH/DELETE/POST test` | 管理告警生命周期 |
| 21 | `get_current_user` | `GET /api/user` | 确认身份和权限 |
| 22 | `update_metric` | `PUT /api/metrics/:id` | 修改指标配置 |
| 23 | `toggle_metric_status` | `PATCH /api/metrics/:id/status` | 启停指标 |
| 24 | `update_product` | `PUT /api/products/:id` | 修改产品配置 |
| 25 | `delete_product` | `DELETE /api/products/:id` | 清理产品 |

### 第三优先级（增强能力，可后续补充）

| # | Tool 名称 | 映射端点 | 理由 |
|---|----------|---------|------|
| 26 | `update_notification` | `PUT /api/notifications/:id` | 修改通知配置 |
| 27 | `delete_notification` | `DELETE /api/notifications/:id` | 清理通知 |
| 28 | `batch_fetch_github` | `POST /api/github/batch-fetch` | 批量监控多仓库 |
| 29 | `refresh_github_repo` | `POST /api/github/refresh` | 刷新仓库数据 |
| 30 | `get_notification_record` | `GET /api/notification-records/:id` | 查看通知投递记录 |
| 31 | `sync_github_metric` | `POST /api/metrics/:id/sync-github` | 同步 GitHub 指标 |

---

## 5. 现有 Tool 设计问题

### 5.1 `send_notification` 参数设计不当

**现状：** `send_notification` 要求 `channel_type` + `title` + `content` 参数，直接映射到 `POST /api/products/:id/notifications`。

**问题：** 这个端点的实际语义是**创建通知配置**（配置一个通知渠道），而不是**立即发送一条通知**。端点需要的是渠道配置参数（webhook URL、钉钉 token 等），而不是 title/content。

**修正建议：**
- 将 `send_notification` 重命名为 `create_notification`，参数对齐 API 的实际请求体
- 新增 `send_test_notification` Tool，映射到 `POST /api/notifications/:id/test`（当前 `test_notification` 已覆盖此端点，但命名更清晰）

### 5.2 `query_metrics` 职责过重

**现状：** 一个 Tool 同时处理按 metric_id 查询、按 product_id 列出、含/不含历史数据四种组合。

**问题：** 参数组合过多（product_id + metric_id + include_history + history_days），Agent 容易误用。

**修正建议：**
- 保持现有设计，但在 Tool description 中明确说明参数互斥规则：`metric_id` 和 `product_id` 二选一

### 5.3 Plan 中 Risks 第二条已过时

**现状：** Plan Risks 中写"大部分 API 端点只支持 JWT Session Auth，不支持 API Token"。

**问题：** 我们刚刚完成了 AuthMiddleware 改造，所有 authenticated 端点现在都支持 API Token 认证。

**修正建议：** 删除该 Risk，更新为"所有端点已支持 API Token 认证，MCP Server 使用 scoped Token 即可"。

---

## 6. 结论与行动建议

### 当前覆盖度评级：**不够**

13 个 Tool 覆盖了核心的**查询和上报**能力，但缺少**创建和配置**能力，导致 Agent 只能"读"和"推"，不能"建"和"配"。

### 建议的最小可行补充（第一优先级，4 个 Tool）

| Tool | 解决的断链 |
|------|-----------|
| `create_metric` | 补全"创建产品→创建指标→配置通知"核心工作流 |
| `list_api_tokens` | Agent 可查看当前 Token 和 scope |
| `create_api_token` | Agent 可创建 scoped Token |
| `manage_api_token` | Agent 可管理 Token 生命周期 |

### 补充后的预期覆盖度

- 新增 4 个第一优先级 Tool → 覆盖约 **25 个端点**（+8）
- 再加 8 个第二优先级 Tool → 覆盖约 **40 个端点**（+15）
- 总覆盖率：25-30%（端点数），但覆盖了 Agent 90%+ 的常用操作

### 行动建议

1. **立即更新 Plan** — 添加第一优先级 4 个 Tool 到 `GoodNewsRingAgentSkills` Plan
2. **修正 `send_notification`** — 重命名为 `create_notification`，对齐 API 语义
3. **删除过时 Risk** — "大部分端点不支持 API Token" 已不成立
4. **第二优先级作为后续迭代** — 在第一优先级 Tool 验证可用后逐步补充
