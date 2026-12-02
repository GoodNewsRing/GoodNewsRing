# All Endpoints Support API Token Auth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: `superpowers:subagent-driven-development`
> Steps use checkbox (`- [ ]`) syntax.

**Goal:** 改造认证体系，让所有 API 端点同时支持 JWT Session Auth 和 API Token Auth，Agent 通过 `X-API-Token` 或 `Authorization: Bearer <api-token>` 即可访问全部能力

**Architecture:** 请求 → `AuthMiddleware`（先尝试 JWT，失败则尝试 API Token）→ 设置统一 context keys（user + user_id + auth_type + token_type + scope）→ handler 中通过 `RequireScope` 中间件执行 scope 权限校验。JWT 请求正常通过，API Token 请求受 scope 限制。

**Tech Stack:** Go 1.23, Gin, GORM, 现有 MultiLevelApiTokenMiddleware + ApiTokenPermissions

**Scope:** Medium
**Risk:** Medium

**Risks:**
- Task 1 修改 `AuthMiddleware` 为双模式，如果 API Token 解析逻辑有 bug 可能影响 JWT 用户 → 缓解：JWT 优先解析，API Token 仅在 JWT 失败时尝试
- Task 3 添加 scope 权限校验，如果遗漏某个 handler，scoped token 会获得超出预期的权限 → 缓解：在路由注册层统一添加 scope 中间件，而非依赖每个 handler 自行检查
- `admin_handler.go` 中 `adminUser, _ := c.Get("user")` 忽略 exists 检查，可能 panic → 缓解：双模式中间件始终设置 user 或返回 401

**Autonomy Level:** Full

---

### Task 1: 改造 AuthMiddleware 为双模式认证 + 创建 scope 中间件

**Depends on:** None
**Files:**
- Modify: `GoodNewsRingApiServer/internal/middleware/auth.go:14-56`（替换 `AuthMiddleware` 函数）
- Create: `GoodNewsRingApiServer/internal/middleware/scope.go`

- [ ] **Step 1: 修改 AuthMiddleware 以支持双模式认证（JWT 优先 + API Token 回退）**

文件: `GoodNewsRingApiServer/internal/middleware/auth.go:14-56`（替换整个 `AuthMiddleware` 函数）

```go
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		// 优先尝试 JWT 认证
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := auth.ParseToken(tokenString)
			if err == nil {
				var user models.User
				if err := database.DB.First(&user, claims.UserID).Error; err != nil {
					c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
					c.Abort()
					return
				}
				if user.IsBanned {
					c.JSON(http.StatusForbidden, gin.H{"error": "User is banned"})
					c.Abort()
					return
				}
				c.Set("user", user)
				c.Set("user_id", user.ID)
				c.Set("auth_type", "jwt")
				c.Next()
				return
			}
		}

		// JWT 失败，尝试 API Token 认证
		apiToken := c.GetHeader("X-API-Token")
		if apiToken == "" && authHeader != "" {
			apiToken = strings.TrimPrefix(authHeader, "Bearer ")
		}
		if apiToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
			c.Abort()
			return
		}

		// 查找多级 API Token
		var token models.ApiToken
		if err := database.DB.Where("token = ? AND is_active = ?", apiToken, true).
			Preload("User").Preload("Product").Preload("Metric").First(&token).Error; err == nil {

			if token.IsExpired() {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "API token expired"})
				c.Abort()
				return
			}
			if token.User.IsBanned {
				c.JSON(http.StatusForbidden, gin.H{"error": "User is banned"})
				c.Abort()
				return
			}

			database.DB.Model(&token).Update("last_used_at", time.Now())

			c.Set("api_token", token)
			c.Set("user", token.User)
			c.Set("user_id", token.User.ID)
			c.Set("token_type", string(token.Type))
			c.Set("auth_type", "api_token")
			if token.ProductID != nil {
				c.Set("product_id", *token.ProductID)
			}
			if token.MetricID != nil {
				c.Set("metric_id", *token.MetricID)
			}
			c.Next()
			return
		}

		// 回退到旧版 user.api_token
		var user models.User
		if err := database.DB.Where("api_token = ?", apiToken).First(&user).Error; err == nil {
			if user.IsBanned {
				c.JSON(http.StatusForbidden, gin.H{"error": "User is banned"})
				c.Abort()
				return
			}
			c.Set("user", user)
			c.Set("user_id", user.ID)
			c.Set("token_type", "user")
			c.Set("auth_type", "api_token")
			c.Next()
			return
		}

		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		c.Abort()
	}
}
```

- [ ] **Step 2: 创建 scope.go — 权限校验中间件和辅助函数**

文件: `GoodNewsRingApiServer/internal/middleware/scope.go`

```go
package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/models"
)

// RequireUserToken 确保认证为 user 级别（JWT 或 user-level API Token）
func RequireUserToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		authType, _ := c.Get("auth_type")
		if authType == "jwt" {
			c.Next()
			return
		}
		tokenType, _ := c.Get("token_type")
		if tokenType == "user" {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "This operation requires a user-level API token"})
		c.Abort()
	}
}

// RequireProductAccess 确保有权限访问 URL 中的 :product_id 或 :id 参数指定的产品
func RequireProductAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		authType, _ := c.Get("auth_type")
		if authType == "jwt" {
			c.Next()
			return
		}

		tokenType, _ := c.Get("token_type")
		switch tokenType {
		case "user":
			c.Next()
			return
		case "product":
			productIDStr := c.Param("product_id")
			if productIDStr == "" {
				productIDStr = c.Param("id")
			}
			tokenProductID, exists := c.Get("product_id")
			if exists && productIDStr != "" {
				paramID, err := strconv.ParseUint(productIDStr, 10, 32)
				if err == nil && uint(paramID) == tokenProductID.(uint) {
					c.Next()
					return
				}
			}
			c.JSON(http.StatusForbidden, gin.H{"error": "API token does not have access to this product"})
			c.Abort()
			return
		default:
			c.JSON(http.StatusForbidden, gin.H{"error": "API token scope insufficient for product access"})
			c.Abort()
			return
		}
	}
}

// RequireMetricAccess 确保有权限访问 URL 中的 :metric_id 参数指定的指标
func RequireMetricAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		authType, _ := c.Get("auth_type")
		if authType == "jwt" {
			c.Next()
			return
		}

		tokenType, _ := c.Get("token_type")
		switch tokenType {
		case "user":
			c.Next()
			return
		case "product":
			c.Next()
			return
		case "metric":
			metricIDStr := c.Param("metric_id")
			if metricIDStr == "" {
				metricIDStr = c.Param("id")
			}
			tokenMetricID, exists := c.Get("metric_id")
			if exists && metricIDStr != "" {
				paramID, err := strconv.ParseUint(metricIDStr, 10, 32)
				if err == nil && uint(paramID) == tokenMetricID.(uint) {
					c.Next()
					return
				}
			}
			c.JSON(http.StatusForbidden, gin.H{"error": "API token does not have access to this metric"})
			c.Abort()
			return
		default:
			c.JSON(http.StatusForbidden, gin.H{"error": "API token scope insufficient"})
			c.About()
			return
		}
	}
}

// IsApiTokenAuth 检查当前请求是否通过 API Token 认证
func IsApiTokenAuth(c *gin.Context) bool {
	authType, _ := c.Get("auth_type")
	return authType == "api_token"
}

// GetTokenType 获取当前 token 类型
func GetTokenType(c *gin.Context) string {
	tokenType, _ := c.Get("token_type")
	if t, ok := tokenType.(string); ok {
		return t
	}
	return ""
}

// GetApiToken 获取当前 API Token 对象
func GetApiToken(c *gin.Context) *models.ApiToken {
	token, exists := c.Get("api_token")
	if !exists {
		return nil
	}
	if t, ok := token.(models.ApiToken); ok {
		return &t
	}
	return nil
}
```

- [ ] **Step 3: 确保 auth.go import 包含 strings 和 time**

文件: `GoodNewsRingApiServer/internal/middleware/auth.go:1-10`（import 块）

在 import 中添加 `"strings"` 和 `"time"`（如果尚未包含）。

- [ ] **Step 4: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go build ./internal/middleware/`
Expected:
  - Exit code: 0

- [ ] **Step 5: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && git add internal/middleware/auth.go internal/middleware/scope.go && git commit -m "feat(auth): refactor AuthMiddleware to support both JWT and API Token auth with scope middleware"`

---

### Task 2: 简化路由注册 — 移除独立 apiToken 路由组 + 添加 scope 中间件

**Depends on:** Task 1
**Files:**
- Modify: `GoodNewsRingApiServer/internal/handlers/routes.go`

- [ ] **Step 1: 移除独立的 apiToken 路由组**

文件: `GoodNewsRingApiServer/internal/handlers/routes.go:236-241`

删除整个 `apiToken` 路由组：

```go
// 删除这段代码：
apiToken := api.Group("/api-token")
apiToken.Use(middleware.MultiLevelApiTokenMiddleware())
{
    apiToken.POST("/metrics/:metric_id/report", metricHandler.ReportMetricByApiToken)
}
```

现在 `authenticated` 路由组已支持 API Token，`/api/metrics/:metric_id/report` 可直接通过 API Token 访问。

- [ ] **Step 2: 在 authenticated 路由组中为需要 scope 限制的端点添加中间件**

文件: `GoodNewsRingApiServer/internal/handlers/routes.go:97-234`

在 `authenticated` 路由组内，对以下端点路由添加 scope 中间件。**JWT 认证的请求不受影响**（scope 中间件中 JWT 直接 `c.Next()`），只有 API Token 请求受 scope 限制。

需要添加 scope 中间件的端点（按资源类型）：

**产品资源（添加 `RequireProductAccess`）：**
```go
authenticated.GET("/products/:id", middleware.RequireProductAccess(), productHandler.GetProduct)
authenticated.PUT("/products/:id", middleware.RequireProductAccess(), productHandler.UpdateProduct)
authenticated.DELETE("/products/:id", middleware.RequireProductAccess(), productHandler.DeleteProduct)
authenticated.GET("/products/:id/metrics", middleware.RequireProductAccess(), metricHandler.GetProductMetrics)
authenticated.GET("/products/:id/dashboard", middleware.RequireProductAccess(), dashboardHandler.GetProductDashboard)
authenticated.GET("/products/:id/members", middleware.RequireProductAccess(), productHandler.GetProductMembers)
authenticated.POST("/products/:id/members", middleware.RequireProductAccess(), productHandler.AddMember)
authenticated.DELETE("/products/:id/members/:user_id", middleware.RequireProductAccess(), productHandler.RemoveMember)
authenticated.GET("/products/:id/notifications", middleware.RequireProductAccess(), productNotificationHandler.GetProductNotifications)
authenticated.POST("/products/:id/notifications", middleware.RequireProductAccess(), productNotificationHandler.CreateNotification)
authenticated.GET("/products/:id/invitations", middleware.RequireProductAccess(), productInvitationHandler.GetProductInvitations)
authenticated.POST("/products/:id/invitations", middleware.RequireProductAccess(), productInvitationHandler.CreateInvitation)
authenticated.POST("/products/:id/pin", middleware.RequireProductAccess(), pinnedProductHandler.PinProduct)
authenticated.DELETE("/products/:id/pin", middleware.RequireProductAccess(), pinnedProductHandler.UnpinProduct)
```

**指标资源（添加 `RequireMetricAccess`）：**
```go
authenticated.GET("/metrics/:metric_id", middleware.RequireMetricAccess(), metricHandler.GetMetric)
authenticated.PUT("/metrics/:metric_id", middleware.RequireMetricAccess(), metricHandler.UpdateMetric)
authenticated.DELETE("/metrics/:metric_id", middleware.RequireMetricAccess(), metricHandler.DeleteMetric)
authenticated.PATCH("/metrics/:metric_id/toggle", middleware.RequireMetricAccess(), metricHandler.ToggleMetricStatus)
authenticated.GET("/metrics/:metric_id/history", middleware.RequireMetricAccess(), metricHandler.GetMetricHistory)
authenticated.POST("/metrics/:metric_id/report", middleware.RequireMetricAccess(), metricHandler.ReportMetric)
authenticated.POST("/metrics/:metric_id/trigger-pull", middleware.RequireMetricAccess(), metricHandler.TriggerHttpPull)
```

**指标告警资源（添加 `RequireMetricAccess`）：**
```go
authenticated.POST("/metrics/:metric_id/alerts", middleware.RequireMetricAccess(), metricAlertHandler.CreateAlert)
authenticated.GET("/metrics/:metric_id/alerts", middleware.RequireMetricAccess(), metricAlertHandler.GetMetricAlerts)
```

**用户级操作（添加 `RequireUserToken`）：**
```go
authenticated.POST("/products", middleware.RequireUserToken(), productHandler.CreateProduct)
authenticated.GET("/products", productHandler.GetUserProducts)
```

**注意：** `GET /products`（列表）不需要 scope 中间件，因为 API Token 的 user 类型已经限制了只能看到自己的产品，product 类型需要自己看到对应产品列表。

- [ ] **Step 3: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go build ./internal/handlers/`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && git add internal/handlers/routes.go && git commit -m "refactor(routes): remove standalone apiToken group, add scope middleware to authenticated routes"`

---

### Task 3: 改造 ReportMetric handler 以支持双模式认证

**Depends on:** Task 1, Task 2
**Files:**
- Modify: `GoodNewsRingApiServer/internal/handlers/metric_handler.go:191-247`（修改 `ReportMetric` 函数）
- Modify: `GoodNewsRingApiServer/internal/handlers/metric_handler.go:250-338`（移除 `ReportMetricByApiToken` 函数）

- [ ] **Step 1: 修改 ReportMetric 以支持 API Token scope**

文件: `GoodNewsRingApiServer/internal/handlers/metric_handler.go:191-247`

在 `ReportMetric` 函数的权限校验部分，添加 API Token scope 检查。当 `auth_type` 为 `api_token` 时，根据 `token_type` 执行不同的权限校验（与原 `ReportMetricByApiToken` 逻辑一致）。

```go
func (h *MetricHandler) ReportMetric(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	metricIDStr := c.Param("metric_id")
	metricID, err := strconv.ParseUint(metricIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metric ID"})
		return
	}

	// 查找指标
	var metric models.Metric
	if err := database.DB.First(&metric, uint(metricID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Metric not found"})
		return
	}

	// 权限校验：根据认证类型执行不同检查
	authType, _ := c.Get("auth_type")
	if authType == "api_token" {
		tokenType, _ := c.Get("token_type")
		switch tokenType {
		case "metric":
			tokenMetricID, exists := c.Get("metric_id")
			if !exists || tokenMetricID.(uint) != uint(metricID) {
				c.JSON(http.StatusForbidden, gin.H{"error": "API token does not have access to this metric"})
				return
			}
		case "product":
			tokenProductID, exists := c.Get("product_id")
			if !exists || tokenProductID.(uint) != metric.ProductID {
				c.JSON(http.StatusForbidden, gin.H{"error": "API token does not have access to this product's metrics"})
				return
			}
		case "user":
			// user-level token 走正常权限检查
		default:
			c.JSON(http.StatusForbidden, gin.H{"error": "Invalid token type"})
			return
		}
	}

	// JWT 和 user-level token 的权限检查
	if authType == "jwt" || (authType == "api_token" && c.GetString("token_type") == "user") {
		userInterface, exists := c.Get("user")
		if exists {
			user := userInterface.(models.User)
			if !user.IsAdmin {
				var member models.ProductMember
				if err := database.DB.Where("product_id = ? AND user_id = ?", metric.ProductID, userID.(uint)).First(&member).Error; err != nil {
					var product models.Product
					if database.DB.First(&product, metric.ProductID).Error != nil || product.OwnerID != userID.(uint) {
						c.JSON(http.StatusForbidden, gin.H{"error": "No permission to report this metric"})
						return
					}
				}
			}
		}
	}

	var report models.MetricReport
	if err := c.ShouldBindJSON(&report); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	report.MetricID = uint(metricID)
	report.UserID = userID.(uint)

	if err := database.DB.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create report"})
		return
	}

	// 触发通知检查（异步）
	go h.checkAndNotify(metric, report.Value)

	c.JSON(http.StatusOK, gin.H{"message": "Metric reported successfully", "report": report})
}
```

- [ ] **Step 2: 移除 ReportMetricByApiToken 函数**

文件: `GoodNewsRingApiServer/internal/handlers/metric_handler.go:250-338`

删除整个 `ReportMetricByApiToken` 函数，因为 `ReportMetric` 已支持双模式认证。同时删除 `BatchReportMetricsByApiToken` 函数（如果存在且不再需要独立的 API Token 路由）。

- [ ] **Step 3: 验证编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 4: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && git add internal/handlers/metric_handler.go && git commit -m "refactor(metrics): merge ReportMetricByApiToken into ReportMetric with dual auth support"`

---

### Task 4: 集成验证 — 确认所有认证路径正常工作

**Depends on:** Task 2, Task 3
**Files:**
- Modify: `GoodNewsRingApiServer/internal/middleware/auth.go`（保留 `MultiLevelApiTokenMiddleware` 不删除，但标记为 deprecated）

- [ ] **Step 1: 标记 MultiLevelApiTokenMiddleware 为 deprecated**

文件: `GoodNewsRingApiServer/internal/middleware/auth.go:88`（在 `MultiLevelApiTokenMiddleware` 函数上方添加注释）

```go
// Deprecated: Use AuthMiddleware instead, which now supports both JWT and API Token auth.
// MultiLevelApiTokenMiddleware is kept for backward compatibility but should not be used in new routes.
func MultiLevelApiTokenMiddleware() gin.HandlerFunc {
```

不删除此函数，因为可能有外部调用者依赖它。但路由中已不再使用。

- [ ] **Step 2: 验证完整编译**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go build ./...`
Expected:
  - Exit code: 0

- [ ] **Step 3: 验证 JWT 认证路径仍然正常**

JWT 认证逻辑完全不变：请求带 `Authorization: Bearer <JWT>` → AuthMiddleware 优先解析 JWT 成功 → 设置 user/user_id/auth_type="jwt" → JWT 路径无 scope 限制 → 正常访问所有端点。

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go vet ./internal/middleware/ ./internal/handlers/`
Expected:
  - Exit code: 0

- [ ] **Step 4: 质量门禁检查**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && go build ./... && go vet ./...`
Expected:
  - Exit code: 0
  - Output does NOT contain: "error"

**手工检查（AI 自行验证）：**
- [ ] 所有 authenticated 路由组端点现在通过 AuthMiddleware 即可接受 API Token
- [ ] 需要 scope 限制的端点已添加 RequireProductAccess/RequireMetricAccess/RequireUserToken 中间件
- [ ] JWT 认证路径在 scope 中间件中直接 c.Next()，无额外检查
- [ ] ReportMetric 函数支持双模式认证（JWT + metric/product/user 级别 token）
- [ ] ReportMetricByApiToken 函数已移除
- [ ] 无未使用的 import 或 dead code
- [ ] MultiLevelApiTokenMiddleware 标记为 deprecated 但未删除

- [ ] **Step 5: 提交**

Run: `cd /Users/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer && git add -A && git commit -m "chore(auth): mark MultiLevelApiTokenMiddleware as deprecated, verify dual auth integration"`

---

## 变更影响总结

| 变更 | JWT 用户影响 | API Token 用户影响 |
|------|-------------|------------------|
| AuthMiddleware 支持双模式 | **零影响** — JWT 优先解析，逻辑不变 | **正向** — 所有端点可通过 API Token 访问 |
| scope 中间件 | **零影响** — JWT 直接 c.Next() | **正向** — scoped token 只能访问授权范围内的资源 |
| 移除 apiToken 路由组 | **零影响** — 不涉及 JWT 路径 | **需注意** — `/api/api-token/metrics/:id/report` 路径不再存在，改用 `/api/metrics/:id/report` |
| ReportMetric 支持 API Token | **零影响** — JWT 路径逻辑不变 | **正向** — 不需要单独的 handler |

**向后兼容性：** `/api/api-token/` 路径已移除。如果有外部系统正在使用这个路径，需要切换到 `/api/metrics/:id/report` 并使用相同的 API Token Header。

## MCP Server 配置变更

改造后，MCP Server 只需要配置一个 `GOODNEWSRING_API_TOKEN` 环境变量，所有端点都可以通过 `X-API-Token` Header 访问。不再需要 JWT 或 GitHub PAT 认证。

```json
{
  "mcpServers": {
    "goodnewsring": {
      "command": "/path/to/goodnewsring-mcp-server",
      "env": {
        "GOODNEWSRING_API_URL": "https://api.goodnewsring.online",
        "GOODNEWSRING_API_TOKEN": "your-api-token"
      }
    }
  }
}
```

