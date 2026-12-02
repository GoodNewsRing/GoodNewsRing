# 安全测试框架集成与漏洞修复实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 GoodNewsRingSecurityTests 安全测试框架集成到主项目，启动前后端服务，执行安全扫描，修复发现的安全漏洞，并建立回归测试机制。

**Architecture:** 
- 安全测试框架作为 Git submodule 集成在 GoodNewsRingSecurityTests/ 目录
- 扫描器通过 HTTP 接口测试 API 安全性
- 漏洞修复遵循"发现-修复-验证"闭环流程
- 回归测试通过 Makefile 目标简化执行

**Tech Stack:** Go 1.21, MySQL 8.0, Node.js 16+, React 18, Gin, JWT, GORM

---

## 文件结构

```
GoodNewsRing/
├── GoodNewsRingApiServer/          # 后端服务 (Go/Gin)
│   ├── internal/
│   │   ├── handlers/              # API 处理器
│   │   ├── middleware/            # 认证/安全中间件
│   │   └── models/                # 数据模型
│   └── cmd/server/main.go
├── GoodNewsRingWebPage/            # 前端服务 (React)
│   └── src/
├── GoodNewsRingSecurityTests/      # 安全测试框架 (Git submodule)
│   ├── cmd/scanner/main.go
│   ├── pkg/detector/
│   ├── reports/                   # 扫描报告输出
│   └── Makefile
├── start.sh                        # 服务启动脚本
├── stop.sh                         # 服务停止脚本
└── Makefile                        # 顶层 Makefile
```

---

## Task 1: 环境准备与服务启动

**Files:**
- Read: `start.sh`, `stop.sh`
- Read: `GoodNewsRingApiServer/.env`, `GoodNewsRingWebPage/.env`
- Execute: `./start.sh`

- [ ] **Step 1.1: 检查环境配置**

检查后端环境变量配置：
```bash
cat GoodNewsRingApiServer/.env
```

Expected: 包含 DB_HOST, DB_USER, DB_PASSWORD, JWT_SECRET, GITHUB_CLIENT_ID 等

- [ ] **Step 1.2: 检查前端环境变量**

```bash
cat GoodNewsRingWebPage/.env
```

Expected: 包含 VITE_API_BASE_URL, VITE_GITHUB_CLIENT_ID

- [ ] **Step 1.3: 启动数据库**

```bash
# 确保 MySQL 运行
mysql -u root -e "SELECT 1"
```

Expected: 返回 1，数据库连接正常

- [ ] **Step 1.4: 启动后端服务**

```bash
cd GoodNewsRingApiServer
go run cmd/server/main.go &
# 或使用 PM2
PM2_HOME=../.pm2 pm2 start cmd/server/main.go --name gnr-backend
```

Expected: 服务监听端口 58306

- [ ] **Step 1.5: 启动前端服务**

```bash
cd GoodNewsRingWebPage
npm install
npm run dev -- --host 0.0.0.0 --port 58307 &
```

Expected: 服务监听端口 58307

- [ ] **Step 1.6: 验证服务健康**

```bash
curl http://localhost:58306/health
curl http://localhost:58307
```

Expected: 返回 HTTP 200，服务正常运行

- [ ] **Step 1.7: Commit 环境准备**

```bash
git add -A
git commit -m "chore: prepare environment for security testing" || true
```

---

## Task 2: 编译安全测试框架

**Files:**
- Read: `GoodNewsRingSecurityTests/go.mod`
- Execute: `cd GoodNewsRingSecurityTests && go build`

- [ ] **Step 2.1: 检查 submodule 状态**

```bash
cd GoodNewsRingSecurityTests
git status
cat go.mod
```

Expected: submodule 已初始化，go.mod 存在

- [ ] **Step 2.2: 下载依赖**

```bash
cd GoodNewsRingSecurityTests
go mod download
go mod tidy
```

Expected: 依赖下载完成，无错误

- [ ] **Step 2.3: 编译扫描器**

```bash
cd GoodNewsRingSecurityTests
go build -o gnr-security-scanner cmd/scanner/main.go
```

Expected: 生成可执行文件 gnr-security-scanner

- [ ] **Step 2.4: 测试扫描器帮助**

```bash
cd GoodNewsRingSecurityTests
./gnr-security-scanner -help
```

Expected: 显示帮助信息

---

## Task 3: 执行安全扫描

**Files:**
- Create: `GoodNewsRingSecurityTests/reports/security-report.html`
- Create: `GoodNewsRingSecurityTests/reports/security-report.md`
- Create: `GoodNewsRingSecurityTests/reports/security-report.json`

- [ ] **Step 3.1: 执行 API 安全扫描**

```bash
cd GoodNewsRingSecurityTests
./gnr-security-scanner -target http://localhost:58306 -api -output reports
```

Expected: 扫描完成，生成报告文件

- [ ] **Step 3.2: 执行 SQL 注入扫描**

```bash
./gnr-security-scanner -target http://localhost:58306 -sql -output reports
```

Expected: 发现或确认无 SQL 注入漏洞

- [ ] **Step 3.3: 执行 XSS 扫描**

```bash
./gnr-security-scanner -target http://localhost:58306 -xss -output reports
```

Expected: 发现或确认无 XSS 漏洞

- [ ] **Step 3.4: 执行越权扫描**

```bash
./gnr-security-scanner -target http://localhost:58306 -authz -output reports
```

Expected: 发现或确认无越权漏洞

- [ ] **Step 3.5: 查看 HTML 报告**

```bash
open GoodNewsRingSecurityTests/reports/security-report.html
# 或
cat GoodNewsRingSecurityTests/reports/security-report.md
```

Expected: 报告包含发现的漏洞列表和详细信息

- [ ] **Step 3.6: 分析扫描结果**

```bash
cat GoodNewsRingSecurityTests/reports/security-report.json | jq '.vulnerabilities | length'
cat GoodNewsRingSecurityTests/reports/security-report.json | jq '.vulnerabilities | group_by(.severity) | map({severity: .[0].severity, count: length})'
```

Expected: 显示漏洞数量和严重程度分布

---

## Task 4: 修复安全漏洞

根据扫描结果，修复发现的安全漏洞。以下是常见的漏洞类型和修复方法。

### Task 4.1: 修复 SQL 注入漏洞

**Files:**
- Modify: `GoodNewsRingApiServer/internal/handlers/*_handler.go`
- Modify: `GoodNewsRingApiServer/internal/database/*.go`

- [ ] **Step 4.1.1: 识别存在注入风险的查询**

```bash
grep -r "db.Raw\|db.Exec\|fmt.Sprintf.*SELECT\|fmt.Sprintf.*INSERT" GoodNewsRingApiServer/internal/
```

Expected: 列出所有可能存在注入的查询

- [ ] **Step 4.1.2: 修复 Raw SQL 为参数化查询**

修改前:
```go
query := fmt.Sprintf("SELECT * FROM products WHERE id = %s", id)
db.Raw(query).Scan(&product)
```

修改后:
```go
db.Where("id = ?", id).First(&product)
```

- [ ] **Step 4.1.3: 验证修复**

重新运行 SQL 注入扫描，确认漏洞已修复。

---

### Task 4.2: 修复 XSS 漏洞

**Files:**
- Modify: `GoodNewsRingWebPage/src/components/**/*.tsx`
- Modify: `GoodNewsRingWebPage/src/pages/**/*.tsx`

- [ ] **Step 4.2.1: 识别危险的 innerHTML 使用**

```bash
grep -r "dangerouslySetInnerHTML\|innerHTML" GoodNewsRingWebPage/src/
```

Expected: 列出所有使用 innerHTML 的地方

- [ ] **Step 4.2.2: 替换为安全的文本渲染**

修改前:
```tsx
<div dangerouslySetInnerHTML={{__html: content}} />
```

修改后:
```tsx
<div>{content}</div>
// 或使用 DOMPurify
import DOMPurify from 'dompurify';
<div dangerouslySetInnerHTML={{__html: DOMPurify.sanitize(content)}} />
```

- [ ] **Step 4.2.3: 验证修复**

重新运行 XSS 扫描，确认漏洞已修复。

---

### Task 4.3: 修复越权访问漏洞

**Files:**
- Modify: `GoodNewsRingApiServer/internal/handlers/*_handler.go`
- Modify: `GoodNewsRingApiServer/internal/middleware/auth.go`

- [ ] **Step 4.3.1: 识别缺少权限检查的接口**

检查以下接口是否正确验证用户权限:
- `/api/products/:id` - 是否验证用户有权访问该产品
- `/api/metrics/:id` - 是否验证用户有权访问该指标
- `/api/admin/*` - 是否验证管理员权限

- [ ] **Step 4.3.2: 添加资源权限检查中间件**

在 `GoodNewsRingApiServer/internal/middleware/auth.go` 中添加:
```go
func ProductAccessMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetInt("userID")
        productID := c.Param("id")
        
        // 检查用户是否是产品成员
        var member models.ProductMember
        if err := db.Where("product_id = ? AND user_id = ?", productID, userID).First(&member).Error; err != nil {
            c.JSON(403, gin.H{"error": "无权访问该产品"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

- [ ] **Step 4.3.3: 应用权限中间件到路由**

在 `GoodNewsRingApiServer/internal/handlers/routes.go` 中:
```go
authenticated.GET("/products/:id", middleware.ProductAccessMiddleware(), productHandler.GetProduct)
authenticated.PUT("/products/:id", middleware.ProductAccessMiddleware(), productHandler.UpdateProduct)
authenticated.DELETE("/products/:id", middleware.ProductAccessMiddleware(), productHandler.DeleteProduct)
```

- [ ] **Step 4.3.4: 验证修复**

重新运行越权扫描，确认漏洞已修复。

---

### Task 4.4: 修复 API 安全问题

**Files:**
- Modify: `GoodNewsRingApiServer/internal/middleware/security.go`
- Modify: `GoodNewsRingApiServer/internal/handlers/routes.go`

- [ ] **Step 4.4.1: 添加安全响应头**

在 `GoodNewsRingApiServer/internal/middleware/security.go` 中:
```go
func SecurityHeadersMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Content-Security-Policy", "default-src 'self'")
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        c.Next()
    }
}
```

- [ ] **Step 4.4.2: 添加速率限制**

```go
func RateLimitMiddleware() gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Every(time.Second), 100)
    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{"error": "请求过于频繁"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

- [ ] **Step 4.4.3: 应用到全局路由**

```go
r.Use(middleware.SecurityHeadersMiddleware())
r.Use(middleware.RateLimitMiddleware())
```

- [ ] **Step 4.4.4: 验证修复**

重新运行 API 安全扫描，确认问题已修复。

---

## Task 5: 建立回归测试机制

**Files:**
- Create: `Makefile` (项目根目录)
- Create: `scripts/security-regression-test.sh`
- Modify: `.github/workflows/security-scan.yml` (如有 CI)

- [ ] **Step 5.1: 创建顶层 Makefile**

在项目根目录创建 `Makefile`:
```makefile
.PHONY: security-test security-build security-scan security-report clean-security

SECURITY_DIR := GoodNewsRingSecurityTests
REPORTS_DIR := $(SECURITY_DIR)/reports

# 安全测试命令
security-build:
	@echo "Building security scanner..."
	@cd $(SECURITY_DIR) && go build -o gnr-security-scanner cmd/scanner/main.go

security-scan: security-build
	@echo "Running full security scan..."
	@cd $(SECURITY_DIR) && ./gnr-security-scanner -target http://localhost:58306 -all -output reports

security-scan-sql: security-build
	@cd $(SECURITY_DIR) && ./gnr-security-scanner -target http://localhost:58306 -sql -output reports

security-scan-xss: security-build
	@cd $(SECURITY_DIR) && ./gnr-security-scanner -target http://localhost:58306 -xss -output reports

security-scan-authz: security-build
	@cd $(SECURITY_DIR) && ./gnr-security-scanner -target http://localhost:58306 -authz -output reports

security-scan-api: security-build
	@cd $(SECURITY_DIR) && ./gnr-security-scanner -target http://localhost:58306 -api -output reports

security-report:
	@echo "Opening security report..."
	@open $(REPORTS_DIR)/security-report.html

clean-security:
	@echo "Cleaning security reports..."
	@rm -rf $(REPORTS_DIR)/*

# 完整测试流程
security-test: start-services security-scan
	@echo "Security test completed. Reports available at $(REPORTS_DIR)/"

start-services:
	@echo "Starting services..."
	@./start.sh

stop-services:
	@echo "Stopping services..."
	@./stop.sh
```

- [ ] **Step 5.2: 创建回归测试脚本**

创建 `scripts/security-regression-test.sh`:
```bash
#!/bin/bash

set -e

TARGET_URL="${1:-http://localhost:58306}"
SECURITY_DIR="GoodNewsRingSecurityTests"
REPORTS_DIR="$SECURITY_DIR/reports"

echo "========================================"
echo "GoodNewsRing Security Regression Test"
echo "Target: $TARGET_URL"
echo "========================================"
echo

# 构建扫描器
echo "[1/4] Building security scanner..."
cd "$SECURITY_DIR"
go build -o gnr-security-scanner cmd/scanner/main.go
cd -

# 执行扫描
echo "[2/4] Running security scans..."
"$SECURITY_DIR/gnr-security-scanner" -target "$TARGET_URL" -all -output "$REPORTS_DIR"

# 检查结果
echo "[3/4] Checking results..."
VULN_COUNT=$(cat "$REPORTS_DIR/security-report.json" | jq '.vulnerabilities | length')
CRITICAL_COUNT=$(cat "$REPORTS_DIR/security-report.json" | jq '[.vulnerabilities[] | select(.severity == "CRITICAL")] | length')
HIGH_COUNT=$(cat "$REPORTS_DIR/security-report.json" | jq '[.vulnerabilities[] | select(.severity == "HIGH")] | length')

echo
echo "========================================"
echo "Scan Results:"
echo "  Total vulnerabilities: $VULN_COUNT"
echo "  Critical: $CRITICAL_COUNT"
echo "  High: $HIGH_COUNT"
echo "========================================"

# 如果有高危或严重漏洞，返回非零退出码
if [ "$CRITICAL_COUNT" -gt 0 ] || [ "$HIGH_COUNT" -gt 0 ]; then
    echo
    echo "WARNING: Found critical or high severity vulnerabilities!"
    echo "Review the report at: $REPORTS_DIR/security-report.html"
    exit 1
fi

echo
echo "✓ Security regression test passed!"
exit 0
```

```bash
chmod +x scripts/security-regression-test.sh
```

- [ ] **Step 5.3: 创建 CI/CD 工作流**

创建 `.github/workflows/security-scan.yml`:
```yaml
name: Security Scan

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]
  schedule:
    - cron: '0 2 * * 0' # 每周日凌晨 2 点

jobs:
  security-scan:
    runs-on: ubuntu-latest
    
    services:
      mysql:
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: root
          MYSQL_DATABASE: goodnewsring
        ports:
          - 3306:3306
        options: --health-cmd="mysqladmin ping" --health-interval=10s --health-timeout=5s --health-retries=3

    steps:
      - uses: actions/checkout@v3
        with:
          submodules: recursive

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'

      - name: Start Backend
        run: |
          cd GoodNewsRingApiServer
          cp .env.example .env
          go run cmd/server/main.go &
          sleep 10

      - name: Start Frontend
        run: |
          cd GoodNewsRingWebPage
          npm install
          npm run dev &
          sleep 10

      - name: Run Security Scan
        run: |
          ./scripts/security-regression-test.sh http://localhost:58306

      - name: Upload Reports
        uses: actions/upload-artifact@v3
        if: always()
        with:
          name: security-reports
          path: GoodNewsRingSecurityTests/reports/
```

- [ ] **Step 5.4: 测试回归测试流程**

```bash
# 测试单个命令
make security-build
make security-scan-api

# 查看报告
make security-report

# 完整回归测试
./scripts/security-regression-test.sh
```

Expected: 回归测试脚本执行成功，报告生成

- [ ] **Step 5.5: Commit 回归测试机制**

```bash
git add Makefile scripts/security-regression-test.sh .github/workflows/security-scan.yml
git commit -m "feat: add security regression testing framework

- Add Makefile targets for security scanning
- Add regression test script with exit code checks
- Add GitHub Actions workflow for CI security scanning
- Reports generated in HTML, Markdown, and JSON formats"
```

---

## Task 6: 验证和文档

**Files:**
- Create: `SECURITY.md`
- Modify: `README.md`

- [ ] **Step 6.1: 创建安全文档**

创建 `SECURITY.md`:
```markdown
# 安全策略

## 支持的版本

| 版本 | 支持状态 |
|------|----------|
| 1.x  | ✅ 支持  |

## 报告漏洞

如果您发现安全漏洞，请通过以下方式报告：

1. **不要** 公开创建 Issue
2. 发送邮件至 security@goodnewsring.example
3. 提供详细的复现步骤和影响评估

我们会在 48 小时内确认收到报告，并在 7 天内提供修复计划。

## 安全测试

我们使用自动化安全测试框架进行持续安全监控：

```bash
# 运行完整安全扫描
make security-scan

# 运行回归测试
./scripts/security-regression-test.sh
```

## 已修复的安全问题

### 2024-XX-XX
- 修复 SQL 注入漏洞 (CWE-89)
- 修复 XSS 漏洞 (CWE-79)
- 修复越权访问漏洞 (CWE-639)
- 添加安全响应头
- 添加速率限制

## 安全最佳实践

- 所有用户输入都经过验证和转义
- 使用参数化查询防止 SQL 注入
- 实施基于角色的访问控制 (RBAC)
- 定期更新依赖包
- 启用 HTTPS 和 HSTS
```

- [ ] **Step 6.2: 更新主 README**

在 `README.md` 中添加安全测试部分：
```markdown
## 安全测试

```bash
# 运行完整安全扫描
make security-scan

# 查看报告
make security-report

# 运行回归测试
./scripts/security-regression-test.sh
```

安全报告将生成在 `GoodNewsRingSecurityTests/reports/` 目录下。

详细安全文档参见 [SECURITY.md](./SECURITY.md)。
```

- [ ] **Step 6.3: 最终验证**

完整流程验证：
```bash
# 1. 停止所有服务
./stop.sh

# 2. 重新启动
./start.sh

# 3. 等待服务启动
sleep 10

# 4. 执行完整安全扫描
make security-scan

# 5. 检查报告
cat GoodNewsRingSecurityTests/reports/security-report.json | jq '.statistics.vuln_count'

# 6. 停止服务
./stop.sh
```

Expected: 完整流程执行成功，高危和严重漏洞数量为 0

- [ ] **Step 6.4: 最终 Commit**

```bash
git add SECURITY.md README.md
git commit -m "docs: add security documentation and testing guide

- Add SECURITY.md with vulnerability reporting policy
- Update README.md with security testing instructions
- Document fixed vulnerabilities and best practices"
```

---

## 成功标准

- ✅ 安全测试框架成功编译并运行
- ✅ 所有发现的高危和严重漏洞已修复
- ✅ 回归测试机制建立，可一键执行
- ✅ CI/CD 集成安全扫描
- ✅ 安全文档完整

## 后续维护

1. **定期扫描**: 每周执行一次完整安全扫描
2. **依赖更新**: 每月更新依赖包，重新扫描
3. **新功能**: 新功能开发后必须执行安全扫描
4. **漏洞响应**: 建立 48 小时确认、7 天修复的 SLA
