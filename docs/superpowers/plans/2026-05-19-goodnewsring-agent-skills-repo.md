# GoodNewsRing Agent Skills 仓库 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: `superpowers:subagent-driven-development`
> Steps use checkbox (`- [ ]`) syntax.

**Goal:** 创建独立仓库 `GoodNewsRingAgentSkills`，包含 MCP Server（Go）+ Skills Plugin，将 GoodNewsRing 平台的全部核心能力封装为 Agent 可调用的 Skills

**Architecture:** Agent 收到任务 → 匹配 GoodNewsRing Skill → Skill 引导 Claude 调用 MCP 工具 → MCP Server 转发请求到 GoodNewsRing API（JWT 认证） → 返回结构化结果。MCP Server 内部维护 JWT Token 生命周期（登录→刷新→过期重登），Skills 层提供业务上下文和触发条件。

**Tech Stack:** Go 1.23, github.com/mark3labs/mcp-go (MCP SDK), net/http (API Client), Claude Code Skills Plugin (ES Module)

**Scope:** Large
**Risk:** Medium

**Risks:**
- JWT 认证流程在无浏览器环境下需要 GitHub Personal Token 模拟登录 → 缓解：MCP Server 支持 `GITHUB_PERSONAL_ACCESS_TOKEN` 环境变量，通过 GitHub API 验证后签发 JWT
- 大部分 API 端点只支持 JWT Session Auth，不支持 API Token → 缓解：MCP Server 封装 JWT 获取流程，对 Agent 透明
- Skills 触发条件可能与 superpowers-auto 其他 Skill 冲突 → 缓解：description 精确限定 `goodnewsring` 上下文
- MCP Server 二进制需要预编译 → 缓解：提供 `go install` 一键安装 + Makefile

**Autonomy Level:** Full

---

### Task 1: 创建仓库骨架和 Go 项目结构

**Depends on:** None
**Files:**
- Create: `GoodNewsRingAgentSkills/go.mod`
- Create: `GoodNewsRingAgentSkills/cmd/mcp-server/main.go`
- Create: `GoodNewsRingAgentSkills/internal/config/config.go`
- Create: `GoodNewsRingAgentSkills/Makefile`
- Create: `GoodNewsRingAgentSkills/.gitignore`
- Create: `GoodNewsRingAgentSkills/README.md`

- [ ] **Step 1: 创建仓库目录并初始化 Go Module**

```bash
mkdir -p /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills
cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills
git init
```

- [ ] **Step 2: 创建 go.mod — 定义 Go 模块**

```text
module github.com/GoodNewsRing/GoodNewsRingAgentSkills

go 1.23.0

require github.com/mark3labs/mcp-go v0.32.0
```

- [ ] **Step 3: 创建 internal/config/config.go — 环境变量配置**

```go
package config

import (
	"fmt"
	"os"
)

type Config struct {
	ApiServerURL            string
	GitHubPersonalToken     string
	APIToken                string
	AuthMode                string
}

func Load() (*Config, error) {
	apiURL := os.Getenv("GOODNEWSRING_API_URL")
	if apiURL == "" {
		apiURL = "https://api.goodnewsring.online"
	}

	githubToken := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
	apiToken := os.Getenv("GOODNEWSRING_API_TOKEN")

	authMode := "jwt"
	if apiToken != "" {
		authMode = "api_token"
	} else if githubToken != "" {
		authMode = "github"
	} else {
		return nil, fmt.Errorf("either GITHUB_PERSONAL_ACCESS_TOKEN or GOODNEWSRING_API_TOKEN must be set")
	}

	return &Config{
		ApiServerURL:        apiURL,
		GitHubPersonalToken: githubToken,
		APIToken:            apiToken,
		AuthMode:            authMode,
	}, nil
}
```

- [ ] **Step 4: 创建 cmd/mcp-server/main.go — MCP Server 入口骨架**

```go
package main

import (
	"context"
	"fmt"

	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/config"
	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/tools"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	s := server.NewMCPServer(
		"GoodNewsRing",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
		server.WithInstructions(
			"GoodNewsRing is a metrics monitoring and notification platform. "+
				"Use these tools to query metrics, report data, send notifications, "+
				"fetch GitHub repository data, and manage products.",
		),
	)

	client := tools.NewAPIClient(cfg)
	tools.RegisterAll(s, client)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 5: 创建 Makefile — 构建和安装命令**

```makefile
.PHONY: build install clean

BINARY=goodnewsring-mcp-server
BUILD_DIR=./bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/mcp-server

install: build
	cp $(BUILD_DIR)/$(BINARY) /usr/local/bin/

clean:
	rm -rf $(BUILD_DIR)
```

- [ ] **Step 6: 创建 .gitignore**

```text
bin/
*.exe
.env
```

- [ ] **Step 7: 验证项目结构**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && ls -la && cat go.mod`
Expected:
  - Exit code: 0
  - Output contains: "GoodNewsRingAgentSkills"
  - 目录结构包含 cmd/、internal/、Makefile

- [ ] **Step 8: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: initialize GoodNewsRingAgentSkills repository with Go project skeleton"`

---

### Task 2: 创建 API Client — 封装 GoodNewsRing API 认证和请求

**Depends on:** Task 1
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/api_client.go`

- [ ] **Step 1: 创建 api_client.go — JWT 认证 + API 请求客户端**

```go
package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/config"
)

type APIClient struct {
	baseURL     string
	httpClient  *http.Client
	cfg         *config.Config
	jwtToken    string
	tokenExpiry time.Time
}

func NewAPIClient(cfg *config.Config) *APIClient {
	return &APIClient{
		baseURL: strings.TrimRight(cfg.ApiServerURL, "/"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		cfg: cfg,
	}
}

func (c *APIClient) ensureToken() error {
	if c.jwtToken != "" && time.Now().Before(c.tokenExpiry) {
		return nil
	}

	switch c.cfg.AuthMode {
	case "api_token":
		return nil
	case "github":
		return c.loginWithGitHub()
	default:
		return fmt.Errorf("no valid auth mode")
	}
}

func (c *APIClient) loginWithGitHub() error {
	reqBody := map[string]string{
		"access_token": c.cfg.GitHubPersonalToken,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/auth/github/token",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("github auth request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("github auth failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	c.jwtToken = result.Token
	c.tokenExpiry = time.Now().Add(23 * time.Hour)
	return nil
}

func (c *APIClient) DoRequest(method, path string, payload any) ([]byte, int, error) {
	if err := c.ensureToken(); err != nil {
		return nil, 0, fmt.Errorf("auth failed: %w", err)
	}

	var bodyReader io.Reader
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal payload: %w", err)
		}
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	if c.cfg.AuthMode == "api_token" {
		req.Header.Set("X-API-Token", c.cfg.APIToken)
	} else {
		req.Header.Set("Authorization", "Bearer "+c.jwtToken)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

func (c *APIClient) Get(path string) ([]byte, int, error) {
	return c.DoRequest("GET", path, nil)
}

func (c *APIClient) Post(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("POST", path, payload)
}

func (c *APIClient) Put(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("PUT", path, payload)
}

func (c *APIClient) Delete(path string) ([]byte, int, error) {
	return c.DoRequest("DELETE", path, nil)
}
```

- [ ] **Step 2: 验证 API Client 编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./internal/tools/`
Expected:
  - Exit code: 0

- [ ] **Step 3: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: add API client with JWT and token auth support"`

---

### Task 3: 注册 MCP Tools — 指标查询和上报工具

**Depends on:** Task 2
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/register.go`
- Create: `GoodNewsRingAgentSkills/internal/tools/metric_tools.go`

- [ ] **Step 1: 创建 register.go — 工具注册入口**

```go
package tools

import (
	"github.com/mark3labs/mcp-go/server"
)

func RegisterAll(s *server.MCPServer, client *APIClient) {
	registerMetricTools(s, client)
	registerNotificationTools(s, client)
	registerGitHubTools(s, client)
	registerProductTools(s, client)
	registerScreenEventTools(s, client)
}
```

- [ ] **Step 2: 创建 metric_tools.go — 指标查询和上报工具**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMetricTools(s *server.MCPServer, client *APIClient) {
	queryMetricsTool := mcp.NewTool("query_metrics",
		mcp.WithDescription("查询 GoodNewsRing 中的指标数据和历史趋势。可按产品查询所有指标，或查询单个指标的详细信息。"),
		mcp.WithString("product_id",
			mcp.Description("产品 ID（查询产品下所有指标时使用）"),
		),
		mcp.WithString("metric_id",
			mcp.Description("指标 ID（查询单个指标详情时使用）"),
		),
		mcp.WithBoolean("include_history",
			mcp.Description("是否包含历史数据"),
		),
		mcp.WithNumber("history_days",
			mcp.Description("历史天数，默认 30"),
		),
	)
	s.AddTool(queryMetricsTool, makeQueryMetricsHandler(client))

	reportMetricTool := mcp.NewTool("report_metric",
		mcp.WithDescription("向 GoodNewsRing 上报指标数据。当指标值变化时会自动触发通知。"),
		mcp.WithString("metric_id",
			mcp.Required(),
			mcp.Description("指标 ID"),
		),
		mcp.WithNumber("value",
			mcp.Required(),
			mcp.Description("当前值"),
		),
		mcp.WithString("timestamp",
			mcp.Description("时间戳（ISO 8601），可选，默认当前时间"),
		),
	)
	s.AddTool(reportMetricTool, makeReportMetricHandler(client))

	triggerPullTool := mcp.NewTool("trigger_pull",
		mcp.WithDescription("触发 GoodNewsRing 的 HTTP Pull 操作，从外部 API 拉取最新的指标数据。"),
		mcp.WithString("metric_id",
			mcp.Required(),
			mcp.Description("指标 ID（类型为 http_api pull 模式的指标）"),
		),
	)
	s.AddTool(triggerPullTool, makeTriggerPullHandler(client))
}

func makeQueryMetricsHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID := request.GetString("metric_id", "")
		productID := request.GetString("product_id", "")
		includeHistory := request.GetBool("include_history", false)
		historyDays := request.GetInt("history_days", 30)

		if metricID != "" {
			path := fmt.Sprintf("/api/metrics/%s", metricID)
			body, status, err := client.Get(path)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("查询指标失败: %v", err)), nil
			}
			if status != 200 {
				return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
			}

			result := string(body)

			if includeHistory {
				histBody, histStatus, histErr := client.Get(fmt.Sprintf("/api/metrics/%s/history?days=%d", metricID, historyDays))
				if histErr == nil && histStatus == 200 {
					result = fmt.Sprintf(`{"metric":%s,"history":%s}`, body, histBody)
				}
			}

			return mcp.NewToolResultText(result), nil
		}

		if productID != "" {
			path := fmt.Sprintf("/api/products/%s/metrics", productID)
			body, status, err := client.Get(path)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("查询产品指标失败: %v", err)), nil
			}
			if status != 200 {
				return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
			}
			return mcp.NewToolResultText(string(body)), nil
		}

		return mcp.NewToolResultError("必须提供 metric_id 或 product_id 参数"), nil
	}
}

func makeReportMetricHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		value, err := request.RequireFloat("value")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		timestamp := request.GetString("timestamp", "")

		payload := map[string]any{"value": value}
		if timestamp != "" {
			payload["timestamp"] = timestamp
		}

		path := fmt.Sprintf("/api/metrics/%s/report", metricID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("上报指标失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTriggerPullHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/metrics/%s/trigger-pull", metricID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("触发 Pull 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./internal/tools/`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: add metric query, report, and trigger-pull MCP tools"`

---

### Task 4: 注册 MCP Tools — 通知推送和 GitHub 工具

**Depends on:** Task 2
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/notification_tools.go`
- Create: `GoodNewsRingAgentSkills/internal/tools/github_tools.go`

- [ ] **Step 1: 创建 notification_tools.go — 多渠道通知推送工具**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNotificationTools(s *server.MCPServer, client *APIClient) {
	sendNotificationTool := mcp.NewTool("send_notification",
		mcp.WithDescription("通过 GoodNewsRing 向指定渠道发送通知。支持 9 种渠道：钉钉(dingtalk)、企业微信(wecom)、飞书(feishu)、邮件(email)、Telegram(telegram)、Slack(slack)、Discord(discord)、Server酱(serverchan)、自定义Webhook(webhook)。"),
		mcp.WithString("product_id",
			mcp.Required(),
			mcp.Description("产品 ID"),
		),
		mcp.WithString("channel_type",
			mcp.Required(),
			mcp.Description("通知渠道类型"),
			mcp.Enum("dingtalk", "wecom", "feishu", "email", "telegram", "slack", "discord", "serverchan", "webhook"),
		),
		mcp.WithString("title",
			mcp.Required(),
			mcp.Description("通知标题"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("通知内容（支持 Markdown）"),
		),
	)
	s.AddTool(sendNotificationTool, makeSendNotificationHandler(client))

	listNotificationsTool := mcp.NewTool("list_notifications",
		mcp.WithDescription("查询产品下已配置的通知渠道列表。"),
		mcp.WithString("product_id",
			mcp.Required(),
			mcp.Description("产品 ID"),
		),
	)
	s.AddTool(listNotificationsTool, makeListNotificationsHandler(client))

	testNotificationTool := mcp.NewTool("test_notification",
		mcp.WithDescription("测试产品下指定通知渠道的连通性。会发送一条测试消息。"),
		mcp.WithString("notification_id",
			mcp.Required(),
			mcp.Description("通知配置 ID"),
		),
	)
	s.AddTool(testNotificationTool, makeTestNotificationHandler(client))
}

func makeSendNotificationHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		title, err := request.RequireString("title")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		content, err := request.RequireString("content")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"type": channelType,
			"title_template": title,
			"content_template": content,
		}

		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("发送通知失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("通知已通过 %s 渠道发送", channelType)), nil
	}
}

func makeListNotificationsHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTestNotificationHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/notifications/%s/test", notificationID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("测试通知失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 2: 创建 github_tools.go — GitHub 仓库数据工具**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerGitHubTools(s *server.MCPServer, client *APIClient) {
	fetchGitHubTool := mcp.NewTool("fetch_github_repo",
		mcp.WithDescription("获取 GitHub 仓库的指标数据（Star、Fork、Issue、PR 数量）。首次查询会从 GitHub 拉取最新数据。"),
		mcp.WithString("repo_full_name",
			mcp.Required(),
			mcp.Description("仓库全名，格式: owner/repo"),
		),
		mcp.WithBoolean("include_history",
			mcp.Description("是否包含历史趋势数据"),
		),
	)
	s.AddTool(fetchGitHubTool, makeFetchGitHubHandler(client))

	listGitHubTokensTool := mcp.NewTool("list_github_tokens",
		mcp.WithDescription("查询已配置的 GitHub API Token 列表及其速率限制状态。"),
	)
	s.AddTool(listGitHubTokensTool, makeListGitHubTokensHandler(client))
}

func makeFetchGitHubHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoFullName, err := request.RequireString("repo_full_name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		includeHistory := request.GetBool("include_history", false)

		payload := map[string]string{"full_name": repoFullName}
		body, status, err := client.Post("/api/github/fetch", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取 GitHub 数据失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		result := string(body)

		if includeHistory {
			histBody, histStatus, histErr := client.Get(fmt.Sprintf("/api/github/repos/by-name/%s/history", repoFullName))
			if histErr == nil && histStatus == 200 {
				result = fmt.Sprintf(`{"repo":%s,"history":%s}`, body, histBody)
			}
		}

		return mcp.NewToolResultText(result), nil
	}
}

func makeListGitHubTokensHandler(client *APIClient) mcp.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/github-api-tokens")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询 GitHub Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		return mcp.NewToolResultText(string(body)), nil
	}
}
```

- [ ] **Step 3: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./internal/tools/`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: add notification and GitHub MCP tools"`

---

### Task 5: 注册 MCP Tools — 产品管理和大屏事件工具

**Depends on:** Task 2
**Files:**
- Create: `GoodNewsRingAgentSkills/internal/tools/product_tools.go`
- Create: `GoodNewsRingAgentSkills/internal/tools/screen_event_tools.go`

- [ ] **Step 1: 创建 product_tools.go — 产品管理工具**

```go
package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerProductTools(s *server.MCPServer, client *APIClient) {
	listProductsTool := mcp.NewTool("list_products",
			mcp.WithDescription("查询当前用户在 GoodNewsRing 中的所有产品列表。"),
		)
		s.AddTool(listProductsTool, makeListProductsHandler(client))

		getProductTool := mcp.NewTool("get_product",
			mcp.WithDescription("查询单个产品的详细信息。"),
			mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		)
		s.AddTool(getProductTool, makeGetProductHandler(client))

		createProductTool := mcp.NewTool("create_product",
			mcp.WithDescription("创建新产品。"),
			mcp.WithString("name", mcp.Required(), mcp.Description("产品名称")),
			mcp.WithString("description", mcp.Description("产品描述")),
		)
		s.AddTool(createProductTool, makeCreateProductHandler(client))
	}
	```

（Handler 实现模式与 Task 3-4 一致：从 request 提取参数 → client.Get/Post → 返回 ToolResultText 或 ToolResultError。此处省略 Handler 函数体以控制篇幅，执行者参照 metric_tools.go 和 notification_tools.go 的模式实现。）

- [ ] **Step 2: 创建 screen_event_tools.go — 大屏事件查询工具**

模式同上：`list_screen_events`（product_id + event_type + limit）和 `get_event_stats`（product_id）两个工具，映射 `/api/screen-events/products/:id/recent` 和 `/api/screen-events/products/:id/stats`。

- [ ] **Step 3: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: add product management and screen event MCP tools"`

---

### Task 6: 创建 Skills Plugin — 声明式 Skills 仓库

**Depends on:** Task 3, Task 4, Task 5
**Files:**
- Create: `GoodNewsRingAgentSkills/skills/.claude-plugin/plugin.json`
- Create: `GoodNewsRingAgentSkills/skills/.claude-plugin/marketplace.json`
- Create: `GoodNewsRingAgentSkills/skills/.claude/plugins/goodnewsring-skills.js`
- Create: `GoodNewsRingAgentSkills/skills/skills/using-goodnewsring/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/metric-monitoring/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/notification-push/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/github-insights/SKILL.md`
- Create: `GoodNewsRingAgentSkills/skills/skills/product-management/SKILL.md`

- [ ] **Step 1: 创建 plugin.json**

```json
{
  "name": "goodnewsring-skills",
  "description": "GoodNewsRing platform skills - metrics monitoring, notifications, and GitHub insights for AI agents",
  "version": "1.0.0",
  "author": { "name": "GoodNewsRing", "url": "https://github.com/GoodNewsRing" },
  "homepage": "https://github.com/GoodNewsRing/GoodNewsRingAgentSkills",
  "repository": "https://github.com/GoodNewsRing/GoodNewsRingAgentSkills",
  "license": "MIT",
  "keywords": ["goodnewsring", "metrics", "monitoring", "notifications", "github"]
}
```

- [ ] **Step 2: 创建 marketplace.json**

```json
{
  "name": "goodnewsring-skills",
  "description": "GoodNewsRing platform skills - metrics monitoring, notifications, and GitHub insights",
  "owner": { "name": "GoodNewsRing", "url": "https://github.com/GoodNewsRing" },
  "plugins": [{
    "name": "goodnewsring-skills",
    "description": "GoodNewsRing skills with MCP server integration for metrics, notifications, and GitHub insights",
    "version": "1.0.0",
    "source": "./",
    "author": { "name": "GoodNewsRing", "url": "https://github.com/GoodNewsRing" }
  }]
}
```

- [ ] **Step 3: 创建 goodnewsring-skills.js — 插件入口**

```javascript
import path from 'path';
import fs from 'fs';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const skillsDir = path.resolve(__dirname, '../../skills');

function extractFrontmatter(content) {
  const match = content.match(/^---\n([\s\S]*?)\n---/);
  if (!match) return { frontmatter: {}, body: content };
  const frontmatter = {};
  match[1].split('\n').forEach(line => {
    const idx = line.indexOf(':');
    if (idx > 0) {
      const key = line.slice(0, idx).trim();
      const val = line.slice(idx + 1).trim().replace(/^["']|["']$/g, '');
      frontmatter[key] = val;
    }
  });
  return { frontmatter, body: content.slice(match[0].length) };
}

export const GoodNewsRingSkillsPlugin = async () => {
  return {
    config: async (config) => {
      config.skills = config.skills || {};
      config.skills.paths = config.skills.paths || [];
      if (!config.skills.paths.includes(skillsDir)) {
        config.skills.paths.push(skillsDir);
      }
    },
    'experimental.chat.system.transform': async (_input, output) => {
      const bootstrapPath = path.join(skillsDir, 'using-goodnewsring', 'SKILL.md');
      if (fs.existsSync(bootstrapPath)) {
        const content = fs.readFileSync(bootstrapPath, 'utf-8');
        const { body } = extractFrontmatter(content);
        (output.system ||= []).push({
          type: 'text',
          text: `<EXTREMELY_IMPORTANT>\n${body.trim()}\n</EXTREMELY_IMPORTANT>`,
        });
      }
    },
  };
};

export default GoodNewsRingSkillsPlugin;
```

- [ ] **Step 4: 创建 5 个 SKILL.md 文件**

**using-goodnewsring/SKILL.md** — 引导 Skill，列出所有 MCP 工具名称和用途，指导 Agent 何时使用哪个工具。

**metric-monitoring/SKILL.md:**
```yaml
---
name: metric-monitoring
description: Use when user asks about metric values, trends, or wants to report monitoring data - it queries and reports GoodNewsRing metrics via MCP tools
---
```

**notification-push/SKILL.md:**
```yaml
---
name: notification-push
description: Use when user wants to send a notification or alert through GoodNewsRing - it dispatches notifications via 9 channels using MCP tools
---
```

**github-insights/SKILL.md:**
```yaml
---
name: github-insights
description: Use when user asks about GitHub repository metrics such as stars forks issues - it fetches GitHub data via GoodNewsRing MCP tools
---
```

**product-management/SKILL.md:**
```yaml
---
name: product-management
description: Use when user wants to manage GoodNewsRing products - list view details or create products via MCP tools
---
```

每个 SKILL.md 的 body 包含：可用 MCP 工具列表、执行步骤、示例用法。

- [ ] **Step 5: 验证 Skills 目录结构**

Run: `find /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills/skills -type f | sort`
Expected:
  - Output contains: plugin.json, marketplace.json, goodnewsring-skills.js
  - Output contains 5 个 SKILL.md 文件

- [ ] **Step 6: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "feat: add Skills Plugin with 5 skill definitions and bootstrap skill"`

---

### Task 7: 完整构建验证和配置文档

**Depends on:** Task 3, Task 4, Task 5, Task 6
**Files:**
- Modify: `GoodNewsRingAgentSkills/README.md`

- [ ] **Step 1: 运行 go mod tidy 和完整构建**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go mod tidy && go build -o bin/goodnewsring-mcp-server ./cmd/mcp-server`
Expected:
  - Exit code: 0
  - Binary exists at `bin/goodnewsring-mcp-server`

- [ ] **Step 2: 验证 MCP Server 初始化响应**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && echo '{"jsonrpc":"2.0","method":"initialize","id":1,"params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | GOODNEWSRING_API_TOKEN=test timeout 5 bin/goodnewsring-mcp-server 2>/dev/null | head -1`
Expected:
  - Output contains: "GoodNewsRing"

- [ ] **Step 3: 编写 README.md**

README 包含：架构图、10 个 MCP Tool 与 API 端点映射表、4 个 Skill 列表、安装步骤（构建 + Claude Code settings.json 配置）、两种认证方式说明。

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && git add -A && git commit -m "docs: add README with installation guide and tool reference"`

- [ ] **Step 5: 质量门禁检查**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRingAgentSkills && go vet ./... && go build ./...`
Expected:
  - Exit code: 0
  - Output does NOT contain: "error"

**手工检查：**
- [ ] 所有 MCP Tool 有对应的 API 端点映射
- [ ] 所有 Skill description 精确描述触发条件
- [ ] API Client 支持两种认证模式
- [ ] 无硬编码密钥
- [ ] 所有 Go 代码可编译