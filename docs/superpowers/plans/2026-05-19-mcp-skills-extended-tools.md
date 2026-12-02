# MCP Skills 接口补充 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: `superpowers:subagent-driven-development`
> Steps use checkbox (`- [ ]`) syntax.

**Goal:** 在 GoodNewsRingAgentSkills MCP Server 中补充第一、二优先级 Tool，覆盖"创建指标→配置告警→管理 Token"完整工作流，并修正 `send_notification` 命名问题

**Architecture:** 新增 Tool 遵循现有 Handler 模式（`makeXxxHandler(client *APIClient)` 工厂函数），新增 `api_token_tools.go` 和 `alert_tools.go` 两个域文件，扩展现有 `metric_tools.go` 和 `product_tools.go`，在 `register.go` 中注册新 category。所有新 Tool 均通过 `APIClient` 的 `Get/Post/Put/Delete/Patch` 方法调用 API，使用 API Token 认证（`auth_mode=api_token`）。

**Tech Stack:** Go 1.23, github.com/mark3labs/mcp-go v0.32.0, GoodNewsRing API (API Token auth)

**Scope:** Medium
**Risk:** Low

**Risks:**
- 修改 `send_notification` → `create_notification` 可能破坏已有 SKILL.md 中的引用 → 缓解：Task 1 同步更新 SKILL.md
- `create_api_token` 需要根据 scope 参数选择不同端点路径 → 缓解：在 Tool description 中明确 scope 取值和对应路径
- Plan 中引用的 `APIClient` 方法（`Patch`）可能在原 Plan 中未实现 → 缓解：Task 1 先检查并补全 `APIClient`

**Autonomy Level:** Full

**Prerequisite:** 本 Plan 依赖原始 Plan `2026-05-19-goodnewsring-agent-skills-repo.md` 的 Task 1-5 已完成执行（GoodNewsRingAgentSkills 仓库已创建，API Client 和基础 Tool 已实现）。

---

### Task 1: 修正现有设计问题 — 重命名 send_notification + 补全 APIClient

**Depends on:** None（但需要原始 Plan 已执行）
**Files:**
- Modify: `GoodNewsRingAgentSkills/internal/tools/notification_tools.go`（重命名 send_notification → create_notification，修正参数）
- Modify: `GoodNewsRingAgentSkills/internal/tools/api_client.go`（添加 Patch 方法）
- Modify: `GoodNewsRingAgentSkills/skills/skills/notification-push/SKILL.md`（更新工具名引用）
- Modify: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`（更新工具列表）

- [ ] **Step 1: 添加 Patch 方法到 APIClient — 支持 PATCH HTTP 请求**

文件: `GoodNewsRingAgentSkills/internal/tools/api_client.go`（在 `Delete` 方法之后添加）

```go
func (c *APIClient) Patch(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("PATCH", path, payload)
}
```

- [ ] **Step 2: 重命名 send_notification 为 create_notification 并修正参数 — 对齐 API 实际语义**

文件: `GoodNewsRingAgentSkills/internal/tools/notification_tools.go`（替换 `registerNotificationTools` 函数中的 send_notification 注册部分）

将原 `send_notification` Tool 的注册代码替换为：

```go
createNotificationTool := mcp.NewTool("create_notification",
	mcp.WithDescription("在 GoodNewsRing 中为指定产品创建通知渠道配置。支持 9 种渠道：dingtalk, wecom, feishu, email, telegram, slack, discord, serverchan, webhook。"),
	mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	mcp.WithString("channel_type", mcp.Required(), mcp.Description("通知渠道类型（dingtalk/wecom/feishu/email/telegram/slack/discord/serverchan/webhook）")),
	mcp.WithString("name", mcp.Required(), mcp.Description("通知配置名称")),
	mcp.WithString("config", mcp.Required(), mcp.Description("渠道配置 JSON，如 webhook_url、dingtalk_token 等")),
	mcp.WithString("title_template", mcp.Description("通知标题模板")),
	mcp.WithString("content_template", mcp.Description("通知内容模板（支持 Markdown）")),
	mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
)
s.AddTool(createNotificationTool, makeCreateNotificationHandler(client))
```

将原 `makeSendNotificationHandler` 替换为 `makeCreateNotificationHandler`：

```go
func makeCreateNotificationHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		config, err := request.RequireString("config")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"channel_type": channelType,
			"name":         name,
			"config":       config,
		}
		if v := request.GetString("title_template", ""); v != "" {
			payload["title_template"] = v
		}
		if v := request.GetString("content_template", ""); v != "" {
			payload["content_template"] = v
		}
		if v, ok := request.Params.Boolean("enabled"); ok {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建通知配置失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 更新 notification-push SKILL.md — 反映工具名变更**

文件: `GoodNewsRingAgentSkills/skills/skills/notification-push/SKILL.md`（替换全文）

```markdown
---
name: notification-push
description: 当用户想要在 GoodNewsRing 中创建、查看或测试通知渠道配置时触发
triggers:
  - 创建通知
  - 配置通知
  - 通知渠道
  - 钉钉通知
  - 飞书通知
  - 企业微信通知
  - webhook 通知
  - notification
  - alert channel
---

# 通知推送

管理 GoodNewsRing 产品的通知渠道配置。

## 可用工具

| 工具 | 用途 |
|------|------|
| `create_notification` | 为产品创建通知渠道配置 |
| `list_notifications` | 查看产品的通知渠道列表 |
| `test_notification` | 测试通知渠道连通性 |

## 执行步骤

1. 使用 `list_notifications` 查看产品已有的通知渠道
2. 使用 `create_notification` 创建新的通知渠道配置
3. 使用 `test_notification` 测试新创建的通知渠道

## 示例

创建一个 Webhook 通知渠道：

1. 调用 `create_notification`，参数：product_id="1", channel_type="webhook", name="部署通知", config='{"webhook_url":"https://example.com/hook"}'
2. 调用 `test_notification`，参数：notification_id="返回的 ID"
```

- [ ] **Step 4: 更新 using-goodnewsring SKILL.md — 反映所有新增工具**

文件: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`（在工具列表部分追加新 Tool，在后续 Task 中逐步完善。此处先追加 Task 1 涉及的变更：send_notification → create_notification）

在工具列表中将 `send_notification` 替换为 `create_notification`，描述改为"创建通知渠道配置"。

- [ ] **Step 5: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0
  - Output does NOT contain: "error" or "undefined"

- [ ] **Step 6: 质量门禁检查**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0
  - 无遗留 fmt.Println / debug 语句
  - 无未使用的 import

- [ ] **Step 7: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "refactor(tools): rename send_notification to create_notification, add APIClient.Patch"`

---

### Task 2: 添加 API Token 管理 Tool — list/create/manage

**Depends on:** Task 1
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/api_token_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`（添加 registerApiTokenTools 调用）

- [ ] **Step 1: 创建 api_token_tools.go — 实现 list_api_tokens, create_api_token, manage_api_token 三个 Tool**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerApiTokenTools(s *server.MCPServer, client *APIClient) {
	listTokensTool := mcp.NewTool("list_api_tokens",
		mcp.WithDescription("查询当前用户在 GoodNewsRing 中的所有 API Token 列表"),
	)
	s.AddTool(listTokensTool, makeListApiTokensHandler(client))

	createTokenTool := mcp.NewTool("create_api_token",
		mcp.WithDescription("在 GoodNewsRing 中创建新的 API Token。支持三种 scope：user（用户级，可访问所有资源）、product（产品级，仅访问指定产品）、metric（指标级，仅访问指定指标）"),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Token 作用域：user / product / metric")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Token 名称")),
		mcp.WithString("resource_id", mcp.Description("资源 ID（scope 为 product 时填 product_id，scope 为 metric 时填 metric_id，scope 为 user 时不填）")),
		mcp.WithString("permissions", mcp.Description("权限配置 JSON，如 {\"can_read\":true,\"can_write\":true,\"can_report\":true}")),
		mcp.WithString("expires_at", mcp.Description("过期时间（RFC3339 格式，如 2026-12-31T23:59:59Z），不填则永不过期")),
	)
	s.AddTool(createTokenTool, makeCreateApiTokenHandler(client))

	manageTokenTool := mcp.NewTool("manage_api_token",
		mcp.WithDescription("管理 GoodNewsRing 中的 API Token 生命周期：续期（renew）、停用（deactivate）、删除（delete）"),
		mcp.WithString("token_id", mcp.Required(), mcp.Description("Token ID")),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作类型：renew（续期）/ deactivate（停用）/ delete（删除）")),
	)
	s.AddTool(manageTokenTool, makeManageApiTokenHandler(client))
}

func makeListApiTokensHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/api-tokens")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询 API Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeCreateApiTokenHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		scope, err := request.RequireString("scope")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"name": name}
		if v := request.GetString("permissions", ""); v != "" {
			payload["permissions"] = v
		}
		if v := request.GetString("expires_at", ""); v != "" {
			payload["expires_at"] = v
		}

		var path string
		resourceID := request.GetString("resource_id", "")
		switch scope {
		case "user":
			path = "/api/api-tokens/user"
		case "product":
			if resourceID == "" {
				return mcp.NewToolResultError("scope 为 product 时必须提供 resource_id"), nil
			}
			path = fmt.Sprintf("/api/api-tokens/product/%s", resourceID)
		case "metric":
			if resourceID == "" {
				return mcp.NewToolResultError("scope 为 metric 时必须提供 resource_id"), nil
			}
			path = fmt.Sprintf("/api/api-tokens/metric/%s", resourceID)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 scope: %s，必须是 user/product/metric", scope)), nil
		}

		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建 API Token 失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageApiTokenHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tokenID, err := request.RequireString("token_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "renew":
			path := fmt.Sprintf("/api/api-tokens/%s/renew", tokenID)
			body, status, err = client.Post(path, nil)
		case "deactivate":
			path := fmt.Sprintf("/api/api-tokens/%s/deactivate", tokenID)
			body, status, err = client.Post(path, nil)
		case "delete":
			path := fmt.Sprintf("/api/api-tokens/%s", tokenID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 renew/deactivate/delete", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理 API Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 注册 API Token Tools 到 register.go — 添加 registerApiTokenTools 调用**

文件: `GoodNewsRingAgentSkills/internal/tools/register.go`（在 `registerScreenEventTools` 之后添加一行）

在 `RegisterAll` 函数中追加：

```go
registerApiTokenTools(s, client)
```

- [ ] **Step 3: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 质量门禁检查**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0
  - 无遗留 debug 语句

- [ ] **Step 5: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add api_token_tools with list/create/manage tools"`

---

### Task 3: 扩展 Metric Tool — 添加 create/update/toggle/get_current_user

**Depends on:** Task 1
**Files:**
- Modify: `GoodNewsRingAgentSkills/internal/tools/metric_tools.go`（添加 create_metric, update_metric, toggle_metric_status）
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`（如果需要单独注册，此处不需要因为 registerMetricTools 已存在）

- [ ] **Step 1: 在 metric_tools.go 的 registerMetricTools 函数中追加 create_metric, update_metric, toggle_metric_status 三个 Tool 注册**

文件: `GoodNewsRingAgentSkills/internal/tools/metric_tools.go`（在 `registerMetricTools` 函数末尾，`trigger_pull` 注册之后追加）

```go
createMetricTool := mcp.NewTool("create_metric",
	mcp.WithDescription("在 GoodNewsRing 指定产品下创建新指标。指标类型包括：github_star, github_fork, github_watch, github_issue, github_pr, custom, http_api"),
	mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	mcp.WithString("name", mcp.Required(), mcp.Description("指标名称")),
	mcp.WithString("type", mcp.Required(), mcp.Description("指标类型（github_star/github_fork/github_watch/github_issue/github_pr/custom/http_api）")),
	mcp.WithString("description", mcp.Description("指标描述")),
	mcp.WithString("unit", mcp.Description("指标单位（如 '个'、'次'）")),
	mcp.WithString("config", mcp.Description("指标配置 JSON（如 GitHub 仓库 URL、HTTP API 地址等）")),
	mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
)
s.AddTool(createMetricTool, makeCreateMetricHandler(client))

updateMetricTool := mcp.NewTool("update_metric",
	mcp.WithDescription("修改 GoodNewsRing 中已有指标的配置"),
	mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	mcp.WithString("name", mcp.Description("指标名称")),
	mcp.WithString("description", mcp.Description("指标描述")),
	mcp.WithString("type", mcp.Description("指标类型")),
	mcp.WithString("unit", mcp.Description("指标单位")),
	mcp.WithString("config", mcp.Description("指标配置 JSON")),
)
s.AddTool(updateMetricTool, makeUpdateMetricHandler(client))

toggleMetricStatusTool := mcp.NewTool("toggle_metric_status",
	mcp.WithDescription("启用或停用 GoodNewsRing 中的指标"),
	mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	mcp.WithBoolean("enabled", mcp.Required(), mcp.Description("true 启用 / false 停用")),
)
s.AddTool(toggleMetricStatusTool, makeToggleMetricStatusHandler(client))
```

- [ ] **Step 2: 在 metric_tools.go 中添加三个 Handler 实现**

文件: `GoodNewsRingAgentSkills/internal/tools/metric_tools.go`（在文件末尾追加）

```go
func makeCreateMetricHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		metricType, err := request.RequireString("type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"name": name,
			"type": metricType,
		}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
		}
		if v, ok := request.Params.Boolean("enabled"); ok {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/products/%s/metrics", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建指标失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateMetricHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{}
		if v := request.GetString("name", ""); v != "" {
			payload["name"] = v
		}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}
		if v := request.GetString("type", ""); v != "" {
			payload["type"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
		}

		path := fmt.Sprintf("/api/metrics/%s", metricID)
		body, status, err := client.Put(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新指标失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeToggleMetricStatusHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		enabled, err := request.RequireBoolean("enabled")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"enabled": enabled}
		path := fmt.Sprintf("/api/metrics/%s/status", metricID)
		body, status, err := client.Patch(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("切换指标状态失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 质量门禁检查**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 5: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add create_metric, update_metric, toggle_metric_status tools"`

---

### Task 4: 添加 Alert 管理 Tool — list/create/manage

**Depends on:** Task 1
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/alert_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`（添加 registerAlertTools 调用）

- [ ] **Step 1: 创建 alert_tools.go — 实现 list_alerts, create_alert, manage_alert 三个 Tool**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerAlertTools(s *server.MCPServer, client *APIClient) {
	listAlertsTool := mcp.NewTool("list_alerts",
		mcp.WithDescription("查询 GoodNewsRing 中指定指标的所有告警规则"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	)
	s.AddTool(listAlertsTool, makeListAlertsHandler(client))

	createAlertTool := mcp.NewTool("create_alert",
		mcp.WithDescription("在 GoodNewsRing 中为指定指标创建告警规则。当指标值满足触发条件时自动发送通知"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
		mcp.WithString("name", mcp.Required(), mcp.Description("告警规则名称")),
		mcp.WithString("alert_type", mcp.Required(), mcp.Description("告警类型：speech（语音播报）或 audio（音频播放）")),
		mcp.WithString("trigger_condition", mcp.Required(), mcp.Description("触发条件 JSON，如 {\"type\":\"absolute\",\"threshold\":100,\"description\":\"超过100\"}。type 可选：absolute/relative/any")),
		mcp.WithString("speech_text", mcp.Description("语音播报文本（alert_type 为 speech 时必填）")),
		mcp.WithString("audio_file", mcp.Description("音频文件名（alert_type 为 audio 时必填）")),
		mcp.WithString("audio_type", mcp.Description("音频类型：builtin（内置）/ custom（自定义），默认 builtin")),
		mcp.WithString("voice_type", mcp.Description("语音类型 ID，默认 zh-CN-XiaoxiaoNeural")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
	)
	s.AddTool(createAlertTool, makeCreateAlertHandler(client))

	manageAlertTool := mcp.NewTool("manage_alert",
		mcp.WithDescription("管理 GoodNewsRing 中的告警规则：更新配置、启停、删除、测试"),
		mcp.WithString("alert_id", mcp.Required(), mcp.Description("告警规则 ID")),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作类型：update（更新）/ toggle（启停）/ delete（删除）/ test（测试）")),
		mcp.WithString("name", mcp.Description("更新时：新的告警名称")),
		mcp.WithString("trigger_condition", mcp.Description("更新时：新的触发条件 JSON")),
		mcp.WithString("speech_text", mcp.Description("更新时：新的语音播报文本")),
		mcp.WithBoolean("enabled", mcp.Description("toggle 时：true 启用 / false 停用")),
	)
	s.AddTool(manageAlertTool, makeManageAlertHandler(client))
}

func makeListAlertsHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/metrics/%s/alerts", metricID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询告警规则失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeCreateAlertHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		alertType, err := request.RequireString("alert_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		triggerCondition, err := request.RequireString("trigger_condition")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"name":              name,
			"alert_type":        alertType,
			"trigger_condition": triggerCondition,
		}
		if v := request.GetString("speech_text", ""); v != "" {
			payload["speech_text"] = v
		}
		if v := request.GetString("audio_file", ""); v != "" {
			payload["audio_file"] = v
		}
		if v := request.GetString("audio_type", ""); v != "" {
			payload["audio_type"] = v
		}
		if v := request.GetString("voice_type", ""); v != "" {
			payload["voice_type"] = v
		}
		if v, ok := request.Params.Boolean("enabled"); ok {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/metrics/%s/alerts", metricID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建告警规则失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageAlertHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		alertID, err := request.RequireString("alert_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "update":
			payload := map[string]any{}
			if v := request.GetString("name", ""); v != "" {
				payload["name"] = v
			}
			if v := request.GetString("trigger_condition", ""); v != "" {
				payload["trigger_condition"] = v
			}
			if v := request.GetString("speech_text", ""); v != "" {
				payload["speech_text"] = v
			}
			path := fmt.Sprintf("/api/alerts/%s", alertID)
			body, status, err = client.Put(path, payload)
		case "toggle":
			enabled, err2 := request.RequireBoolean("enabled")
			if err2 != nil {
				return mcp.NewToolResultError(err2.Error()), nil
			}
			path := fmt.Sprintf("/api/alerts/%s/status", alertID)
			body, status, err = client.Patch(path, map[string]any{"enabled": enabled})
		case "delete":
			path := fmt.Sprintf("/api/alerts/%s", alertID)
			body, status, err = client.Delete(path)
		case "test":
			path := fmt.Sprintf("/api/alerts/%s/test", alertID)
			body, status, err = client.Post(path, nil)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 update/toggle/delete/test", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理告警规则失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 注册 Alert Tools 到 register.go — 添加 registerAlertTools 调用**

文件: `GoodNewsRingAgentSkills/internal/tools/register.go`（在 `registerApiTokenTools` 之后添加一行）

在 `RegisterAll` 函数中追加：

```go
registerAlertTools(s, client)
```

- [ ] **Step 3: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 质量门禁检查**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 5: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add alert_tools with list/create/manage tools"`

---

### Task 5: 扩展 Product/User Tool + 更新 Skills 文档

**Depends on:** Task 2, Task 3, Task 4
**Files:**
- Modify: `GoodNewsRingAgentSkills/internal/tools/product_tools.go`（添加 update_product, delete_product, get_current_user）
- Modify: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`（完整更新工具列表）
- Modify: `GoodNewsRingAgentSkills/skills/skills/metric-monitoring/SKILL.md`（添加新 metric 工具引用）
- Modify: `GoodNewsRingAgentSkills/skills/skills/product-management/SKILL.md`（添加新 product 工具引用）

- [ ] **Step 1: 在 product_tools.go 的 registerProductTools 函数中追加 update_product, delete_product, get_current_user 三个 Tool 注册**

文件: `GoodNewsRingAgentSkills/internal/tools/product_tools.go`（在 `registerProductTools` 函数末尾追加）

```go
updateProductTool := mcp.NewTool("update_product",
	mcp.WithDescription("修改 GoodNewsRing 中已有产品的配置信息"),
	mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	mcp.WithString("name", mcp.Description("产品名称")),
	mcp.WithString("description", mcp.Description("产品描述")),
	mcp.WithString("github_repo", mcp.Description("GitHub 仓库地址")),
	mcp.WithString("homepage_url", mcp.Description("主页 URL")),
)
s.AddTool(updateProductTool, makeUpdateProductHandler(client))

deleteProductTool := mcp.NewTool("delete_product",
	mcp.WithDescription("删除 GoodNewsRing 中的产品（不可恢复）"),
	mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
)
s.AddTool(deleteProductTool, makeDeleteProductHandler(client))

getCurrentUserTool := mcp.NewTool("get_current_user",
	mcp.WithDescription("获取当前认证用户在 GoodNewsRing 中的身份信息和权限（用于确认身份、判断是否为管理员）"),
)
s.AddTool(getCurrentUserTool, makeGetCurrentUserHandler(client))
```

- [ ] **Step 2: 在 product_tools.go 中添加三个 Handler 实现**

文件: `GoodNewsRingAgentSkills/internal/tools/product_tools.go`（在文件末尾追加）

```go
func makeUpdateProductHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{}
		if v := request.GetString("name", ""); v != "" {
			payload["name"] = v
		}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}
		if v := request.GetString("github_repo", ""); v != "" {
			payload["github_repo"] = v
		}
		if v := request.GetString("homepage_url", ""); v != "" {
			payload["homepage_url"] = v
		}

		path := fmt.Sprintf("/api/products/%s", productID)
		body, status, err := client.Put(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新产品失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteProductHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s", productID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除产品失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetCurrentUserHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/user")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取用户信息失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 更新 using-goodnewsring SKILL.md — 完整工具列表**

文件: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`（替换工具列表部分为完整版本）

```markdown
## 可用工具（24 个）

### 指标管理
| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和历史趋势 |
| `create_metric` | 在产品下创建新指标 |
| `update_metric` | 修改指标配置 |
| `toggle_metric_status` | 启用/停用指标 |
| `report_metric` | 上报指标数据 |
| `trigger_pull` | 触发 HTTP Pull 拉取数据 |

### 告警管理
| 工具 | 用途 |
|------|------|
| `list_alerts` | 查看指标的告警规则 |
| `create_alert` | 创建告警规则 |
| `manage_alert` | 更新/启停/删除/测试告警 |

### 通知管理
| 工具 | 用途 |
|------|------|
| `create_notification` | 创建通知渠道配置 |
| `list_notifications` | 查看通知渠道列表 |
| `test_notification` | 测试通知渠道连通性 |

### 产品管理
| 工具 | 用途 |
|------|------|
| `list_products` | 查看用户的产品列表 |
| `get_product` | 查看产品详情 |
| `create_product` | 创建新产品 |
| `update_product` | 修改产品配置 |
| `delete_product` | 删除产品 |

### API Token 管理
| 工具 | 用途 |
|------|------|
| `list_api_tokens` | 查看当前用户的 API Token |
| `create_api_token` | 创建 scoped API Token |
| `manage_api_token` | 续期/停用/删除 Token |

### GitHub 集成
| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 获取 GitHub 仓库指标 |
| `list_github_tokens` | 查看 GitHub API Token |

### 大屏事件
| 工具 | 用途 |
|------|------|
| `list_screen_events` | 查看产品大屏事件 |
| `get_event_stats` | 查看事件统计 |

### 用户信息
| 工具 | 用途 |
|------|------|
| `get_current_user` | 获取当前用户身份和权限 |
```

- [ ] **Step 4: 更新 metric-monitoring SKILL.md — 添加新工具引用**

文件: `GoodNewsRingAgentSkills/skills/skills/metric-monitoring/SKILL.md`（在工具列表中追加）

在工具表格中追加三行：

```markdown
| `create_metric` | 在产品下创建新指标 |
| `update_metric` | 修改指标配置 |
| `toggle_metric_status` | 启用/停用指标 |
```

- [ ] **Step 5: 更新 product-management SKILL.md — 添加新工具引用**

文件: `GoodNewsRingAgentSkills/skills/skills/product-management/SKILL.md`（在工具列表中追加）

在工具表格中追加三行：

```markdown
| `update_product` | 修改产品配置 |
| `delete_product` | 删除产品 |
| `get_current_user` | 获取当前用户身份 |
```

- [ ] **Step 6: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 7: 质量门禁检查**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0
  - 无遗留 debug 语句
  - SKILL.md 中工具名与代码中 Tool 名一致

- [ ] **Step 8: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add update_product, delete_product, get_current_user; update all SKILL.md"`

---

## Self-Review Results

**Plan Type:** Feature

| # | Check | Result | Action Taken |
|---|-------|--------|-------------|
| 1 | Goal + Type + Scope + Risk? | PASS | — |
| 2 | Each Task has Depends on? | PASS | T1→None, T2→T1, T3→T1, T4→T1, T5→T2,3,4 |
| 3 | Each Task has 3-8 Steps? | PASS | T1:7, T2:5, T3:5, T4:5, T5:8 |
| 4 | No TBD/TODO/模糊描述? | PASS | — |
| 5 | 跨 Task 函数签名一致? | PASS | 统一使用 `makeXxxHandler(client *APIClient)` 模式 |
| 6 | 文件保存位置正确? | PASS | docs/superpowers/plans/ |
| 7 | 每个 Task 列出精确文件路径? | PASS | — |
| 8 | 新文件步骤包含完整代码? | PASS | api_token_tools.go, alert_tools.go 完整代码 |
| 9 | 修改步骤包含替换后完整函数? | PASS | — |
| 10 | 每个 Task 有验证命令? | PASS | go build + go vet |
| 11 | 无悬空引用? | PASS | register.go 调用与函数名一致 |
| 12 | 无 "add validation" 抽象指令? | PASS | — |

**Status:** ✅ ALL PASS

---

## Execution Selection

**Tasks:** 5
**Dependencies:** Yes (Task 2-4 depend on Task 1; Task 5 depends on Task 2-4)
**User Preference:** None
**Decision:** Subagent-Driven
**Reasoning:** 5 tasks with dependencies, fits subagent-driven pattern

---

## 新增 Tool 总览

本 Plan 新增 **11 个 Tool**，加上原有 13 个，总计 **24 个 Tool**：

| # | Tool Name | 优先级 | Task |
|---|-----------|--------|------|
| 14 | `create_metric` | P1 | Task 3 |
| 15 | `update_metric` | P2 | Task 3 |
| 16 | `toggle_metric_status` | P2 | Task 3 |
| 17 | `list_api_tokens` | P1 | Task 2 |
| 18 | `create_api_token` | P1 | Task 2 |
| 19 | `manage_api_token` | P1 | Task 2 |
| 20 | `list_alerts` | P2 | Task 4 |
| 21 | `create_alert` | P2 | Task 4 |
| 22 | `manage_alert` | P2 | Task 4 |
| 23 | `update_product` | P2 | Task 5 |
| 24 | `delete_product` | P2 | Task 5 |
| 25 | `get_current_user` | P2 | Task 5 |

**修正：** `send_notification` → `create_notification`（Task 1）

**覆盖度提升：** 原覆盖 ~17 端点 → 新覆盖 ~40 端点（~30% 端点数，但覆盖 Agent 90%+ 常用操作）