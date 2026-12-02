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
	Type         string `json:"type" yaml:"type"`                 // query, body, path, header
	DataType     string `json:"data_type" yaml:"data_type"`       // string, int, float, bool, array, object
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
					"api_tokens":           {Name: "API Token 管理", Endpoints: getAPITokenEndpoints()},
					"dashboard":            {Name: "仪表板", Endpoints: getDashboardEndpoints()},
					"products":             {Name: "产品管理", Endpoints: getProductEndpoints()},
					"product_dashboard":    {Name: "产品大屏设置", Endpoints: getProductDashboardEndpoints()},
					"notifications":        {Name: "通知管理", Endpoints: getNotificationEndpoints()},
					"notification_records": {Name: "通知记录", Endpoints: getNotificationRecordEndpoints()},
					"scraper":              {Name: "采集器", Endpoints: getScraperEndpoints()},
					"security":             {Name: "安全验证", Endpoints: getSecurityEndpoints()},
					"invitations":          {Name: "产品邀请", Endpoints: getInvitationEndpoints()},
					"messages":             {Name: "消息管理", Endpoints: getMessageEndpoints()},
					"pinned_products":      {Name: "Pin 产品", Endpoints: getPinnedProductEndpoints()},
					"metrics":              {Name: "指标管理", Endpoints: getMetricEndpoints()},
					"alerts":               {Name: "提醒配置", Endpoints: getAlertEndpoints()},
					"github":               {Name: "GitHub 集成", Endpoints: getGitHubEndpoints()},
					"github_api_tokens":    {Name: "GitHub API Token", Endpoints: getGitHubAPITokenEndpoints()},
					"screen_events":        {Name: "大屏事件", Endpoints: getScreenEventEndpoints()},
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
					"user_management": {Name: "用户管理", Endpoints: getAdminUserEndpoints()},
					"scheduled_tasks": {Name: "定时任务", Endpoints: getAdminTaskEndpoints()},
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
