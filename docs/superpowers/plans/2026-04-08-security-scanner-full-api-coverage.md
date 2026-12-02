# 安全扫描器接口全覆盖完善计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 完善安全扫描器，实现对所有 100+ API 接口的完整安全测试覆盖，包括 SQL 注入、XSS、越权、API 安全检测

**Architecture:**
- 统一接口定义中心：集中管理所有 API 端点定义
- 分层检测策略：公开接口、认证接口、管理员接口分别测试
- 智能参数推断：基于接口路径和 HTTP 方法推断参数类型
- 动态扫描引擎：支持运行时接口发现和测试

**Tech Stack:** Go 1.21, Gin, JWT, YAML

---

## API 接口分析

根据后端路由分析，共有以下接口类别：

### 公开接口 (13 个)
- `GET /health`
- `GET /api/setup/status`
- `POST /api/setup/test-db`
- `POST /api/setup/initialize`
- `GET /api/auth/github/callback`
- `POST /api/auth/refresh`
- `POST /api/auth/guest/login`
- `GET /api/config/guest-mode`
- `GET /api/products/:id/dashboard-metrics`
- `POST /api/webhooks/github/:token`
- `POST/GET /api/webhooks/metrics/:token`

### JWT 认证接口 (90+ 个)
- 用户管理: 3 个
- API Token: 6 个
- 仪表板: 1 个
- 产品管理: 8 个
- 大屏设置: 5 个
- 通知管理: 9 个
- 通知记录: 3 个
- 采集器: 1 个
- 安全验证: 1 个
- 产品邀请: 6 个
- 消息管理: 6 个
- Pin 产品: 5 个
- 指标管理: 10 个
- 提醒配置: 11 个
- GitHub 集成: 6 个
- GitHub API Token: 7 个
- 大屏事件: 10 个
- WebSocket 管理: 3 个

### API Token 认证接口 (1 个)
- `POST /api/api-token/metrics/:metric_id/report`

### 管理员接口 (13 个)
- 用户管理: 5 个
- 定时任务: 8 个

---

## 文件结构

```
GoodNewsRingSecurityTests/
├── pkg/
│   ├── scanner/
│   │   └── api_discovery.go      # 新增: API 接口发现
│   ├── detector/
│   │   ├── endpoints/
│   │   │   └── all_endpoints.go  # 新增: 集中接口定义
│   │   ├── sql_injection.go      # 修改: 使用新接口定义
│   │   ├── xss.go                # 修改: 使用新接口定义
│   │   ├── authz.go              # 修改: 使用新接口定义
│   │   └── api_scanner.go        # 修改: 覆盖所有接口
│   └── config/
│       └── api_catalog.yaml      # 新增: API 目录配置
└── testcases/
    └── endpoints/
        └── api_manifest.json     # 新增: 接口清单
```

---

## Task 1: 创建 API 接口目录配置

**Files:**
- Create: `GoodNewsRingSecurityTests/pkg/config/api_catalog.go`
- Create: `GoodNewsRingSecurityTests/testcases/endpoints/api_manifest.json`

**Purpose:** 集中定义所有 API 接口的元数据，包括路径、方法、参数、认证要求

- [ ] **Step 1.1: 创建 API 目录 Go 配置**

```go
// GoodNewsRingSecurityTests/pkg/config/api_catalog.go
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// APICatalog API 目录
type APICatalog struct {
	Version    string              `json:"version" yaml:"version"`
	BaseURL    string              `json:"base_url" yaml:"base_url"`
	Categories map[string]Category `json:"categories" yaml:"categories"`
}

// Category 接口分类
type Category struct {
	Name          string              `json:"name" yaml:"name"`
	AuthRequired  bool                `json:"auth_required" yaml:"auth_required"`
	AuthType      string              `json:"auth_type,omitempty" yaml:"auth_type,omitempty"`
	Endpoints     []Endpoint          `json:"endpoints" yaml:"endpoints"`
	Subcategories map[string]Category `json:"subcategories,omitempty" yaml:"subcategories,omitempty"`
}

// Endpoint API 端点
type Endpoint struct {
	Path        string      `json:"path" yaml:"path"`
	Method      string      `json:"method" yaml:"method"`
	Description string      `json:"description" yaml:"description"`
	ContentType string      `json:"content_type,omitempty" yaml:"content_type,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty" yaml:"parameters,omitempty"`
}

// Parameter 请求参数
type Parameter struct {
	Name         string `json:"name" yaml:"name"`
	Type         string `json:"type" yaml:"type"` // query, body, path, header
	DataType     string `json:"data_type" yaml:"data_type"` // string, int, float, bool, array, object
	Required     bool   `json:"required,omitempty" yaml:"required,omitempty"`
	DefaultValue string `json:"default_value,omitempty" yaml:"default_value,omitempty"`
}

// GetAllEndpoints 获取所有端点（扁平化）
func (c *APICatalog) GetAllEndpoints() []Endpoint {
	var endpoints []Endpoint
	
	for _, category := range c.Categories {
		endpoints = append(endpoints, c.getEndpointsFromCategory(category)...)
	}
	
	return endpoints
}

// getEndpointsFromCategory 从分类中获取端点
func (c *APICatalog) getEndpointsFromCategory(category Category) []Endpoint {
	var endpoints []Endpoint
	endpoints = append(endpoints, category.Endpoints...)
	
	for _, subcategory := range category.Subcategories {
		endpoints = append(endpoints, c.getEndpointsFromCategory(subcategory)...)
	}
	
	return endpoints
}

// GetEndpointsByCategory 按分类获取端点
func (c *APICatalog) GetEndpointsByCategory(categoryName string) []Endpoint {
	if category, ok := c.Categories[categoryName]; ok {
		return c.getEndpointsFromCategory(category)
	}
	return nil
}

// GetPublicEndpoints 获取公开端点
func (c *APICatalog) GetPublicEndpoints() []Endpoint {
	var endpoints []Endpoint
	
	if category, ok := c.Categories["public"]; ok {
		endpoints = append(endpoints, category.Endpoints...)
	}
	
	return endpoints
}

// GetProtectedEndpoints 获取需要认证的端点
func (c *APICatalog) GetProtectedEndpoints() []Endpoint {
	var endpoints []Endpoint
	
	for name, category := range c.Categories {
		if name != "public" && category.AuthRequired {
			endpoints = append(endpoints, c.getEndpointsFromCategory(category)...)
		}
	}
	
	return endpoints
}

// LoadAPICatalogFromFile 从文件加载 API 目录
func LoadAPICatalogFromFile(path string) (*APICatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 API 目录文件失败: %w", err)
	}
	
	var catalog APICatalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("解析 API 目录失败: %w", err)
	}
	
	return &catalog, nil
}

// GetDefaultAPICatalog 获取默认 API 目录
func GetDefaultAPICatalog() *APICatalog {
	return &APICatalog{
		Version: "1.0.0",
		BaseURL: "http://localhost:58306",
		Categories: map[string]Category{
			"public": {
				Name:         "公开接口",
				AuthRequired: false,
				Endpoints:    getPublicEndpoints(),
			},
			"jwt_protected": {
				Name:         "JWT 认证接口",
				AuthRequired: true,
				AuthType:     "jwt",
				Subcategories: map[string]Category{
					"user":                 {Name: "用户管理", Endpoints: getUserEndpoints()},
					"api_tokens":          {Name: "API Token 管理", Endpoints: getAPITokenEndpoints()},
					"dashboard":           {Name: "仪表板", Endpoints: getDashboardEndpoints()},
					"products":            {Name: "产品管理", Endpoints: getProductEndpoints()},
					"product_dashboard":   {Name: "产品大屏设置", Endpoints: getProductDashboardEndpoints()},
					"notifications":       {Name: "通知管理", Endpoints: getNotificationEndpoints()},
					"notification_records": {Name: "通知记录", Endpoints: getNotificationRecordEndpoints()},
					"scraper":             {Name: "采集器", Endpoints: getScraperEndpoints()},
					"security":            {Name: "安全验证", Endpoints: getSecurityEndpoints()},
					"invitations":         {Name: "产品邀请", Endpoints: getInvitationEndpoints()},
					"messages":            {Name: "消息管理", Endpoints: getMessageEndpoints()},
					"pinned_products":     {Name: "Pin 产品", Endpoints: getPinnedProductEndpoints()},
					"metrics":             {Name: "指标管理", Endpoints: getMetricEndpoints()},
					"alerts":              {Name: "提醒配置", Endpoints: getAlertEndpoints()},
					"github":              {Name: "GitHub 集成", Endpoints: getGitHubEndpoints()},
					"github_api_tokens":   {Name: "GitHub API Token", Endpoints: getGitHubAPITokenEndpoints()},
					"screen_events":       {Name: "大屏事件", Endpoints: getScreenEventEndpoints()},
					"websocket_management": {Name: "WebSocket 管理", Endpoints: getWebSocketManagementEndpoints()},
				},
			},
			"api_token_protected": {
				Name:         "API Token 认证接口",
				AuthRequired: true,
				AuthType:     "api_token",
				Endpoints:    getAPITokenProtectedEndpoints(),
			},
			"admin": {
				Name:         "管理员接口",
				AuthRequired: true,
				AuthType:     "jwt_admin",
				Subcategories: map[string]Category{
					"user_management":   {Name: "用户管理", Endpoints: getAdminUserEndpoints()},
					"scheduled_tasks":   {Name: "定时任务", Endpoints: getAdminTaskEndpoints()},
				},
			},
			"websocket": {
				Name:         "WebSocket",
				AuthRequired: false,
				Endpoints:    getWebSocketEndpoints(),
			},
		},
	}
}

// getPublicEndpoints 获取公开端点
func getPublicEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/health", Method: "GET", Description: "健康检查"},
		{Path: "/api/setup/status", Method: "GET", Description: "获取设置状态"},
		{Path: "/api/setup/test-db", Method: "POST", Description: "测试数据库连接", Parameters: []Parameter{
			{Name: "host", Type: "body", DataType: "string"},
			{Name: "port", Type: "body", DataType: "int"},
			{Name: "user", Type: "body", DataType: "string"},
			{Name: "password", Type: "body", DataType: "string"},
			{Name: "dbname", Type: "body", DataType: "string"},
		}},
		{Path: "/api/setup/initialize", Method: "POST", Description: "初始化系统", Parameters: []Parameter{
			{Name: "admin_username", Type: "body", DataType: "string"},
			{Name: "admin_password", Type: "body", DataType: "string"},
			{Name: "github_client_id", Type: "body", DataType: "string"},
			{Name: "github_client_secret", Type: "body", DataType: "string"},
		}},
		{Path: "/api/auth/github/callback", Method: "GET", Description: "GitHub OAuth 回调", Parameters: []Parameter{
			{Name: "code", Type: "query", DataType: "string"},
			{Name: "state", Type: "query", DataType: "string"},
		}},
		{Path: "/api/auth/refresh", Method: "POST", Description: "刷新 JWT Token"},
		{Path: "/api/auth/guest/login", Method: "POST", Description: "游客登录"},
		{Path: "/api/config/guest-mode", Method: "GET", Description: "获取游客模式状态"},
		{Path: "/api/products/:id/dashboard-metrics", Method: "GET", Description: "获取产品大屏指标", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/webhooks/github/:token", Method: "POST", Description: "GitHub Webhook", Parameters: []Parameter{
			{Name: "token", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/webhooks/metrics/:token", Method: "POST", Description: "指标推送 Webhook", Parameters: []Parameter{
			{Name: "token", Type: "path", DataType: "string", Required: true},
			{Name: "value", Type: "body", DataType: "float"},
			{Name: "timestamp", Type: "body", DataType: "int"},
		}},
	}
}

// getUserEndpoints 获取用户管理端点
func getUserEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/user", Method: "GET", Description: "获取当前用户"},
		{Path: "/api/user/renew-token", Method: "POST", Description: "更新 API Token"},
	}
}

// getAPITokenEndpoints 获取 API Token 管理端点
func getAPITokenEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/api-tokens", Method: "GET", Description: "获取用户 Token 列表"},
		{Path: "/api/api-tokens/user", Method: "POST", Description: "创建用户 Token", Parameters: []Parameter{
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "expires_in_days", Type: "body", DataType: "int"},
		}},
		{Path: "/api/api-tokens/product/:product_id", Method: "POST", Description: "创建产品 Token", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
		}},
		{Path: "/api/api-tokens/metric/:metric_id", Method: "POST", Description: "创建指标 Token", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
		}},
		{Path: "/api/api-tokens/:token_id/renew", Method: "POST", Description: "续期 Token", Parameters: []Parameter{
			{Name: "token_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/api-tokens/:token_id/deactivate", Method: "POST", Description: "停用 Token", Parameters: []Parameter{
			{Name: "token_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/api-tokens/:token_id", Method: "DELETE", Description: "删除 Token", Parameters: []Parameter{
			{Name: "token_id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getDashboardEndpoints 获取仪表板端点
func getDashboardEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/dashboard/stats", Method: "GET", Description: "获取仪表板统计"},
	}
}

// getProductEndpoints 获取产品管理端点
func getProductEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products", Method: "POST", Description: "创建产品", Parameters: []Parameter{
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "description", Type: "body", DataType: "string"},
			{Name: "github_repo_url", Type: "body", DataType: "string"},
		}},
		{Path: "/api/products", Method: "GET", Description: "获取用户产品列表"},
		{Path: "/api/products/:id", Method: "GET", Description: "获取产品详情", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id", Method: "PUT", Description: "更新产品", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "description", Type: "body", DataType: "string"},
		}},
		{Path: "/api/products/:id", Method: "DELETE", Description: "删除产品", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/members", Method: "GET", Description: "获取产品成员", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/members", Method: "POST", Description: "添加产品成员", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "email", Type: "body", DataType: "string"},
			{Name: "role", Type: "body", DataType: "string"},
		}},
		{Path: "/api/products/:id/members/:member_id", Method: "DELETE", Description: "移除产品成员", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "member_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/webhook-url", Method: "GET", Description: "获取产品 Webhook URL", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getProductDashboardEndpoints 获取产品大屏设置端点
func getProductDashboardEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products/:id/dashboard/settings", Method: "GET", Description: "获取大屏用户设置", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/dashboard/settings", Method: "PUT", Description: "更新大屏用户设置", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "theme", Type: "body", DataType: "string"},
			{Name: "refresh_interval", Type: "body", DataType: "int"},
		}},
		{Path: "/api/products/:id/dashboard/settings/reset", Method: "POST", Description: "重置大屏设置", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/dashboard/background-image", Method: "POST", Description: "上传背景图片", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/dashboard/background-image", Method: "DELETE", Description: "删除背景图片", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getNotificationEndpoints 获取通知管理端点
func getNotificationEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products/:id/notifications", Method: "GET", Description: "获取产品通知", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/notifications", Method: "POST", Description: "创建通知", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "type", Type: "body", DataType: "string"},
			{Name: "config", Type: "body", DataType: "object"},
		}},
		{Path: "/api/notifications/:id", Method: "GET", Description: "获取通知详情", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/notifications/:id", Method: "PUT", Description: "更新通知", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "config", Type: "body", DataType: "object"},
		}},
		{Path: "/api/notifications/:id", Method: "DELETE", Description: "删除通知", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/notifications/:id/test", Method: "POST", Description: "测试通知", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/notifications/test-config", Method: "POST", Description: "测试通知配置", Parameters: []Parameter{
			{Name: "type", Type: "body", DataType: "string"},
			{Name: "config", Type: "body", DataType: "object"},
		}},
		{Path: "/api/notifications/test-template", Method: "POST", Description: "测试通知模板", Parameters: []Parameter{
			{Name: "template", Type: "body", DataType: "string"},
			{Name: "variables", Type: "body", DataType: "object"},
		}},
	}
}

// getNotificationRecordEndpoints 获取通知记录端点
func getNotificationRecordEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/notifications/:id/records", Method: "GET", Description: "获取通知记录", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/notifications/:id/stats", Method: "GET", Description: "获取通知统计", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/notification-records/:id", Method: "GET", Description: "获取记录详情", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getScraperEndpoints 获取采集器端点
func getScraperEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/scraper/debug", Method: "POST", Description: "调试采集器", Parameters: []Parameter{
			{Name: "url", Type: "body", DataType: "string"},
			{Name: "selector", Type: "body", DataType: "string"},
		}},
	}
}

// getSecurityEndpoints 获取安全验证端点
func getSecurityEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/security/validate-url", Method: "POST", Description: "验证 URL 安全性", Parameters: []Parameter{
			{Name: "url", Type: "body", DataType: "string"},
		}},
	}
}

// getInvitationEndpoints 获取产品邀请端点
func getInvitationEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products/:id/invitations", Method: "POST", Description: "创建邀请", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "email", Type: "body", DataType: "string"},
			{Name: "role", Type: "body", DataType: "string"},
		}},
		{Path: "/api/products/:id/invitations", Method: "GET", Description: "获取产品邀请", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/invitations/:uuid", Method: "GET", Description: "获取邀请详情", Parameters: []Parameter{
			{Name: "uuid", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/invitations/:uuid/accept", Method: "POST", Description: "接受邀请", Parameters: []Parameter{
			{Name: "uuid", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/invitations/:uuid/reject", Method: "POST", Description: "拒绝邀请", Parameters: []Parameter{
			{Name: "uuid", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/invitations/:invitation_id", Method: "DELETE", Description: "取消邀请", Parameters: []Parameter{
			{Name: "invitation_id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getMessageEndpoints 获取消息管理端点
func getMessageEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/messages", Method: "GET", Description: "获取用户消息", Parameters: []Parameter{
			{Name: "page", Type: "query", DataType: "int"},
			{Name: "page_size", Type: "query", DataType: "int"},
		}},
		{Path: "/api/messages/unread-count", Method: "GET", Description: "获取未读消息数"},
		{Path: "/api/messages/:id", Method: "GET", Description: "获取消息详情", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/messages/:id/read", Method: "PUT", Description: "标记消息已读", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/messages/read-all", Method: "PUT", Description: "标记所有消息已读"},
		{Path: "/api/messages/:id", Method: "DELETE", Description: "删除消息", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getPinnedProductEndpoints 获取 Pin 产品端点
func getPinnedProductEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products/:id/pin", Method: "POST", Description: "Pin 产品", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/pin", Method: "DELETE", Description: "取消 Pin 产品", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/products/:id/pin-status", Method: "GET", Description: "获取 Pin 状态", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/pinned-products", Method: "GET", Description: "获取 Pin 产品列表"},
		{Path: "/api/pinned-products/order", Method: "PUT", Description: "更新 Pin 产品顺序", Parameters: []Parameter{
			{Name: "order", Type: "body", DataType: "array"},
		}},
	}
}

// getMetricEndpoints 获取指标管理端点
func getMetricEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/products/:id/metrics", Method: "POST", Description: "创建指标", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "type", Type: "body", DataType: "string"},
			{Name: "config", Type: "body", DataType: "object"},
		}},
		{Path: "/api/products/:id/metrics", Method: "GET", Description: "获取产品指标", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/metrics/:metric_id", Method: "GET", Description: "获取指标详情", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/metrics/:metric_id", Method: "PUT", Description: "更新指标", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "config", Type: "body", DataType: "object"},
		}},
		{Path: "/api/metrics/:metric_id", Method: "DELETE", Description: "删除指标", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/metrics/:metric_id/status", Method: "PATCH", Description: "切换指标状态", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "enabled", Type: "body", DataType: "boolean"},
		}},
		{Path: "/api/metrics/:metric_id/report", Method: "POST", Description: "上报指标数据", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "value", Type: "body", DataType: "float"},
			{Name: "timestamp", Type: "body", DataType: "int"},
		}},
		{Path: "/api/metrics/:metric_id/sync-github", Method: "POST", Description: "同步 GitHub 数据", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/metrics/:metric_id/trigger-pull", Method: "POST", Description: "触发 HTTP 拉取", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/metrics/:metric_id/history", Method: "GET", Description: "获取指标历史", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "start_time", Type: "query", DataType: "int"},
			{Name: "end_time", Type: "query", DataType: "int"},
			{Name: "page", Type: "query", DataType: "int"},
			{Name: "page_size", Type: "query", DataType: "int"},
		}},
		{Path: "/api/products/:id/metrics/history", Method: "GET", Description: "获取产品所有指标历史", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getAlertEndpoints 获取提醒配置端点
func getAlertEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/metrics/:metric_id/alerts", Method: "POST", Description: "创建提醒", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "condition", Type: "body", DataType: "object"},
			{Name: "actions", Type: "body", DataType: "array"},
		}},
		{Path: "/api/metrics/:metric_id/alerts", Method: "GET", Description: "获取指标提醒", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/alerts/:alert_id", Method: "GET", Description: "获取提醒详情", Parameters: []Parameter{
			{Name: "alert_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/alerts/:alert_id", Method: "PUT", Description: "更新提醒", Parameters: []Parameter{
			{Name: "alert_id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "condition", Type: "body", DataType: "object"},
		}},
		{Path: "/api/alerts/:alert_id", Method: "DELETE", Description: "删除提醒", Parameters: []Parameter{
			{Name: "alert_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/alerts/:alert_id/status", Method: "PATCH", Description: "切换提醒状态", Parameters: []Parameter{
			{Name: "alert_id", Type: "path", DataType: "int", Required: true},
			{Name: "enabled", Type: "body", DataType: "boolean"},
		}},
		{Path: "/api/alerts/:alert_id/test", Method: "POST", Description: "测试提醒", Parameters: []Parameter{
			{Name: "alert_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/builtin-audios", Method: "GET", Description: "获取内置音频"},
		{Path: "/api/voice-types", Method: "GET", Description: "获取语音类型"},
		{Path: "/api/speech-templates", Method: "GET", Description: "获取语音模板"},
		{Path: "/api/upload-audio", Method: "POST", Description: "上传音频文件", ContentType: "multipart/form-data"},
	}
}

// getGitHubEndpoints 获取 GitHub 集成端点
func getGitHubEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/github/fetch", Method: "POST", Description: "获取仓库信息", Parameters: []Parameter{
			{Name: "repo_url", Type: "body", DataType: "string"},
		}},
		{Path: "/api/github/refresh", Method: "POST", Description: "刷新仓库信息", Parameters: []Parameter{
			{Name: "repo_id", Type: "body", DataType: "int"},
		}},
		{Path: "/api/github/batch-fetch", Method: "POST", Description: "批量获取仓库", Parameters: []Parameter{
			{Name: "repo_urls", Type: "body", DataType: "array"},
		}},
		{Path: "/api/github/repos/by-name/:full_name", Method: "GET", Description: "通过名称获取仓库", Parameters: []Parameter{
			{Name: "full_name", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/github/repos/by-id/:repo_id/history", Method: "GET", Description: "获取仓库历史", Parameters: []Parameter{
			{Name: "repo_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/github/trigger-update", Method: "POST", Description: "触发仓库更新"},
	}
}

// getGitHubAPITokenEndpoints 获取 GitHub API Token 端点
func getGitHubAPITokenEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/github-api-tokens", Method: "GET", Description: "获取 Token 列表"},
		{Path: "/api/github-api-tokens", Method: "POST", Description: "创建 Token", Parameters: []Parameter{
			{Name: "name", Type: "body", DataType: "string"},
			{Name: "token", Type: "body", DataType: "string"},
		}},
		{Path: "/api/github-api-tokens/:id", Method: "PUT", Description: "更新 Token", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "name", Type: "body", DataType: "string"},
		}},
		{Path: "/api/github-api-tokens/:id", Method: "DELETE", Description: "删除 Token", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/github-api-tokens/:id/test", Method: "POST", Description: "测试 Token", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/github-api-tokens/:id/logs", Method: "GET", Description: "获取 Token 使用日志", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/github-api-tokens/active", Method: "GET", Description: "获取活跃 Token"},
	}
}

// getScreenEventEndpoints 获取大屏事件端点
func getScreenEventEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/screen-events/products/:product_id/unread", Method: "GET", Description: "获取未读事件", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/products/:product_id/recent", Method: "GET", Description: "获取最近事件", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
			{Name: "limit", Type: "query", DataType: "int"},
		}},
		{Path: "/api/screen-events/products/:product_id/stats", Method: "GET", Description: "获取事件统计", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/products/:product_id/range", Method: "GET", Description: "获取时间范围内事件", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
			{Name: "start_time", Type: "query", DataType: "int"},
			{Name: "end_time", Type: "query", DataType: "int"},
		}},
		{Path: "/api/screen-events/products/:product_id/type/:event_type", Method: "GET", Description: "按类型获取事件", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
			{Name: "event_type", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/screen-events/:event_id/read", Method: "PUT", Description: "标记事件已读", Parameters: []Parameter{
			{Name: "event_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/products/:product_id/read-all", Method: "PUT", Description: "标记所有事件已读", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/:event_id", Method: "DELETE", Description: "删除事件", Parameters: []Parameter{
			{Name: "event_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/:event_id", Method: "GET", Description: "获取事件详情", Parameters: []Parameter{
			{Name: "event_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/metrics/:metric_id", Method: "GET", Description: "获取指标相关事件", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/screen-events/products/:product_id/test", Method: "POST", Description: "创建测试事件", Parameters: []Parameter{
			{Name: "product_id", Type: "path", DataType: "int", Required: true},
		}},
	}
}

// getWebSocketManagementEndpoints 获取 WebSocket 管理端点
func getWebSocketManagementEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/ws/products/:id/simulate", Method: "POST", Description: "模拟指标更新", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
			{Name: "metric_id", Type: "body", DataType: "int"},
			{Name: "value", Type: "body", DataType: "float"},
		}},
		{Path: "/api/ws/status", Method: "GET", Description: "获取连接状态"},
		{Path: "/api/ws/stats", Method: "GET", Description: "获取 WebSocket 统计"},
	}
}

// getAPITokenProtectedEndpoints 获取 API Token 保护端点
func getAPITokenProtectedEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/api-token/metrics/:metric_id/report", Method: "POST", Description: "通过 API Token 上报指标", Parameters: []Parameter{
			{Name: "metric_id", Type: "path", DataType: "int", Required: true},
			{Name: "value", Type: "body", DataType: "float"},
			{Name: "timestamp", Type: "body", DataType: "int"},
		}},
	}
}

// getAdminUserEndpoints 获取管理员用户端点
func getAdminUserEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/admin/users", Method: "GET", Description: "获取用户列表", Parameters: []Parameter{
			{Name: "page", Type: "query", DataType: "int"},
			{Name: "page_size", Type: "query", DataType: "int"},
			{Name: "search", Type: "query", DataType: "string"},
		}},
		{Path: "/api/admin/users/stats", Method: "GET", Description: "获取用户统计"},
		{Path: "/api/admin/users/:user_id/ban", Method: "POST", Description: "封禁用户", Parameters: []Parameter{
			{Name: "user_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/admin/users/:user_id/unban", Method: "POST", Description: "解封用户", Parameters: []Parameter{
			{Name: "user_id", Type: "path", DataType: "int", Required: true},
		}},
		{Path: "/api/admin/users/:user_id/set-admin", Method: "POST", Description: "设置管理员", Parameters: []Parameter{
			{Name: "user_id", Type: "path", DataType: "int", Required: true},
			{Name: "is_admin", Type: "body", DataType: "boolean"},
		}},
	}
}

// getAdminTaskEndpoints 获取管理员任务端点
func getAdminTaskEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/api/admin/scheduled-tasks", Method: "GET", Description: "获取任务列表"},
		{Path: "/api/admin/scheduled-tasks/stats", Method: "GET", Description: "获取任务统计"},
		{Path: "/api/admin/scheduled-tasks/github/stats", Method: "GET", Description: "获取 GitHub 任务统计"},
		{Path: "/api/admin/scheduled-tasks/github/logs", Method: "GET", Description: "获取 GitHub 任务日志", Parameters: []Parameter{
			{Name: "page", Type: "query", DataType: "int"},
			{Name: "page_size", Type: "query", DataType: "int"},
		}},
		{Path: "/api/admin/scheduled-tasks/:task_id", Method: "GET", Description: "获取任务详情", Parameters: []Parameter{
			{Name: "task_id", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/admin/scheduled-tasks/:task_id/logs", Method: "GET", Description: "获取任务日志", Parameters: []Parameter{
			{Name: "task_id", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/admin/scheduled-tasks/:task_id/cron", Method: "PUT", Description: "更新任务 Cron", Parameters: []Parameter{
			{Name: "task_id", Type: "path", DataType: "string", Required: true},
			{Name: "cron_expression", Type: "body", DataType: "string"},
		}},
		{Path: "/api/admin/scheduled-tasks/:task_id", Method: "DELETE", Description: "删除任务", Parameters: []Parameter{
			{Name: "task_id", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/admin/scheduled-tasks/:task_id/logs", Method: "DELETE", Description: "清除任务日志", Parameters: []Parameter{
			{Name: "task_id", Type: "path", DataType: "string", Required: true},
		}},
		{Path: "/api/admin/scheduled-tasks/github/logs", Method: "DELETE", Description: "清除所有 GitHub 任务日志"},
		{Path: "/api/admin/scheduled-tasks/cleanup-old-logs", Method: "POST", Description: "清理旧日志", Parameters: []Parameter{
			{Name: "days", Type: "body", DataType: "int"},
		}},
	}
}

// getWebSocketEndpoints 获取 WebSocket 端点
func getWebSocketEndpoints() []Endpoint {
	return []Endpoint{
		{Path: "/ws/products/:id", Method: "WS", Description: "产品 WebSocket 连接", Parameters: []Parameter{
			{Name: "id", Type: "path", DataType: "int", Required: true},
		}},
	}
}
```

- [ ] **Step 1.2: Commit API 目录配置**

```bash
cd GoodNewsRingSecurityTests
git add pkg/config/api_catalog.go
git commit -m "feat: add comprehensive API catalog with 100+ endpoints

- Define all public endpoints (13)
- Define all JWT protected endpoints (90+)
- Define API Token protected endpoints (1)
- Define admin endpoints (13)
- Include WebSocket endpoints
- Support for parameters (query, path, body)"
```

---

## Task 2: 更新 SQL 注入检测器使用新接口定义

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/sql_injection.go`

**Purpose:** 更新 SQL 注入检测器，使用新的 API 目录覆盖所有接口

- [ ] **Step 2.1: 更新 SQLInjectionScanner 使用 APICatalog**

```go
// 修改 Scan 方法使用 APICatalog
func (s *SQLInjectionScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = utils.NewHTTPClient(target, options.Timeout)

	// 设置认证信息
	if options.AuthToken != "" {
		s.client.SetJWTToken(options.AuthToken)
	}
	for key, value := range options.Headers {
		s.client.SetHeader(key, value)
	}
	for key, value := range options.Cookies {
		s.client.SetCookie(key, value)
	}

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target
	
	// 获取所有需要测试的端点
	endpoints := s.filterSQLEndpoints(catalog.GetAllEndpoints())

	for _, endpoint := range endpoints {
		for _, param := range endpoint.Parameters {
			// 只测试字符串类型的参数
			if param.DataType != "string" && param.DataType != "object" {
				continue
			}
			
			for _, payload := range s.payloads {
				vuln := s.testInjection(endpoint, param, payload)
				if vuln != nil {
					vulnerabilities = append(vulnerabilities, *vuln)
					break
				}
			}
		}
	}

	return vulnerabilities, nil
}

// filterSQLEndpoints 过滤可能存在 SQL 注入的端点
func (s *SQLInjectionScanner) filterSQLEndpoints(endpoints []config.Endpoint) []config.Endpoint {
	var filtered []config.Endpoint
	
	for _, endpoint := range endpoints {
		// 只测试有参数的端点
		if len(endpoint.Parameters) == 0 {
			continue
		}
		
		// 跳过 WebSocket 端点
		if endpoint.Method == "WS" {
			continue
		}
		
		// 优先测试以下端点
		if strings.Contains(endpoint.Path, "products") ||
		   strings.Contains(endpoint.Path, "metrics") ||
		   strings.Contains(endpoint.Path, "users") ||
		   strings.Contains(endpoint.Path, "admin") {
			filtered = append(filtered, endpoint)
		}
	}
	
	return filtered
}

// 更新 testInjection 方法使用 config.Endpoint
func (s *SQLInjectionScanner) testInjection(endpoint config.Endpoint, param config.Parameter, payload string) *scanner.Vulnerability {
	// 构建请求
	resp, err := s.sendRequestWithEndpoint(endpoint, param, payload)
	if err != nil {
		return nil
	}

	// 检查错误型 SQL 注入
	if s.checkErrorBasedInjection(resp) {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeSQLInjection,
			"SQL 注入漏洞 (错误型)",
			scanner.SeverityCritical,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Parameter = param.Name
		vuln.Payload = payload
		vuln.Evidence = "检测到数据库错误信息"
		vuln.Description = fmt.Sprintf("在 %s 接口的 %s 参数中发现 SQL 注入漏洞", endpoint.Path, param.Name)
		vuln.Remediation = "使用参数化查询或预编译语句，对用户输入进行严格过滤和验证"
		vuln.CWE = "CWE-89"
		vuln.CVSS = 9.8
		vuln.Scanner = s.Name()
		vuln.AddTag("error-based")
		return vuln
	}

	return nil
}

// sendRequestWithEndpoint 使用 config.Endpoint 发送请求
func (s *SQLInjectionScanner) sendRequestWithEndpoint(endpoint config.Endpoint, param config.Parameter, value string) (*utils.HTTPResponse, error) {
	// 替换路径参数
	path := endpoint.Path
	for _, p := range endpoint.Parameters {
		if p.Type == "path" && p.Name == param.Name {
			path = strings.Replace(path, ":"+p.Name, value, -1)
			path = strings.Replace(path, "{:"+p.Name+"}", value, -1)
			break
		}
	}

	switch param.Type {
	case "query":
		params := map[string]string{param.Name: value}
		return s.client.Get(path, params)
	case "body":
		body := fmt.Sprintf(`{"%s": "%s"}`, param.Name, value)
		return s.client.Post(path, []byte(body))
	case "path":
		return s.client.Get(path, nil)
	default:
		return nil, fmt.Errorf("不支持的参数类型: %s", param.Type)
	}
}
```

- [ ] **Step 2.2: Commit SQL 注入检测器更新**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/sql_injection.go
git commit -m "feat: update SQL injection scanner to use API catalog

- Use APICatalog to get all endpoints
- Filter endpoints for SQL injection testing
- Test string and object type parameters
- Skip WebSocket endpoints"
```

---

## Task 3: 更新 XSS 检测器使用新接口定义

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/xss.go`

**Purpose:** 更新 XSS 检测器，覆盖所有可能存在 XSS 的接口

- [ ] **Step 3.1: 更新 XSSScanner 使用 APICatalog**

```go
// 修改 Scan 方法使用 APICatalog
func (s *XSSScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = utils.NewHTTPClient(target, options.Timeout)

	// 设置认证信息
	if options.AuthToken != "" {
		s.client.SetJWTToken(options.AuthToken)
	}
	for key, value := range options.Headers {
		s.client.SetHeader(key, value)
	}
	for key, value := range options.Cookies {
		s.client.SetCookie(key, value)
	}

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target
	
	// 获取所有需要测试的端点
	endpoints := s.filterXSSEndpoints(catalog.GetAllEndpoints())

	for _, endpoint := range endpoints {
		for _, param := range endpoint.Parameters {
			// 只测试字符串类型的参数
			if param.DataType != "string" {
				continue
			}
			
			for _, payload := range s.payloads {
				vuln := s.testXSSWithEndpoint(endpoint, param, payload)
				if vuln != nil {
					vulnerabilities = append(vulnerabilities, *vuln)
					break
				}
			}
		}
	}

	return vulnerabilities, nil
}

// filterXSSEndpoints 过滤可能存在 XSS 的端点
func (s *XSSScanner) filterXSSEndpoints(endpoints []config.Endpoint) []config.Endpoint {
	var filtered []config.Endpoint
	
	for _, endpoint := range endpoints {
		// 只测试 GET 或返回数据的端点
		if endpoint.Method != "GET" && endpoint.Method != "POST" && 
		   endpoint.Method != "PUT" && endpoint.Method != "PATCH" {
			continue
		}
		
		// 跳过 WebSocket 端点
		if endpoint.Method == "WS" {
			continue
		}
		
		// 优先测试包含搜索、查询、名称的端点
		if strings.Contains(endpoint.Path, "search") ||
		   strings.Contains(endpoint.Path, "name") ||
		   strings.Contains(endpoint.Path, "description") ||
		   strings.Contains(endpoint.Path, "message") ||
		   strings.Contains(endpoint.Path, "notification") {
			filtered = append(filtered, endpoint)
		}
	}
	
	return filtered
}

// testXSSWithEndpoint 使用 config.Endpoint 测试 XSS
func (s *XSSScanner) testXSSWithEndpoint(endpoint config.Endpoint, param config.Parameter, payload XSSPayload) *scanner.Vulnerability {
	marker := fmt.Sprintf("GNR_XSS_%d", len(payload.Value))
	testPayload := strings.Replace(payload.Value, "XSS_MARKER", marker, -1)

	resp, err := s.sendRequestWithEndpoint(endpoint, param, testPayload)
	if err != nil {
		return nil
	}

	body := resp.GetBodyString()

	if s.checkReflection(body, testPayload, marker) {
		if s.checkUnfilteredReflection(body, testPayload) {
			severity := scanner.SeverityHigh
			if payload.Type == "stored" {
				severity = scanner.SeverityCritical
			}

			vuln := scanner.NewVulnerability(
				scanner.VulnTypeXSS,
				fmt.Sprintf("XSS 漏洞 (%s型)", s.getXSSChineseType(payload.Type)),
				severity,
			)
			vuln.URL = resp.URL
			vuln.Method = endpoint.Method
			vuln.Parameter = param.Name
			vuln.Payload = testPayload
			vuln.Evidence = fmt.Sprintf("Payload 未经过滤直接反射到响应中")
			vuln.Description = fmt.Sprintf("在 %s 接口的 %s 参数中发现 %s 型 XSS 漏洞",
				endpoint.Path, param.Name, s.getXSSChineseType(payload.Type))
			vuln.Remediation = "对用户输入进行 HTML 实体编码，使用 DOMPurify 等库清理 HTML"
			vuln.CWE = "CWE-79"
			vuln.CVSS = 6.1
			if payload.Type == "stored" {
				vuln.CVSS = 9.6
			}
			vuln.Scanner = s.Name()
			vuln.AddTag(payload.Type)
			return vuln
		}
	}

	return nil
}

// sendRequestWithEndpoint 使用 config.Endpoint 发送请求
func (s *XSSScanner) sendRequestWithEndpoint(endpoint config.Endpoint, param config.Parameter, value string) (*utils.HTTPResponse, error) {
	path := endpoint.Path
	for _, p := range endpoint.Parameters {
		if p.Type == "path" && p.Name == param.Name {
			path = strings.Replace(path, ":"+p.Name, value, -1)
			path = strings.Replace(path, "{:"+p.Name+"}", value, -1)
			break
		}
	}

	switch param.Type {
	case "query":
		params := map[string]string{param.Name: value}
		return s.client.Get(path, params)
	case "body":
		body := fmt.Sprintf(`{"%s": "%s"}`, param.Name, value)
		return s.client.Post(path, []byte(body))
	case "path":
		return s.client.Get(path, nil)
	default:
		return nil, fmt.Errorf("不支持的参数类型: %s", param.Type)
	}
}
```

- [ ] **Step 3.2: Commit XSS 检测器更新**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/xss.go
git commit -m "feat: update XSS scanner to use API catalog

- Use APICatalog to get all endpoints
- Filter endpoints for XSS testing
- Test string type parameters
- Focus on search, name, description endpoints"
```

---

## Task 4: 更新越权检测器使用新接口定义

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/authz.go`

**Purpose:** 更新越权检测器，覆盖所有需要权限的接口

- [ ] **Step 4.1: 更新 AuthzScanner 使用 APICatalog**

```go
// 修改 Scan 方法使用 APICatalog
func (s *AuthzScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = utils.NewHTTPClient(target, options.Timeout)

	// 设置认证信息
	if options.AuthToken != "" {
		s.client.SetJWTToken(options.AuthToken)
	}
	for key, value := range options.Headers {
		s.client.SetHeader(key, value)
	}
	for key, value := range options.Cookies {
		s.client.SetCookie(key, value)
	}

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target
	
	// 测试水平越权（资源访问）
	jwtEndpoints := catalog.GetProtectedEndpoints()
	for _, endpoint := range jwtEndpoints {
		// 检查是否有资源参数
		for _, param := range endpoint.Parameters {
			if param.Type == "path" && (param.Name == "id" || 
			   param.Name == "product_id" || param.Name == "metric_id") {
				vuln := s.testHorizontalAuthzWithEndpoint(endpoint, param)
				if vuln != nil {
					vulnerabilities = append(vulnerabilities, *vuln)
				}
				break
			}
		}
	}

	// 测试垂直越权（管理员接口）
	adminEndpoints := catalog.Categories["admin"].Subcategories
	for _, subcategory := range adminEndpoints {
		for _, endpoint := range subcategory.Endpoints {
			vuln := s.testVerticalAuthzWithEndpoint(endpoint)
			if vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 测试未认证访问（JWT 保护接口）
	for _, endpoint := range jwtEndpoints {
		vuln := s.testUnauthenticatedAccessWithEndpoint(endpoint)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities, nil
}

// testHorizontalAuthzWithEndpoint 测试水平越权
func (s *AuthzScanner) testHorizontalAuthzWithEndpoint(endpoint config.Endpoint, param config.Parameter) *scanner.Vulnerability {
	testIDs := []string{"9999", "10000", "00000000000000000000"}

	for _, testID := range testIDs {
		path := endpoint.Path
		for _, p := range endpoint.Parameters {
			if p.Type == "path" {
				path = strings.Replace(path, ":"+p.Name, testID, -1)
			}
		}

		var resp *utils.HTTPResponse
		var err error

		switch endpoint.Method {
		case "GET":
			resp, err = s.client.Get(path, nil)
		case "POST":
			resp, err = s.client.Post(path, []byte("{}"))
		case "PUT":
			resp, err = s.client.Put(path, []byte("{}"))
		case "DELETE":
			resp, err = s.client.Delete(path)
		default:
			continue
		}

		if err != nil {
			continue
		}

		if resp.IsSuccess() {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeAuthz,
				"水平越权访问漏洞",
				scanner.SeverityHigh,
			)
			vuln.URL = resp.URL
			vuln.Method = endpoint.Method
			vuln.Parameter = param.Name
			vuln.Payload = testID
			vuln.Evidence = fmt.Sprintf("使用 ID %s 成功访问资源", testID)
			vuln.Description = fmt.Sprintf("在 %s 接口中发现水平越权漏洞", endpoint.Path)
			vuln.Remediation = "在服务端验证用户是否有权限访问请求的资源"
			vuln.CWE = "CWE-639"
			vuln.CVSS = 8.2
			vuln.Scanner = s.Name()
			return vuln
		}
	}

	return nil
}

// testVerticalAuthzWithEndpoint 测试垂直越权
func (s *AuthzScanner) testVerticalAuthzWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	// 清除认证
	oldClient := s.client
	s.client = utils.NewHTTPClient(oldClient.BaseURL, oldClient.Timeout)

	var resp *utils.HTTPResponse
	var err error

	switch endpoint.Method {
	case "GET":
		resp, err = s.client.Get(endpoint.Path, nil)
	case "POST":
		resp, err = s.client.Post(endpoint.Path, []byte("{}"))
	case "PUT":
		resp, err = s.client.Put(endpoint.Path, []byte("{}"))
	case "DELETE":
		resp, err = s.client.Delete(endpoint.Path)
	}

	s.client = oldClient

	if err != nil {
		return nil
	}

	if resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthz,
			"垂直越权访问漏洞",
			scanner.SeverityCritical,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = "未认证成功访问管理员接口"
		vuln.Description = fmt.Sprintf("在 %s 管理员接口中发现垂直越权漏洞", endpoint.Path)
		vuln.Remediation = "在所有管理员接口上强制实施身份验证和授权检查"
		vuln.CWE = "CWE-306"
		vuln.CVSS = 9.1
		vuln.Scanner = s.Name()
		return vuln
	}

	return nil
}

// testUnauthenticatedAccessWithEndpoint 测试未认证访问
func (s *AuthzScanner) testUnauthenticatedAccessWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	oldClient := s.client
	s.client = utils.NewHTTPClient(oldClient.BaseURL, oldClient.Timeout)

	var resp *utils.HTTPResponse
	var err error

	switch endpoint.Method {
	case "GET":
		resp, err = s.client.Get(endpoint.Path, nil)
	case "POST":
		resp, err = s.client.Post(endpoint.Path, []byte("{}"))
	case "PUT":
		resp, err = s.client.Put(endpoint.Path, []byte("{}"))
	case "DELETE":
		resp, err = s.client.Delete(endpoint.Path)
	}

	s.client = oldClient

	if err != nil {
		return nil
	}

	if resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"未认证访问漏洞",
			scanner.SeverityHigh,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = "未认证成功访问需要认证的接口"
		vuln.Description = fmt.Sprintf("在 %s 接口中发现未认证访问漏洞", endpoint.Path)
		vuln.Remediation = "在所有需要认证的接口上实施身份验证中间件"
		vuln.CWE = "CWE-306"
		vuln.CVSS = 7.5
		vuln.Scanner = s.Name()
		return vuln
	}

	return nil
}
```

- [ ] **Step 4.2: Commit 越权检测器更新**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/authz.go
git commit -m "feat: update authz scanner to use API catalog

- Test horizontal privilege escalation on all protected endpoints
- Test vertical privilege escalation on admin endpoints
- Test unauthenticated access on JWT protected endpoints
- Use APICatalog for endpoint discovery"
```

---

## Task 5: 更新 API 安全扫描器覆盖所有接口

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/api_scanner.go`

**Purpose:** 更新 API 安全扫描器，覆盖所有接口的安全测试

- [ ] **Step 5.1: 更新 APIScanner 使用 APICatalog**

```go
// 修改 Scan 方法使用 APICatalog
func (s *APIScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = utils.NewHTTPClient(target, options.Timeout)

	// 设置认证信息
	if options.AuthToken != "" {
		s.client.SetJWTToken(options.AuthToken)
	}
	for key, value := range options.Headers {
		s.client.SetHeader(key, value)
	}
	for key, value := range options.Cookies {
		s.client.SetCookie(key, value)
	}

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 对所有类别执行安全测试
	tests := []struct {
		name string
		fn   func(config.Endpoint) *scanner.Vulnerability
	}{
		{"CORS", s.testCORSWithEndpoint},
		{"SecurityHeaders", s.testSecurityHeadersWithEndpoint},
		{"HTTPMethods", s.testHTTPMethodsWithEndpoint},
		{"SensitiveFiles", s.testSensitiveFiles},
	}

	// 测试公开端点
	for _, endpoint := range catalog.GetPublicEndpoints() {
		for _, test := range tests {
			if vuln := test.fn(endpoint); vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 测试认证端点
	for _, endpoint := range catalog.GetProtectedEndpoints() {
		for _, test := range tests {
			if vuln := test.fn(endpoint); vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	return vulnerabilities, nil
}

// testCORSWithEndpoint 测试 CORS 配置
func (s *APIScanner) testCORSWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	s.client.SetHeader("Origin", "https://evil.com")

	resp, err := s.client.Get(endpoint.Path, nil)
	if err != nil {
		return nil
	}

	acao := resp.Headers.Get("Access-Control-Allow-Origin")
	acac := resp.Headers.Get("Access-Control-Allow-Credentials")

	if acao == "*" || acao == "https://evil.com" {
		if acac == "true" {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"CORS 配置错误（允许任意来源带凭证）",
				scanner.SeverityHigh,
			)
			vuln.URL = resp.URL
			vuln.Method = endpoint.Method
			vuln.Evidence = fmt.Sprintf("Access-Control-Allow-Origin: %s, Access-Control-Allow-Credentials: %s", acao, acac)
			vuln.Description = "CORS 配置允许任意来源访问且允许携带凭证"
			vuln.Remediation = "限制 CORS 允许的 Origin 为白名单"
			vuln.CWE = "CWE-942"
			vuln.CVSS = 6.5
			vuln.Scanner = s.Name()
			return vuln
		}
	}

	return nil
}

// testSecurityHeadersWithEndpoint 测试安全响应头
func (s *APIScanner) testSecurityHeadersWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	resp, err := s.client.Get(endpoint.Path, nil)
	if err != nil {
		return nil
	}

	requiredHeaders := []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"X-XSS-Protection",
	}

	missing := []string{}
	for _, header := range requiredHeaders {
		if resp.Headers.Get(header) == "" {
			missing = append(missing, header)
		}
	}

	if len(missing) >= 2 {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeMisconfig,
			"缺少安全响应头",
			scanner.SeverityMedium,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = fmt.Sprintf("缺少以下安全响应头: %s", strings.Join(missing, ", "))
		vuln.Description = "API 响应缺少重要的安全响应头"
		vuln.Remediation = "添加 X-Content-Type-Options, X-Frame-Options, X-XSS-Protection 等响应头"
		vuln.CWE = "CWE-693"
		vuln.CVSS = 5.3
		vuln.Scanner = s.Name()
		return vuln
	}

	return nil
}

// testHTTPMethodsWithEndpoint 测试 HTTP 方法
func (s *APIScanner) testHTTPMethodsWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	if endpoint.Method != "GET" {
		return nil
	}

	dangerousMethods := []string{"TRACE", "TRACK"}

	for _, method := range dangerousMethods {
		req, _ := http.NewRequest(method, s.client.BaseURL+endpoint.Path, nil)
		resp, err := s.client.Client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()

		if resp.StatusCode != 405 && resp.StatusCode != 501 {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"危险的 HTTP 方法启用 (XST)",
				scanner.SeverityMedium,
			)
			vuln.URL = s.client.BaseURL + endpoint.Path
			vuln.Method = method
			vuln.Evidence = fmt.Sprintf("服务器允许 %s 方法", method)
			vuln.Description = "服务器允许 TRACE/TRACK HTTP 方法，存在 XST 攻击风险"
			vuln.Remediation = "禁用 TRACE 和 TRACK HTTP 方法"
			vuln.CWE = "CWE-693"
			vuln.CVSS = 5.3
			vuln.Scanner = s.Name()
			return vuln
		}
	}

	return nil
}
```

- [ ] **Step 5.2: Commit API 安全扫描器更新**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/api_scanner.go
git commit -m "feat: update API scanner to cover all endpoints from catalog

- Test CORS configuration on all endpoints
- Check security headers on all endpoints
- Test for dangerous HTTP methods
- Scan for sensitive files"
```

---

## Task 6: 创建 API 接口发现工具

**Files:**
- Create: `GoodNewsRingSecurityTests/pkg/scanner/api_discovery.go`

**Purpose:** 创建工具用于动态发现和验证 API 端点

- [ ] **Step 6.1: 实现 API 发现工具**

```go
// GoodNewsRingSecurityTests/pkg/scanner/api_discovery.go
package scanner

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// APIDiscovery API 发现工具
type APIDiscovery struct {
	client  *utils.HTTPClient
	catalog *config.APICatalog
}

// NewAPIDiscovery 创建 API 发现工具
func NewAPIDiscovery(baseURL string) *APIDiscovery {
	return &APIDiscovery{
		client:  utils.NewHTTPClient(baseURL, 30),
		catalog: config.GetDefaultAPICatalog(),
	}
}

// SetAuthToken 设置认证 Token
func (d *APIDiscovery) SetAuthToken(token string) {
	if token != "" {
		d.client.SetJWTToken(token)
	}
}

// DiscoverAllEndpoints 发现所有端点
func (d *APIDiscovery) DiscoverAllEndpoints() (*EndpointDiscoveryResult, error) {
	result := &EndpointDiscoveryResult{
		TotalEndpoints:      len(d.catalog.GetAllEndpoints()),
		PublicEndpoints:     []config.Endpoint{},
		ProtectedEndpoints:  []config.Endpoint{},
		AdminEndpoints:      []config.Endpoint{},
		UnreachableEndpoints: []config.Endpoint{},
	}

	for _, endpoint := range d.catalog.GetPublicEndpoints() {
		if d.isEndpointReachable(endpoint) {
			result.PublicEndpoints = append(result.PublicEndpoints, endpoint)
		} else {
			result.UnreachableEndpoints = append(result.UnreachableEndpoints, endpoint)
		}
	}

	for _, endpoint := range d.catalog.GetProtectedEndpoints() {
		if d.isEndpointReachable(endpoint) {
			result.ProtectedEndpoints = append(result.ProtectedEndpoints, endpoint)
		} else {
			result.UnreachableEndpoints = append(result.UnreachableEndpoints, endpoint)
		}
	}

	return result, nil
}

// isEndpointReachable 检查端点是否可达
func (d *APIDiscovery) isEndpointReachable(endpoint config.Endpoint) bool {
	var resp *utils.HTTPResponse
	var err error

	// 使用默认路径参数值
	path := endpoint.Path
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	switch endpoint.Method {
	case "GET":
		resp, err = d.client.Get(path, nil)
	case "POST":
		resp, err = d.client.Post(path, []byte("{}"))
	case "PUT":
		resp, err = d.client.Put(path, []byte("{}"))
	case "DELETE":
		resp, err = d.client.Delete(path)
	case "PATCH":
		resp, err = d.client.Get(path, nil) // PATCH 简化为 GET
	default:
		return false
	}

	if err != nil {
		return false
	}

	// 只要不是 404 就认为端点存在
	return resp.StatusCode != http.StatusNotFound
}

// GetEndpointStats 获取端点统计
func (d *APIDiscovery) GetEndpointStats() map[string]int {
	stats := make(map[string]int)

	for categoryName, category := range d.catalog.Categories {
		count := len(category.Endpoints)
		for _, sub := range category.Subcategories {
			count += len(sub.Endpoints)
		}
		stats[categoryName] = count
	}

	return stats
}

// ExportToJSON 导出端点信息到 JSON
func (d *APIDiscovery) ExportToJSON() (string, error) {
	data := map[string]interface{}{
		"version":   d.catalog.Version,
		"base_url":  d.catalog.BaseURL,
		"endpoints": d.catalog.GetAllEndpoints(),
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}

// EndpointDiscoveryResult 端点发现结果
type EndpointDiscoveryResult struct {
	TotalEndpoints       int               `json:"total_endpoints"`
	PublicEndpoints      []config.Endpoint `json:"public_endpoints"`
	ProtectedEndpoints   []config.Endpoint `json:"protected_endpoints"`
	AdminEndpoints       []config.Endpoint `json:"admin_endpoints"`
	UnreachableEndpoints []config.Endpoint `json:"unreachable_endpoints"`
}

// PrintSummary 打印摘要
func (r *EndpointDiscoveryResult) PrintSummary() {
	fmt.Printf("API 端点发现摘要:\n")
	fmt.Printf("  总端点数: %d\n", r.TotalEndpoints)
	fmt.Printf("  公开端点: %d\n", len(r.PublicEndpoints))
	fmt.Printf("  认证端点: %d\n", len(r.ProtectedEndpoints))
	fmt.Printf("  管理员端点: %d\n", len(r.AdminEndpoints))
	fmt.Printf("  不可达端点: %d\n", len(r.UnreachableEndpoints))
}
```

- [ ] **Step 6.2: Commit API 发现工具**

```bash
cd GoodNewsRingSecurityTests
git add pkg/scanner/api_discovery.go
git commit -m "feat: add API discovery tool

- Discover all endpoints from API catalog
- Check endpoint reachability
- Categorize endpoints by access level
- Export endpoint information to JSON"
```

---

## Task 7: 更新扫描器主程序支持全接口扫描

**Files:**
- Modify: `GoodNewsRingSecurityTests/cmd/scanner/main.go`

**Purpose:** 更新主程序，支持使用 API 目录进行全接口扫描

- [ ] **Step 7.1: 添加 API 目录扫描选项**

```go
// 在 main.go 中添加新标志
var (
	// ... 现有标志 ...
	listEndpointsFlag = flag.Bool("list-endpoints", false, "列出所有 API 端点")
	discoverFlag     = flag.Bool("discover", false, "发现并测试所有可用端点")
	categoryFlag     = flag.String("category", "", "扫描特定类别: public, jwt, admin, all")
)

// 在 main 函数中添加处理
func main() {
	// ... 现有代码 ...

	// 如果请求列出端点
	if *listEndpointsFlag {
		listAllEndpoints()
		return
	}

	// 如果请求发现端点
	if *discoverFlag {
		discoverAndScan(*targetFlag, scanOptions)
		return
	}

	// ... 现有扫描代码 ...
}

// listAllEndpoints 列出所有 API 端点
func listAllEndpoints() {
	catalog := config.GetDefaultAPICatalog()
	
	fmt.Println(color.CyanString("╔══════════════════════════════════════════════════════════╗"))
	fmt.Println(color.CyanString("║              GoodNewsRing API 端点列表                    ║"))
	fmt.Println(color.CyanString("╚══════════════════════════════════════════════════════════╝"))
	fmt.Println()

	for categoryName, category := range catalog.Categories {
		fmt.Printf(color.YellowString("\n【%s】\n"), category.Name)
		fmt.Println(strings.Repeat("-", 50))
		
		if len(category.Endpoints) > 0 {
			for _, endpoint := range category.Endpoints {
				fmt.Printf("  %-6s %s\n", endpoint.Method, endpoint.Path)
				fmt.Printf("         %s\n", endpoint.Description)
			}
		}
		
		for subName, subcategory := range category.Subcategories {
			fmt.Printf("\n  > %s:\n", subcategory.Name)
			for _, endpoint := range subcategory.Endpoints {
				fmt.Printf("    %-6s %s\n", endpoint.Method, endpoint.Path)
			}
		}
	}

	fmt.Printf("\n总计: %d 个端点\n", len(catalog.GetAllEndpoints()))
}

// discoverAndScan 发现并扫描端点
func discoverAndScan(target string, options *scanner.ScanOptions) {
	fmt.Println(color.CyanString("[*] 正在发现 API 端点..."))
	
	discovery := scanner.NewAPIDiscovery(target)
	if options.AuthToken != "" {
		discovery.SetAuthToken(options.AuthToken)
	}

	result, err := discovery.DiscoverAllEndpoints()
	if err != nil {
		color.Red("[✗] 端点发现失败: %v", err)
		return
	}

	result.PrintSummary()

	// 继续执行扫描
	executeScan(target, options)
}
```

- [ ] **Step 7.2: Commit 主程序更新**

```bash
cd GoodNewsRingSecurityTests
git add cmd/scanner/main.go
git commit -m "feat: update scanner CLI with API catalog support

- Add --list-endpoints flag to list all API endpoints
- Add --discover flag to discover and test available endpoints
- Add --category flag to scan specific endpoint categories
- Display endpoint summary after discovery"
```

---

## Task 8: 验证和最终测试

**Files:**
- Execute: Build and test commands

**Purpose:** 验证所有更新后的组件正常工作

- [ ] **Step 8.1: 构建并验证**

```bash
cd GoodNewsRingSecurityTests
go mod tidy
go build -o gnr-security-scanner cmd/scanner/main.go
```

Expected: Build succeeds

- [ ] **Step 8.2: 测试端点列表功能**

```bash
./gnr-security-scanner -list-endpoints
```

Expected: Shows all 100+ endpoints categorized

- [ ] **Step 8.3: 运行完整扫描**

```bash
./gnr-security-scanner -target http://localhost:58306 -all -output reports
```

Expected: Scan covers all available endpoints

- [ ] **Step 8.4: 最终 Commit**

```bash
git add -A
git commit -m "feat: complete API coverage for security scanner

- Cover all 100+ API endpoints with security tests
- Add API catalog with comprehensive endpoint definitions
- Update all detectors to use centralized endpoint catalog
- Add API discovery tool for dynamic endpoint testing
- Support categorized scanning (public, jwt, admin)"
```

---

## 成功标准

- ✅ API 目录包含所有 100+ 接口定义
- ✅ SQL 注入检测覆盖所有带参数的接口
- ✅ XSS 检测覆盖所有字符串参数接口
- ✅ 越权检测覆盖所有认证接口
- ✅ API 安全检测覆盖所有接口
- ✅ 支持按类别扫描（公开/认证/管理员）
- ✅ 支持端点发现和列出功能
- ✅ 所有组件编译和运行正常

---

## 接口覆盖统计

| 类别 | 端点数量 | 检测覆盖 |
|------|----------|----------|
| 公开接口 | 13 | SQL, XSS, API |
| JWT 认证接口 | 90+ | SQL, XSS, Authz, API |
| API Token 接口 | 1 | SQL, XSS, API |
| 管理员接口 | 13 | SQL, XSS, Authz, API |
| WebSocket | 1 | API |
| **总计** | **118+** | **全面覆盖** |

