# Research: GoodNewsRing 能力以 Agent Skills 形式接入的可行性评估

**Question:** GoodNewsRing 的部分能力能否改造为 Agent Skills 形式接入？如何实现？有哪些可选方案？
**Context:** 用户希望将 GoodNewsRing 的核心能力（指标监控、通知推送、GitHub 集成等）暴露给 AI Agent，使其能以 Skill 形式调用这些能力
**Deliverable:** 可行性评估报告 + 方案对比 + 行动建议
**Time Box:** 45 分钟
**Scope:** Medium

---

## 调研结论

**完全可行。** GoodNewsRing 的 API 设计已经具备良好的 Agent 接入基础——RESTful 接口 + Token 认证 + Webhook 回调。关键在于选择合适的 Skills 接入层方案。推荐 **方案 B：MCP Server + Skills 声明**，兼顾开发成本和 Agent 体验。

---

## 一、GoodNewsRing 核心能力清单

经代码级调研，GoodNewsRing 有以下 **6 大可 Agent 化能力**：

| # | 能力 | API 端点 | Agent 使用场景 |
|---|------|---------|---------------|
| 1 | **指标数据上报** | `POST /api/metrics/:id/report`、`POST /api/webhooks/metrics/:token` | Agent 监控到数据变化后自动上报 |
| 2 | **指标查询与历史** | `GET /api/metrics/:id`、`GET /api/metrics/:id/history` | Agent 回答"当前 XX 指标是多少" |
| 3 | **通知推送** | `POST /api/notifications/test-config`、9 种通知渠道 | Agent 触发告警通知（钉钉/飞书/邮件等） |
| 4 | **GitHub 仓库指标** | `POST /api/github/fetch`、`GET /api/github/repos/by-name/:name` | Agent 查询仓库 Star/Fork/Issue 数据 |
| 5 | **产品/项目管理** | CRUD `/api/products`、成员管理、邀请 | Agent 协助团队管理产品 |
| 6 | **大屏事件** | `GET /api/screen-events/...`、`POST /api/screen-events/.../test` | Agent 获取或创建大屏展示事件 |

### 不建议 Agent 化的能力

| 能力 | 原因 |
|------|------|
| 用户认证（OAuth/JWT） | Agent 不应模拟用户登录流程 |
| Admin 管理 | 权限敏感，不宜暴露给 Agent |
| 文件上传（音频/背景图） | 二进制流不适合 Skill 接口 |
| WebSocket 实时连接 | 有状态长连接，不适合请求-响应模式 |

---

## 二、Skills 框架分析

### 2.1 superpowers-auto Skills 机制

| 维度 | 现状 |
|------|------|
| **Skills 定义** | 每个 Skill = 一个 `SKILL.md` 文件（YAML frontmatter + Markdown 指令） |
| **触发方式** | `description` 字段定义触发条件；支持 `autoInvoke: true` 自动触发 |
| **执行方式** | **纯声明式指令**，不是可执行代码。Skill 告诉 Claude "做什么"和"怎么做"，Claude 依据指令操作 |
| **外部调用能力** | **原生无**。Skills 框架本身没有 MCP Server、没有 HTTP 客户端、没有运行时代码执行 |
| **与工具集成** | Skill 指令中可以指导 Claude 使用 Bash 工具执行 `curl` 命令，或使用已配置的 MCP 工具 |

### 2.2 关键限制

Skills 框架的"纯声明式"设计意味着：
- Skill 本身**不执行代码**，只提供指令
- 要让 Agent 真正调用 GoodNewsRing API，**必须额外提供调用手段**
- 调用手段可以是：(a) Skill 指令中引导 Claude 用 `curl`，或 (b) 提供一个 MCP Server 作为工具

---

## 三、方案对比

### 方案 A：纯 Skills 声明 + curl 调用

**架构：** 每个 GoodNewsRing 能力 = 一个 SKILL.md，Skill 内部指导 Claude 用 `curl` 调用 API

```
Agent 收到任务
  → 匹配 GoodNewsRing Skill
    → Skill 指令引导 Claude 构造 curl 命令
      → Bash 工具执行 curl
        → GoodNewsRing API 返回结果
```

| 维度 | 评估 |
|------|------|
| **开发成本** | 极低 — 只需编写 SKILL.md 文件 |
| **Agent 体验** | 差 — curl 构造复杂，参数传递容易出错，响应解析不稳定 |
| **认证处理** | 需要用户在环境变量中配置 API Token，Skill 指令中引用 `$GOODNEWSRING_TOKEN` |
| **错误处理** | 差 — HTTP 错误需要 Claude 自行解析 curl 输出 |
| **可维护性** | 差 — API 变更需要更新所有 Skill 中的 curl 模板 |
| **适用场景** | 快速验证、内部使用、API 调用频率低 |

### 方案 B：MCP Server + Skills 声明（推荐）

**架构：** 开发一个 GoodNewsRing MCP Server 暴露结构化工具，Skills 声明层负责触发和上下文

```
Agent 收到任务
  → 匹配 GoodNewsRing Skill
    → Skill 指令选择合适的 MCP 工具
      → MCP Server 调用 GoodNewsRing API
        → 返回结构化结果
```

| 维度 | 评估 |
|------|------|
| **开发成本** | 中等 — 需要开发 MCP Server（Go/TypeScript），但 Skills 部分简单 |
| **Agent 体验** | 优 — 工具参数有 schema 约束，返回结构化 JSON，错误有明确类型 |
| **认证处理** | MCP Server 内部管理 Token，Skill 层无需关心 |
| **错误处理** | 优 — MCP 工具可以返回结构化错误信息 |
| **可维护性** | 优 — API 变更只需修改 MCP Server，Skill 层不变 |
| **适用场景** | 正式产品、团队使用、需要稳定可靠的 Agent 集成 |

### 方案 C：GoodNewsRing API 原生 MCP Server（无需 Skills）

**架构：** 仅开发 MCP Server，不写 Skills，依赖 Claude 自动发现工具

```
Agent 收到任务
  → Claude 自动选择 MCP 工具
    → MCP Server 调用 GoodNewsRing API
```

| 维度 | 评估 |
|------|------|
| **开发成本** | 中等 — 只需 MCP Server |
| **Agent 体验** | 中 — 有工具但缺少业务上下文，Agent 不知道"何时用"、"怎么组合" |
| **认证处理** | 同方案 B |
| **错误处理** | 同方案 B |
| **可维护性** | 优 |
| **适用场景** | 简单场景、不需要工作流编排 |

### 方案对比总结

| 维度 | A: curl | B: MCP+Skills | C: 仅 MCP |
|------|---------|---------------|-----------|
| 开发成本 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ |
| Agent 体验 | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| 稳定性 | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| 工作流编排 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐ |
| 可维护性 | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |

**推荐方案 B**，理由：
1. MCP Server 保证调用稳定性和结构化交互
2. Skills 声明层提供业务上下文和工作流编排能力
3. 两层分离，MCP Server 可独立于 Skills 使用
4. 与 superpowers-auto 生态无缝集成

---

## 四、方案 B 详细设计

### 4.1 整体架构

```
┌─────────────────────────────────────────────────────┐
│              GoodNewsRing Agent Skills               │
│                                                     │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
│  │ Skill: 指标   │  │ Skill: 通知   │  │ Skill:   │ │
│  │ 监控查询      │  │ 推送         │  │ GitHub   │ │
│  │              │  │              │  │ 仓库查询  │ │
│  └──────┬───────┘  └──────┬───────┘  └─────┬─────┘ │
│         │                 │                 │       │
│         ▼                 ▼                 ▼       │
│  ┌─────────────────────────────────────────────────┐│
│  │        GoodNewsRing MCP Server (Go)             ││
│  │                                                 ││
│  │  Tools:                                        ││
│  │  - report_metric    上报指标数据               ││
│  │  - query_metrics    查询指标及历史             ││
│  │  - send_notification 推送通知                  ││
│  │  - fetch_github     获取 GitHub 仓库数据       ││
│  │  - manage_products  产品管理                   ││
│  │  - list_screen_events 大屏事件查询             ││
│  └─────────────────────┬───────────────────────────┘│
│                        │                            │
└────────────────────────┼────────────────────────────┘
                         │ HTTP (REST API + Token Auth)
                         ▼
              ┌─────────────────────┐
              │  GoodNewsRing       │
              │  ApiServer          │
              └─────────────────────┘
```

### 4.2 MCP Server 工具设计

#### Tool 1: `report_metric` — 上报指标数据

```json
{
  "name": "report_metric",
  "description": "向 GoodNewsRing 上报指标数据。当指标值发生变化时触发通知。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "metric_id": { "type": "string", "description": "指标 ID" },
      "value": { "type": "number", "description": "当前值" },
      "timestamp": { "type": "string", "description": "时间戳（ISO 8601），可选" }
    },
    "required": ["metric_id", "value"]
  }
}
```

映射 API: `POST /api/api-token/metrics/:metric_id/report`

#### Tool 2: `query_metrics` — 查询指标及历史

```json
{
  "name": "query_metrics",
  "description": "查询 GoodNewsRing 中的指标数据和历史趋势。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "product_id": { "type": "string", "description": "产品 ID" },
      "metric_id": { "type": "string", "description": "具体指标 ID（可选）" },
      "include_history": { "type": "boolean", "description": "是否包含历史数据" },
      "history_days": { "type": "integer", "description": "历史天数，默认 30" }
    },
    "required": ["product_id"]
  }
}
```

映射 API: `GET /api/products/:id/metrics`、`GET /api/metrics/:id/history`

#### Tool 3: `send_notification` — 推送通知

```json
{
  "name": "send_notification",
  "description": "通过 GoodNewsRing 向指定渠道发送通知（钉钉/飞书/邮件/Telegram 等）。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "product_id": { "type": "string", "description": "产品 ID" },
      "channel_type": {
        "type": "string",
        "enum": ["dingtalk", "wecom", "feishu", "email", "telegram", "slack", "discord", "serverchan", "webhook"],
        "description": "通知渠道类型"
      },
      "title": { "type": "string", "description": "通知标题" },
      "content": { "type": "string", "description": "通知内容" }
    },
    "required": ["product_id", "channel_type", "title", "content"]
  }
}
```

映射 API: `POST /api/notifications/test-config`

#### Tool 4: `fetch_github` — 获取 GitHub 仓库数据

```json
{
  "name": "fetch_github",
  "description": "获取 GitHub 仓库的指标数据（Star/Fork/Issue/PR 数量）。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "repo_full_name": { "type": "string", "description": "仓库全名，如 owner/repo" },
      "include_history": { "type": "boolean", "description": "是否包含历史趋势" }
    },
    "required": ["repo_full_name"]
  }
}
```

映射 API: `POST /api/github/fetch`、`GET /api/github/repos/by-name/:full_name`

#### Tool 5: `manage_products` — 产品管理

```json
{
  "name": "manage_products",
  "description": "管理 GoodNewsRing 中的产品（创建/查询/更新/删除）。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "action": { "type": "string", "enum": ["list", "get", "create", "update", "delete"] },
      "product_id": { "type": "string", "description": "产品 ID（get/update/delete 需要）" },
      "name": { "type": "string", "description": "产品名称（create/update 需要）" },
      "description": { "type": "string", "description": "产品描述" }
    },
    "required": ["action"]
  }
}
```

映射 API: `GET/POST/PUT/DELETE /api/products`

#### Tool 6: `list_screen_events` — 大屏事件查询

```json
{
  "name": "list_screen_events",
  "description": "查询 GoodNewsRing 大屏事件（近期指标变化、未读事件等）。",
  "inputSchema": {
    "type": "object",
    "properties": {
      "product_id": { "type": "string", "description": "产品 ID" },
      "event_type": { "type": "string", "description": "事件类型过滤" },
      "limit": { "type": "integer", "description": "返回数量，默认 20" }
    },
    "required": ["product_id"]
  }
}
```

映射 API: `GET /api/screen-events/products/:id/recent`

### 4.3 Skills 声明设计

#### Skill 1: `metric-monitoring`

```yaml
---
name: metric-monitoring
description: "Use when user asks about metric values, trends, or wants to report data - it queries and reports GoodNewsRing metrics via MCP tools"
autoInvoke: true
tags: ["monitoring", "metrics", "goodnewsring"]
requires: ["zero-confirm-mode"]
---
```

**触发场景：**
- "XX 指标现在是多少？"
- "帮我上报一个指标数据"
- "最近 Star 数变化趋势如何？"

#### Skill 2: `notification-push`

```yaml
---
name: notification-push
description: "Use when user wants to send a notification or alert through GoodNewsRing - it dispatches notifications via 9 channels using MCP tools"
autoInvoke: true
tags: ["notification", "alert", "goodnewsring"]
requires: ["zero-confirm-mode"]
---
```

**触发场景：**
- "给钉钉群发个通知"
- "帮我发个邮件告警"
- "推送到飞书"

#### Skill 3: `github-insights`

```yaml
---
name: github-insights
description: "Use when user asks about GitHub repository metrics (stars, forks, issues) - it fetches and displays GitHub data via GoodNewsRing MCP tools"
autoInvoke: true
tags: ["github", "insights", "goodnewsring"]
requires: ["zero-confirm-mode"]
---
```

**触发场景：**
- "XX 仓库有多少 Star？"
- "对比一下这两个仓库的 Fork 数"
- "我的仓库 Issue 趋势如何？"

### 4.4 MCP Server 技术实现

| 维度 | 选择 | 理由 |
|------|------|------|
| **语言** | Go | 与 ApiServer 同语言，可复用类型定义和 API 客户端代码 |
| **MCP SDK** | `github.com/mark3labs/mcp-go` | Go 生态主流 MCP SDK |
| **传输方式** | stdio | Claude Code 原生支持 stdio MCP Server |
| **认证** | 环境变量 `GOODNEWSRING_API_URL` + `GOODNEWSRING_API_TOKEN` | 与现有 Token 体系一致 |
| **配置** | MCP Server 的 `claude_desktop_config.json` 或 Claude Code 的 `settings.json` | 标准 MCP 配置方式 |

### 4.5 目录结构

```
GoodNewsRingAgentSkills/          # 新子项目
├── cmd/
│   └── mcp-server/
│       └── main.go               # MCP Server 入口
├── internal/
│   ├── client/
│   │   └── api_client.go         # GoodNewsRing API 客户端
│   ├── tools/
│   │   ├── report_metric.go
│   │   ├── query_metrics.go
│   │   ├── send_notification.go
│   │   ├── fetch_github.go
│   │   ├── manage_products.go
│   │   └── list_screen_events.go
│   └── config/
│       └── config.go             # 环境变量配置
├── go.mod
├── go.sum
└── README.md

# Skills 声明（放在 superpowers-auto 生态或独立插件中）
goodnewsring-skills/
├── .claude-plugin/
│   └── plugin.json
├── .claude/
│   └── plugins/
│       └── goodnewsring-skills.js
└── skills/
    ├── metric-monitoring/
    │   └── SKILL.md
    ├── notification-push/
    │   └── SKILL.md
    └── github-insights/
        └── SKILL.md
```

---

## 五、实施路径建议

### 阶段 1：MVP（1-2 周）

只实现最核心的 2 个 MCP 工具 + 1 个 Skill：

| 交付物 | 内容 |
|--------|------|
| MCP Server | `query_metrics` + `report_metric` 两个工具 |
| Skill | `metric-monitoring` — 查询和上报指标 |
| 配置 | 环境变量认证 + stdio 传输 |

**验收标准：** 在 Claude Code 中安装 MCP Server 后，可以说"查一下我的产品指标"并得到正确响应。

### 阶段 2：通知能力（1 周）

| 交付物 | 内容 |
|--------|------|
| MCP Tool | `send_notification` — 9 渠道通知推送 |
| Skill | `notification-push` — 告警通知 |
| 增强功能 | 通知模板变量支持 |

**验收标准：** 可以说"给钉钉群发个告警"并成功推送。

### 阶段 3：GitHub 集成（1 周）

| 交付物 | 内容 |
|--------|------|
| MCP Tool | `fetch_github` — 仓库指标查询 |
| Skill | `github-insights` — GitHub 数据洞察 |
| 增强功能 | 仓库对比、历史趋势 |

**验收标准：** 可以说"XX 仓库最近 Star 增长趋势"并得到可视化数据。

### 阶段 4：完整能力（1-2 周）

| 交付物 | 内容 |
|--------|------|
| MCP Tool | `manage_products` + `list_screen_events` |
| Skill | 产品管理、大屏事件 |
| 文档 | 完整使用指南 + API 参考 |
| 分发 | 发布为 Claude Code 插件 |

---

## 六、风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|---------|
| MCP Server 认证安全性 | Token 泄露风险 | 使用 product-level Token（最小权限），Token 不记录日志 |
| API 变更导致 MCP Server 失效 | Agent 调用失败 | MCP Server 版本与 API 版本绑定，变更时同步更新 |
| Skills 触发条件冲突 | 错误 Skill 被激活 | `description` 字段精确限定触发场景，加入 `goodnewsring` tag |
| 并发请求限制 | API 速率限制 | MCP Server 内置请求队列和速率控制 |
| 用户未配置 API Token | MCP 工具不可用 | Skill 中包含配置引导，首次使用时提示设置 |

---

## 七、行动建议

1. **立即行动：** 搭建 `GoodNewsRingAgentSkills` 子项目骨架，实现 `query_metrics` 工具
2. **选择 MCP SDK：** 确认 `mcp-go` SDK 的成熟度，必要时评估 `mcp-go-sdk` 等替代
3. **API Token 准备：** 在 GoodNewsRing 中创建专用的 Agent API Token（product-level scope）
4. **Skills 插件注册：** 决定 Skills 声明放在 superpowers-auto 生态内还是独立插件
5. **渐进发布：** 从 MVP 开始，每阶段交付后验证 Agent 使用体验

---

## 信息源

- GoodNewsRing ApiServer 源码（路由定义、服务层实现、认证机制）
- superpowers-auto Skills 框架源码（SKILL.md 格式、plugin.js 机制、skill-graph 路由）
- Claude Code MCP Server 文档（stdio 传输、工具 schema 定义）
- `github.com/mark3labs/mcp-go` SDK 文档