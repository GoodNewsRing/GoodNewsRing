# Full API Coverage: 补全 GoodNewsRing 所有能力到 MCP Skills

> **For agentic workers:** REQUIRED SUB-SKILL: `superpowers:subagent-driven-development`
> Steps use checkbox (`- [ ]`) syntax.

**Goal:** 将 GoodNewsRing API 服务器全部 ~70 个端点暴露为 MCP Tools，实现"系统所有能力都通过 Skills 暴露给 AI"的目标

**Architecture:** 当前 25 个 Tool 覆盖了核心 CRUD，缺失约 23 个 Tool 覆盖通知详情/记录、团队管理、邀请系统、消息系统、仪表盘设置、固定产品、Scraper、Webhook URL、认证刷新等。每个新 Tool 文件对应一个 API 类别，handler 模式与已有 Tool 完全一致：`mcp.NewTool` → `server.ToolHandlerFunc` → `client.Get/Post/Put/Delete/Patch`

**Tech Stack:** Go 1.23, github.com/mark3labs/mcp-go v0.32.0 (server.ToolHandlerFunc, request.RequireString/GetString/GetBool/GetFloat/GetInt)

**Scope:** Medium
**Risk:** Low

**Risks:**
- 新 Tool 的参数名可能与 API 实际字段不完全匹配 → 缓解：以 API handler 源码中的 JSON binding tag 为准
- 背景图上传端点需 multipart form-data → 缓解：该端点暂不实现，添加 TODO 注释

**Autonomy Level:** Full

---

### Task 1: 补全通知管理 Tools（5 个新 Tool）

**Depends on:** None
**Files:**
- Modify: `GoodNewsRingAgentSkills/internal/tools/notification_tools.go`

当前通知 Tools 只有 create/list/test，缺失：get/update/delete 通知配置 + test-config(不保存直接测试) + test-template(预览模板)

- [ ] **Step 1: 在 registerNotificationTools 中添加 5 个新 Tool 注册**

在 `registerNotificationTools` 函数末尾（testNotificationTool 之后）追加注册代码：

```go
	getNotificationTool := mcp.NewTool("get_notification",
		mcp.WithDescription("获取 GoodNewsRing 中单个通知渠道的详细配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(getNotificationTool, makeGetNotificationHandler(client))

	updateNotificationTool := mcp.NewTool("update_notification",
		mcp.WithDescription("修改 GoodNewsRing 中已有通知渠道的配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
		mcp.WithString("name", mcp.Description("通知配置名称")),
		mcp.WithString("channel_type", mcp.Description("通知渠道类型")),
		mcp.WithString("config", mcp.Description("渠道配置 JSON")),
		mcp.WithString("title_template", mcp.Description("通知标题模板")),
		mcp.WithString("content_template", mcp.Description("通知内容模板")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用")),
	)
	s.AddTool(updateNotificationTool, makeUpdateNotificationHandler(client))

	deleteNotificationTool := mcp.NewTool("delete_notification",
		mcp.WithDescription("删除 GoodNewsRing 中的通知渠道配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(deleteNotificationTool, makeDeleteNotificationHandler(client))

	testNotificationConfigTool := mcp.NewTool("test_notification_config",
		mcp.WithDescription("测试通知渠道配置但不保存。用于验证配置是否正确后再创建"),
		mcp.WithString("channel_type", mcp.Required(), mcp.Description("通知渠道类型")),
		mcp.WithString("config", mcp.Required(), mcp.Description("渠道配置 JSON")),
	)
	s.AddTool(testNotificationConfigTool, makeTestNotificationConfigHandler(client))

	previewTemplateTool := mcp.NewTool("preview_notification_template",
		mcp.WithDescription("预览渲染后的通知模板内容，可传入变量值查看最终效果"),
		mcp.WithString("title_template", mcp.Description("标题模板")),
		mcp.WithString("content_template", mcp.Description("内容模板")),
		mcp.WithString("product_name", mcp.Description("产品名称变量")),
		mcp.WithString("metric_name", mcp.Description("指标名称变量")),
		mcp.WithString("old_value", mcp.Description("旧值变量")),
		mcp.WithString("new_value", mcp.Description("新值变量")),
		mcp.WithString("unit", mcp.Description("单位变量")),
	)
	s.AddTool(previewTemplateTool, makePreviewTemplateHandler(client))
```

- [ ] **Step 2: 在文件末尾追加 5 个 handler 函数**

```go
func makeGetNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{}
		if v := request.GetString("name", ""); v != "" {
			payload["name"] = v
		}
		if v := request.GetString("channel_type", ""); v != "" {
			payload["type"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
		}
		if v := request.GetString("title_template", ""); v != "" {
			payload["title_template"] = v
		}
		if v := request.GetString("content_template", ""); v != "" {
			payload["content_template"] = v
		}
		if v := request.GetBool("enabled", false); v {
			payload["enabled"] = v
		}
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Put(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTestNotificationConfigHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		config, err := request.RequireString("config")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"type": channelType, "config": config}
		body, status, err := client.Post("/api/notifications/test-config", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("测试通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makePreviewTemplateHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		payload := map[string]any{}
		if v := request.GetString("title_template", ""); v != "" {
			payload["title_template"] = v
		}
		if v := request.GetString("content_template", ""); v != "" {
			payload["content_template"] = v
		}
		if v := request.GetString("product_name", ""); v != "" {
			payload["product_name"] = v
		}
		if v := request.GetString("metric_name", ""); v != "" {
			payload["metric_name"] = v
		}
		if v := request.GetString("old_value", ""); v != "" {
			payload["old_value"] = v
		}
		if v := request.GetString("new_value", ""); v != "" {
			payload["new_value"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		body, status, err := client.Post("/api/notifications/test-template", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("预览模板失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./... && go vet ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add notification get/update/delete/test-config/preview-template tools"`

---

### Task 2: 创建通知记录 + 指标补充 Tools（5 个新 Tool）

**Depends on:** None
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/notification_record_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/metric_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`

通知记录覆盖 3 个端点，指标补充 2 个缺失端点（delete_metric, sync_github）

- [ ] **Step 1: 创建 notification_record_tools.go**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNotificationRecordTools(s *server.MCPServer, client *APIClient) {
	listRecordsTool := mcp.NewTool("list_notification_records",
		mcp.WithDescription("查询指定通知渠道的发送记录，支持分页和状态过滤"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
		mcp.WithNumber("page", mcp.Description("页码，默认 1")),
		mcp.WithNumber("page_size", mcp.Description("每页数量，默认 20")),
		mcp.WithString("status", mcp.Description("状态过滤：success / failed")),
		mcp.WithString("start_time", mcp.Description("开始时间（RFC3339）")),
		mcp.WithString("end_time", mcp.Description("结束时间（RFC3339）")),
	)
	s.AddTool(listRecordsTool, makeListNotificationRecordsHandler(client))

	getRecordStatsTool := mcp.NewTool("get_notification_stats",
		mcp.WithDescription("查询指定通知渠道的发送统计（成功率、失败率等）"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(getRecordStatsTool, makeGetNotificationStatsHandler(client))

	getRecordTool := mcp.NewTool("get_notification_record",
		mcp.WithDescription("获取单条通知发送记录的详情"),
		mcp.WithString("record_id", mcp.Required(), mcp.Description("记录 ID")),
	)
	s.AddTool(getRecordTool, makeGetNotificationRecordHandler(client))
}

func makeListNotificationRecordsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s/records", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知记录失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetNotificationStatsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s/stats", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知统计失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetNotificationRecordHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		recordID, err := request.RequireString("record_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notification-records/%s", recordID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取通知记录详情失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 在 metric_tools.go 的 registerMetricTools 末尾追加 delete_metric 和 sync_github 注册**

```go
	deleteMetricTool := mcp.NewTool("delete_metric",
		mcp.WithDescription("删除 GoodNewsRing 中的指标及其所有历史数据"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	)
	s.AddTool(deleteMetricTool, makeDeleteMetricHandler(client))

	syncGithubTool := mcp.NewTool("sync_github_metric",
		mcp.WithDescription("手动触发 GitHub 类型指标的 GitHub 数据同步"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("GitHub 类型的指标 ID")),
	)
	s.AddTool(syncGithubTool, makeSyncGithubHandler(client))

	getProductMetricsHistoryTool := mcp.NewTool("get_product_metrics_history",
		mcp.WithDescription("查询 GoodNewsRing 中指定产品所有指标的历史数据"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithNumber("days", mcp.Description("历史数据天数，默认 30")),
	)
	s.AddTool(getProductMetricsHistoryTool, makeGetProductMetricsHistoryHandler(client))
```

- [ ] **Step 3: 在 metric_tools.go 末尾追加 3 个 handler 函数**

```go
func makeDeleteMetricHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/metrics/%s", metricID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除指标失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeSyncGithubHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/metrics/%s/sync-github", metricID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("同步 GitHub 数据失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetProductMetricsHistoryHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		days := request.GetInt("days", 30)
		path := fmt.Sprintf("/api/products/%s/metrics/history?days=%d", productID, days)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询产品指标历史失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 4: 更新 register.go — 添加 registerNotificationRecordTools**

在 `registerAlertTools(s, client)` 之后追加：

```go
registerNotificationRecordTools(s, client)
```

- [ ] **Step 5: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./... && go vet ./...`
Expected:
  - Exit code: 0

- [ ] **Step 6: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add notification_record tools, delete_metric, sync_github, product_metrics_history"`

---

### Task 3: 创建产品团队 + 邀请 Tools（4 个新 Tool）

**Depends on:** None
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/team_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`

产品团队覆盖：成员列表/添加/移除 + Webhook URL。邀请覆盖：创建/列表/接受/拒绝/取消 + 查看详情。合并为 manage_invitation 多操作 Tool。

- [ ] **Step 1: 创建 team_tools.go**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerTeamTools(s *server.MCPServer, client *APIClient) {
	listMembersTool := mcp.NewTool("list_product_members",
		mcp.WithDescription("查询 GoodNewsRing 中指定产品的成员列表"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(listMembersTool, makeListMembersHandler(client))

	addMemberTool := mcp.NewTool("add_product_member",
		mcp.WithDescription("向 GoodNewsRing 产品添加成员（需要产品 Owner 权限）"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("user_id", mcp.Required(), mcp.Description("用户 ID")),
		mcp.WithString("role", mcp.Required(), mcp.Description("角色：owner / admin / member")),
	)
	s.AddTool(addMemberTool, makeAddMemberHandler(client))

	removeMemberTool := mcp.NewTool("remove_product_member",
		mcp.WithDescription("从 GoodNewsRing 产品中移除成员（需要产品 Owner 权限）"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("member_id", mcp.Required(), mcp.Description("成员 ID")),
	)
	s.AddTool(removeMemberTool, makeRemoveMemberHandler(client))

	getWebhookURLTool := mcp.NewTool("get_product_webhook_url",
		mcp.WithDescription("获取产品的 GitHub Webhook URL，用于配置 GitHub 仓库的 Webhook 推送"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(getWebhookURLTool, makeGetWebhookURLHandler(client))

	manageInvitationTool := mcp.NewTool("manage_invitation",
		mcp.WithDescription("管理产品邀请：create（创建邀请）/ list（查看邀请列表）/ get（查看邀请详情）/ accept（接受邀请）/ reject（拒绝邀请）/ cancel（取消邀请）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作类型：create / list / get / accept / reject / cancel")),
		mcp.WithString("product_id", mcp.Description("产品 ID（create/list 时必填）")),
		mcp.WithString("invitation_id", mcp.Description("邀请 ID（cancel 时使用）或 UUID（get/accept/reject 时使用）")),
		mcp.WithString("invitee_email", mcp.Description("被邀请人邮箱（create 时必填）")),
		mcp.WithString("role", mcp.Description("邀请角色（create 时使用）：owner / admin / member")),
		mcp.WithString("message", mcp.Description("邀请消息（create 时可选）")),
	)
	s.AddTool(manageInvitationTool, makeManageInvitationHandler(client))
}

func makeListMembersHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/members", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询成员列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeAddMemberHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		userID, err := request.RequireString("user_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		role, err := request.RequireString("role")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"user_id": userID, "role": role}
		path := fmt.Sprintf("/api/products/%s/members", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("添加成员失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeRemoveMemberHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		memberID, err := request.RequireString("member_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/members/%s", productID, memberID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("移除成员失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetWebhookURLHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/webhook-url", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取 Webhook URL 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageInvitationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "create":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			inviteeEmail, err := request.RequireString("invitee_email")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			role, err := request.RequireString("role")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			payload := map[string]any{"invitee_email": inviteeEmail, "role": role}
			if v := request.GetString("message", ""); v != "" {
				payload["message"] = v
			}
			path := fmt.Sprintf("/api/products/%s/invitations", productID)
			body, status, err = client.Post(path, payload)
		case "list":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/invitations", productID)
			body, status, err = client.Get(path)
		case "get":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s", invitationID)
			body, status, err = client.Get(path)
		case "accept":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s/accept", invitationID)
			body, status, err = client.Post(path, nil)
		case "reject":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s/reject", invitationID)
			body, status, err = client.Post(path, nil)
		case "cancel":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s", invitationID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 create/list/get/accept/reject/cancel", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理邀请失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 更新 register.go — 添加 registerTeamTools**

在 `registerNotificationRecordTools(s, client)` 之后追加：

```go
registerTeamTools(s, client)
```

- [ ] **Step 3: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./... && go vet ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add team management, invitation, webhook_url tools"`

---

### Task 4: 创建消息 + 仪表盘 + 固定产品 Tools（5 个新 Tool）

**Depends on:** None
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/message_tools.go`
- Create: `GoodNewsRingAgentSkills/internal/tools/dashboard_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`

消息系统：列表/未读数/标记已读/删除。仪表盘：统计概览 + 设置CRUD。固定产品：固定/取消/列表/排序。

- [ ] **Step 1: 创建 message_tools.go**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMessageTools(s *server.MCPServer, client *APIClient) {
	listMessagesTool := mcp.NewTool("list_messages",
		mcp.WithDescription("查询当前用户的消息列表，支持分页和状态过滤"),
		mcp.WithNumber("page", mcp.Description("页码，默认 1")),
		mcp.WithNumber("page_size", mcp.Description("每页数量，默认 20")),
		mcp.WithString("status", mcp.Description("消息状态过滤")),
	)
	s.AddTool(listMessagesTool, makeListMessagesHandler(client))

	getUnreadCountTool := mcp.NewTool("get_unread_message_count",
		mcp.WithDescription("查询当前用户的未读消息数量"),
	)
	s.AddTool(getUnreadCountTool, makeGetUnreadCountHandler(client))

	manageMessageTool := mcp.NewTool("manage_message",
		mcp.WithDescription("管理消息：read（标记已读）/ read-all（全部已读）/ delete（删除）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：read / read-all / delete")),
		mcp.WithString("message_id", mcp.Description("消息 ID（read/delete 时必填）")),
	)
	s.AddTool(manageMessageTool, makeManageMessageHandler(client))
}

func makeListMessagesHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/messages")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询消息列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetUnreadCountHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/messages/unread-count")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询未读数量失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageMessageHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "read":
			messageID, err := request.RequireString("message_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/messages/%s/read", messageID)
			body, status, err = client.Put(path, nil)
		case "read-all":
			body, status, err = client.Put("/api/messages/read-all", nil)
		case "delete":
			messageID, err := request.RequireString("message_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/messages/%s", messageID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 read/read-all/delete", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理消息失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 创建 dashboard_tools.go**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerDashboardTools(s *server.MCPServer, client *APIClient) {
	getDashboardStatsTool := mcp.NewTool("get_dashboard_stats",
		mcp.WithDescription("获取 GoodNewsRing 仪表盘统计概览（产品数、活跃指标数、团队成员数、月增长、最近活动）"),
	)
	s.AddTool(getDashboardStatsTool, makeGetDashboardStatsHandler(client))

	getDashboardSettingsTool := mcp.NewTool("get_dashboard_settings",
		mcp.WithDescription("获取产品的大屏显示设置（语音、主题、刷新频率、通知等）"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(getDashboardSettingsTool, makeGetDashboardSettingsHandler(client))

	updateDashboardSettingsTool := mcp.NewTool("update_dashboard_settings",
		mcp.WithDescription("修改产品的大屏显示设置"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("settings", mcp.Required(), mcp.Description("设置 JSON（voice、theme、refresh_interval 等）")),
	)
	s.AddTool(updateDashboardSettingsTool, makeUpdateDashboardSettingsHandler(client))

	resetDashboardSettingsTool := mcp.NewTool("reset_dashboard_settings",
		mcp.WithDescription("重置产品的大屏显示设置为默认值"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(resetDashboardSettingsTool, makeResetDashboardSettingsHandler(client))

	deleteBackgroundImageTool := mcp.NewTool("delete_dashboard_background",
		mcp.WithDescription("删除产品大屏的自定义背景图片"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(deleteBackgroundImageTool, makeDeleteBackgroundImageHandler(client))

	managePinnedProductTool := mcp.NewTool("manage_pinned_product",
		mcp.WithDescription("管理产品固定：pin（固定到导航）/ unpin（取消固定）/ status（查看固定状态）/ list（查看所有固定产品）/ reorder（调整固定顺序）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：pin / unpin / status / list / reorder")),
		mcp.WithString("product_id", mcp.Description("产品 ID（pin/unpin/status 时必填）")),
		mcp.WithString("product_orders", mcp.Description("排序 JSON 数组（reorder 时必填），格式：[{\"product_id\":\"...\",\"order\":1}]")),
	)
	s.AddTool(managePinnedProductTool, makeManagePinnedProductHandler(client))
}

func makeGetDashboardStatsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/dashboard/stats")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取仪表盘统计失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/dashboard/settings", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		settings, err := request.RequireString("settings")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/dashboard/settings", productID)
		body, status, err := client.Put(path, map[string]any{"settings": settings})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeResetDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/dashboard/settings/reset", productID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("重置仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteBackgroundImageHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/dashboard/background-image", productID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除背景图片失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManagePinnedProductHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "pin":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin", productID)
			body, status, err = client.Post(path, nil)
		case "unpin":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin", productID)
			body, status, err = client.Delete(path)
		case "status":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin-status", productID)
			body, status, err = client.Get(path)
		case "list":
			body, status, err = client.Get("/api/pinned-products")
		case "reorder":
			productOrders, err := request.RequireString("product_orders")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			body, status, err = client.Put("/api/pinned-products/order", map[string]any{"product_orders": productOrders})
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 pin/unpin/status/list/reorder", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理固定产品失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 更新 register.go — 添加 registerMessageTools 和 registerDashboardTools**

在 `registerTeamTools(s, client)` 之后追加：

```go
registerMessageTools(s, client)
registerDashboardTools(s, client)
```

- [ ] **Step 4: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./... && go vet ./...`
Expected:
  - Exit code: 0

- [ ] **Step 5: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add message, dashboard, pinned_product tools"`

---

### Task 5: 创建辅助 Tools — Scraper + 安全 + 认证刷新（3 个新 Tool）

**Depends on:** None
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/scraper_tools.go`
- Modify: `GoodNewsRingAgentSkills/internal/tools/product_tools.go` (添加 renew_token)
- Modify: `GoodNewsRingAgentSkills/internal/tools/register.go`

Scraper：HTML 抓取调试。安全：URL 安全校验。认证：Token 刷新。

- [ ] **Step 1: 创建 scraper_tools.go**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerScraperTools(s *server.MCPServer, client *APIClient) {
	debugScraperTool := mcp.NewTool("debug_scraper",
		mcp.WithDescription("调试 HTML 抓取器配置，测试 XPath 或 CSS 选择器能否从指定 URL 提取数据"),
		mcp.WithString("url", mcp.Required(), mcp.Description("目标网页 URL")),
		mcp.WithString("selector_type", mcp.Required(), mcp.Description("选择器类型：xpath / css")),
		mcp.WithString("selector", mcp.Required(), mcp.Description("选择器表达式")),
		mcp.WithString("text_processing", mcp.Description("文本处理方式")),
		mcp.WithString("regex_pattern", mcp.Description("正则表达式（从提取结果中进一步匹配）")),
	)
	s.AddTool(debugScraperTool, makeDebugScraperHandler(client))

	validateURLTool := mcp.NewTool("validate_url_security",
		mcp.WithDescription("校验 URL 安全性，检查是否为私有 IP、危险端口、SSRF 风险"),
		mcp.WithString("url", mcp.Required(), mcp.Description("需要校验的 URL")),
	)
	s.AddTool(validateURLTool, makeValidateURLHandler(client))
}

func makeDebugScraperHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, err := request.RequireString("url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		selectorType, err := request.RequireString("selector_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		selector, err := request.RequireString("selector")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"url": url, "selector_type": selectorType, "selector": selector}
		if v := request.GetString("text_processing", ""); v != "" {
			payload["text_processing"] = v
		}
		if v := request.GetString("regex_pattern", ""); v != "" {
			payload["regex_pattern"] = v
		}
		body, status, err := client.Post("/api/scraper/debug", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("调试抓取器失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeValidateURLHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, err := request.RequireString("url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"url": url}
		body, status, err := client.Post("/api/security/validate-url", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("校验 URL 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 在 product_tools.go 的 registerProductTools 中追加 renew_user_token 注册**

在 `getCurrentUserTool` 注册之后追加：

```go
	renewUserTokenTool := mcp.NewTool("renew_user_token",
		mcp.WithDescription("重新生成当前用户的 API Token"),
	)
	s.AddTool(renewUserTokenTool, makeRenewUserTokenHandler(client))
```

- [ ] **Step 3: 在 product_tools.go 末尾追加 handler**

```go
func makeRenewUserTokenHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Post("/api/user/renew-token", nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("重新生成 Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 4: 更新 register.go — 添加 registerScraperTools**

在 `registerDashboardTools(s, client)` 之后追加：

```go
registerScraperTools(s, client)
```

- [ ] **Step 5: 验证编译**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./... && go vet ./...`
Expected:
  - Exit code: 0

- [ ] **Step 6: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(tools): add scraper, url_security, renew_user_token tools"`

---

### Task 6: 更新所有 SKILL.md 文档 — 反映完整工具集

**Depends on:** Task 1, 2, 3, 4, 5
**Files:**
- Modify: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/notification-records/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/team-management/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/messaging/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/dashboard-config/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/scraper-debug/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/alert-management/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/token-management/SKILL.md`

- [ ] **Step 1: 更新 using-goodnewsring/SKILL.md — 列出全部 ~48 个工具**

更新主 SKILL.md，增加新的工具类别表格：通知记录、团队管理、邀请、消息、仪表盘、固定产品、Scraper、安全。将工具总数从 24 更新到 ~48。

- [ ] **Step 2: 创建 7 个新 Skill 目录和 SKILL.md**

每个新 Skill 包含：frontmatter（name, description, triggers）+ 可用工具表格 + 执行步骤。

- notification-records: list_notification_records, get_notification_stats, get_notification_record
- team-management: list_product_members, add_product_member, remove_product_member, manage_invitation, get_product_webhook_url
- messaging: list_messages, get_unread_message_count, manage_message
- dashboard-config: get_dashboard_stats, get/update/reset_dashboard_settings, delete_dashboard_background, manage_pinned_product
- scraper-debug: debug_scraper, validate_url_security
- alert-management: list_alerts, create_alert, manage_alert
- token-management: list_api_tokens, create_api_token, manage_api_token, renew_user_token

- [ ] **Step 3: 验证**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**
Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat(skills): add 7 new SKILL.md files and update master skill to cover all 48 tools"`
