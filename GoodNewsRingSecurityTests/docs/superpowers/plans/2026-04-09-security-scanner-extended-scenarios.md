# 安全扫描器扩展测试场景实现计划

> **目标:** 为 GoodNewsRing 安全扫描器添加 6 个新的安全检测模块，覆盖 CSRF、SSRF、命令注入、文件上传、JWT 安全和速率限制测试场景。

**架构:** 基于现有的模块化扫描器架构，每个检测器独立实现 `scanner.Scanner` 接口，通过统一的 `ScanOptions` 接收配置，返回标准化的 `Vulnerability` 结果。

**技术栈:** Go 1.21, 结构化 JSON 配置, 正则表达式模式匹配, HTTP 客户端测试

---

## 任务概览

| 任务 | 组件 | 预估时间 |
|------|------|----------|
| 1 | CSRF 保护扫描器 | 30 min |
| 2 | SSRF 漏洞扫描器 | 35 min |
| 3 | 命令注入扫描器 | 30 min |
| 4 | 文件上传安全扫描器 | 35 min |
| 5 | JWT 安全扫描器 | 30 min |
| 6 | 速率限制测试扫描器 | 25 min |
| 7 | CLI 更新与集成 | 20 min |
| 8 | 最终验证与测试 | 15 min |

---

## 前置条件

- [x] 现有扫描器框架已集成 APICatalog
- [x] SQL注入、XSS、Authz、API 扫描器已重构完成
- [x] 118 个 API 端点已在 `api_catalog.go` 中定义

---

## Task 1: 创建 CSRF 保护扫描器

**文件:**
- 创建: `pkg/detector/csrf.go`
- 创建: `config/payloads/csrf_payloads.json`
- 修改: `cmd/scanner/main.go` (添加 -csrf 标志)

**目标:** 检测缺乏 CSRF 保护的 API 端点，特别是状态变更操作 (POST/PUT/DELETE)。

### 实现要点

1. **CSRF 检测逻辑:**
   - 发送无 CSRF token 的 POST/PUT/DELETE 请求
   - 检查响应是否成功（状态码 200-299）
   - 检查响应头是否包含 CSRF 防护相关头
   - 验证是否检查 Origin/Referer 头

2. **测试端点选择:**
   - 优先测试 POST /api/products
   - 测试 PUT /api/products/:id
   - 测试 DELETE /api/products/:id
   - 测试 POST /api/metrics

3. **漏洞判定标准:**
   - 状态变更操作成功且无 CSRF token
   - 响应中无 CSRF token 验证错误
   - 请求未验证 Origin/Referer

### 代码结构

```go
package detector

// CSRFScanner CSRF保护扫描器
type CSRFScanner struct {
    client   *utils.HTTPClient
    payloads []CSRFPayload
}

// CSRFPayload CSRF测试配置
type CSRFPayload struct {
    Method      string            `json:"method"`
    Path        string            `json:"path"`
    Body        string            `json:"body"`
    Headers     map[string]string `json:"headers"`
    Description string            `json:"description"`
}

// Scan 执行CSRF扫描
func (s *CSRFScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现CSRF检测逻辑
}
```

---

## Task 2: 创建 SSRF 漏洞扫描器

**文件:**
- 创建: `pkg/detector/ssrf.go`
- 创建: `config/payloads/ssrf_payloads.json`

**目标:** 检测服务器端请求伪造 (SSRF) 漏洞，通过注入恶意 URL 参数测试服务器是否会向内部服务发起请求。

### 实现要点

1. **SSRF Payload 类型:**
   - 内部 IP 地址: `http://127.0.0.1/`, `http://192.168.1.1/`
   - 元数据服务: `http://169.254.169.254/latest/meta-data/`
   - 云服务内部地址: `http://metadata.google.internal/`
   - 协议绕过: `file:///etc/passwd`, `dict://`, `gopher://`

2. **检测模式:**
   - 参数类型: URL, path, redirect, webhook, callback
   - 注入位置: query 参数, body JSON, path 参数
   - 成功指示: 响应时间差异, 特定错误消息, 服务指纹

3. **测试端点:**
   - 所有包含 "url", "path", "redirect", "webhook" 的参数
   - 文件导入/导出功能
   - 图片上传/处理功能

### 代码结构

```go
package detector

// SSRFScanner SSRF漏洞扫描器
type SSRFScanner struct {
    client   *utils.HTTPClient
    payloads []SSRFPayload
}

// SSRFPayload SSRF测试Payload
type SSRFPayload struct {
    Value           string   `json:"value"`
    Target          string   `json:"target"` // 尝试访问的目标
    ExpectedPattern string   `json:"expected_pattern"`
    Description     string   `json:"description"`
}

// Scan 执行SSRF扫描
func (s *SSRFScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现SSRF检测逻辑
}
```

---

## Task 3: 创建命令注入扫描器

**文件:**
- 创建: `pkg/detector/cmd_injection.go`
- 创建: `config/payloads/cmd_payloads.json`

**目标:** 检测命令注入漏洞，通过注入 shell 元字符测试服务器是否执行了系统命令。

### 实现要点

1. **命令注入 Payloads:**
   - 时间延迟: `; sleep 5`, `| sleep 5`, `` `sleep 5` ``
   - 命令替换: `$(whoami)`, `` `id` ``
   - 输出重定向: `> /tmp/test`, `>> /tmp/test`
   - 管道链: `| cat /etc/passwd`, `; cat /etc/passwd`

2. **检测策略:**
   - 时间基检测: 测量响应时间差异（sleep 命令）
   - 错误消息分析: 检查是否返回 shell 错误
   - 输出模式匹配: 检查响应中是否包含命令输出特征

3. **测试端点:**
   - 包含 "cmd", "command", "exec", "shell", "ping", "host" 的参数
   - 系统管理相关端点
   - 文件处理相关端点

### 代码结构

```go
package detector

// CommandInjectionScanner 命令注入扫描器
type CommandInjectionScanner struct {
    client   *utils.HTTPClient
    payloads []CommandPayload
}

// CommandPayload 命令注入测试Payload
type CommandPayload struct {
    Value           string        `json:"value"`
    DetectionType   string        `json:"detection_type"` // time, error, pattern
    ExpectedDelay   time.Duration `json:"expected_delay,omitempty"`
    ExpectedPattern string        `json:"expected_pattern,omitempty"`
    Description     string        `json:"description"`
}

// Scan 执行命令注入扫描
func (s *CommandInjectionScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现命令注入检测逻辑
}
```

---

## Task 4: 创建文件上传安全扫描器

**文件:**
- 创建: `pkg/detector/file_upload.go`
- 创建: `config/payloads/upload_test_files/` (测试文件目录)

**目标:** 检测文件上传功能的安全缺陷，包括扩展名绕过、MIME 类型欺骗、大小限制等。

### 实现要点

1. **测试文件类型:**
   - 可执行文件: `test.php`, `test.jsp`, `test.asp`, `test.exe`
   - 脚本文件: `test.js`, `test.html` (含 XSS payload)
   - 变形扩展名: `test.php.jpg`, `test.php%00.jpg`, `test.PHP`, `test.pHp`
   - 特殊文件: `.htaccess`, `web.config`, `test.svg` (含脚本)

2. **检测策略:**
   - 扩展名黑名单绕过测试
   - MIME 类型欺骗测试
   - 路径遍历测试: `../../etc/passwd`
   - 大小限制测试

3. **测试端点:**
   - 所有文件上传相关端点（从 API Catalog 筛选）
   - 用户头像上传
   - 产品图片上传
   - 文档导入功能

### 代码结构

```go
package detector

// FileUploadScanner 文件上传安全扫描器
type FileUploadScanner struct {
    client    *utils.HTTPClient
    testFiles []UploadTestFile
}

// UploadTestFile 上传测试文件
type UploadTestFile struct {
    Filename    string `json:"filename"`
    ContentType string `json:"content_type"`
    Content     []byte `json:"content"`
    TestType    string `json:"test_type"`
    Description string `json:"description"`
}

// Scan 执行文件上传安全扫描
func (s *FileUploadScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现文件上传安全检测逻辑
}
```

---

## Task 5: 创建 JWT 安全扫描器

**文件:**
- 创建: `pkg/detector/jwt_security.go`
- 创建: `config/payloads/jwt_payloads.json`

**目标:** 检测 JWT 实现的安全缺陷，包括弱签名、算法混淆、过期时间配置等。

### 实现要点

1. **JWT 安全测试:**
   - 算法混淆 (alg: none): `{"alg":"none","typ":"JWT"}`
   - 算法切换 (RS256 -> HS256): 尝试用公钥作为 HMAC 密钥
   - 弱密钥测试: 使用常见弱密钥字典
   - 过期时间测试: 检查 token 是否有过期时间

2. **Payload 结构:**
   - 伪造的 JWT token 用于测试各种攻击场景
   - 常见弱密钥列表
   - 算法混淆测试用例

3. **测试方式:**
   - 解析现有 token 结构
   - 修改算法头并重新发送
   - 尝试弱密钥验证
   - 检查 token 生命周期配置

### 代码结构

```go
package detector

import "github.com/golang-jwt/jwt/v5"

// JWTSecurityScanner JWT安全扫描器
type JWTSecurityScanner struct {
    client   *utils.HTTPClient
    payloads []JWTPayload
}

// JWTPayload JWT测试配置
type JWTPayload struct {
    AttackType  string `json:"attack_type"`
    Header      string `json:"header,omitempty"`
    Payload     string `json:"payload,omitempty"`
    Secret      string `json:"secret,omitempty"`
    Description string `json:"description"`
}

// Scan 执行JWT安全扫描
func (s *JWTSecurityScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现JWT安全检测逻辑
}
```

---

## Task 6: 创建速率限制测试扫描器

**文件:**
- 创建: `pkg/detector/rate_limit.go`

**目标:** 测试 API 端点是否实施了速率限制保护，防止暴力破解和 DDoS 攻击。

### 实现要点

1. **测试策略:**
   -  burst 测试: 短时间内发送大量请求
   - 渐进测试: 逐渐增加请求频率
   - 并发测试: 多 goroutine 同时发送请求

2. **检测指标:**
   - 429 Too Many Requests 响应码
   - X-RateLimit 响应头
   - Retry-After 响应头
   - 响应时间变化（节流检测）

3. **测试端点:**
   - 登录端点: /api/auth/login
   - 注册端点: /api/auth/register
   - 敏感操作: /api/products (POST/DELETE)

### 代码结构

```go
package detector

// RateLimitScanner 速率限制测试扫描器
type RateLimitScanner struct {
    client *utils.HTTPClient
}

// RateLimitTest 速率限制测试配置
type RateLimitTest struct {
    Endpoint        string
    Method          string
    BurstCount      int
    ConcurrentCount int
    ExpectedStatus  int
}

// Scan 执行速率限制测试
func (s *RateLimitScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
    // 实现速率限制检测逻辑
}
```

---

## Task 7: 更新 CLI 支持新扫描器

**文件:**
- 修改: `cmd/scanner/main.go`
- 修改: `pkg/scanner/types.go`

### 添加的 CLI 标志

```go
// 新的扫描类型开关
csrfFlag       = flag.Bool("csrf", false, "启用 CSRF 保护扫描")
ssrfFlag       = flag.Bool("ssrf", false, "启用 SSRF 漏洞扫描")
cmdinjFlag     = flag.Bool("cmd", false, "启用命令注入扫描")
uploadFlag     = flag.Bool("upload", false, "启用文件上传安全扫描")
jwtFlag        = flag.Bool("jwt", false, "启用 JWT 安全扫描")
ratelimitFlag  = flag.Bool("rate-limit", false, "启用速率限制测试")
```

### 扫描器注册

在 `executeScan` 函数中添加新扫描器：

```go
scanners := []struct {
    name    string
    enabled bool
    scanner scanner.Scanner
}{
    {"SQL 注入", options.EnableSQL, detector.NewSQLInjectionScanner()},
    {"XSS", options.EnableXSS, detector.NewXSSScanner()},
    {"越权访问", options.EnableAuthz, detector.NewAuthzScanner()},
    {"API 安全", options.EnableAPI, detector.NewAPIScanner()},
    {"CSRF 保护", options.EnableCSRF, detector.NewCSRFScanner()},
    {"SSRF 漏洞", options.EnableSSRF, detector.NewSSRFScanner()},
    {"命令注入", options.EnableCmdInjection, detector.NewCommandInjectionScanner()},
    {"文件上传", options.EnableFileUpload, detector.NewFileUploadScanner()},
    {"JWT 安全", options.EnableJWT, detector.NewJWTSecurityScanner()},
    {"速率限制", options.EnableRateLimit, detector.NewRateLimitScanner()},
}
```

---

## Task 8: 最终验证与测试

### 验证清单

- [ ] 所有新扫描器实现 `scanner.Scanner` 接口
- [ ] `ScanOptions` 结构体包含所有新扫描器的启用标志
- [ ] CLI 能正确解析所有新标志
- [ ] 使用 `-all` 标志时会执行所有扫描器
- [ ] 每个扫描器都有独立的 `-xxx` 标志控制
- [ ] 代码能通过 `go build` 无错误编译
- [ ] 扫描器能正确读取 API Catalog 的端点配置

### 测试命令

```bash
# 测试单个扫描器
go run cmd/scanner/main.go -target http://localhost:8080 -csrf
go run cmd/scanner/main.go -target http://localhost:8080 -ssrf
go run cmd/scanner/main.go -target http://localhost:8080 -cmd
go run cmd/scanner/main.go -target http://localhost:8080 -upload
go run cmd/scanner/main.go -target http://localhost:8080 -jwt
go run cmd/scanner/main.go -target http://localhost:8080 -rate-limit

# 测试全部扫描器
go run cmd/scanner/main.go -target http://localhost:8080 -all

# 测试组合
go run cmd/scanner/main.go -target http://localhost:8080 -sql -xss -csrf
```

---

## 技术规范

### 统一的 Scanner 接口

所有扫描器必须实现：

```go
type Scanner interface {
    Name() string
    Description() string
    Scan(target string, options *ScanOptions) ([]Vulnerability, error)
}
```

### Vulnerability 结构

```go
type Vulnerability struct {
    ID          string
    Type        VulnType
    Name        string
    Severity    Severity
    URL         string
    Method      string
    Parameter   string
    Payload     string
    Evidence    string
    Description string
    Remediation string
    CWE         string
    CVSS        float64
    Scanner     string
    Tags        []string
    References  []string
    Timestamp   time.Time
}
```

### 错误处理规范

- 扫描器内部错误不应中断整个扫描流程
- 使用 `result.AddError()` 记录扫描过程中的错误
- 每个扫描器独立处理超时和连接错误

---

## 后续优化建议

1. **报告增强:** 为新漏洞类型添加专门的 HTML 报告模板
2. **性能优化:** 对速率限制测试添加自适应延迟
3. **配置扩展:** 支持从配置文件加载 payload 自定义
4. **集成测试:** 添加针对每个扫描器的单元测试
5. **文档完善:** 更新 README 添加新扫描器的使用说明
