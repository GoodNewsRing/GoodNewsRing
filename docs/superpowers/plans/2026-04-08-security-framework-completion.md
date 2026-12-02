# 安全测试框架完善实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 完善 GoodNewsRingSecurityTests 安全测试框架，实现所有核心检测器、工具函数、配置管理，并添加完整的测试用例和文档

**Architecture:**
- 模块化设计：每个检测器独立实现 Scanner 接口
- 分层架构：scanner(核心模型) → detector(检测器) → utils(工具) → report(报告)
- 配置驱动：YAML 配置支持扫描参数、认证信息、目标定义
- 插件化：支持外部工具 Nuclei 集成

**Tech Stack:** Go 1.21, Gin, GORM, JWT, YAML, Nuclei

---

## 文件结构

```
GoodNewsRingSecurityTests/
├── cmd/scanner/main.go           # 已存在，扫描器主入口
├── pkg/
│   ├── scanner/
│   │   └── models.go             # 已存在，核心模型定义
│   ├── detector/
│   │   ├── sql_injection.go      # 已存在
│   │   ├── xss.go                # 待完善
│   │   ├── authz.go              # 待完善
│   │   ├── api_scanner.go        # 待完善
│   │   └── nuclei.go             # 待完善
│   ├── report/
│   │   └── generator.go          # 已存在
│   ├── config/
│   │   └── config.go             # 待完善
│   └── utils/
│       └── http.go               # 待实现
├── testcases/                     # 待创建
│   ├── sqlinjection/
│   ├── xss/
│   ├── authz/
│   └── api/
├── scripts/                       # 待创建
│   └── run-security-tests.sh
├── config.yaml                    # 已存在
├── Makefile                       # 已存在
└── go.mod                         # 已存在
```

---

## Task 1: 实现 HTTP 工具模块

**Files:**
- Create: `GoodNewsRingSecurityTests/pkg/utils/http.go`

**Purpose:** 提供 HTTP 请求的统一封装，支持 GET/POST/PUT/DELETE，自动处理认证、Cookie、Header

- [ ] **Step 1.1: 编写 HTTPClient 结构体和构造函数**

```go
package utils

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// HTTPResponse HTTP 响应封装
type HTTPResponse struct {
	StatusCode  int
	Headers     http.Header
	Body        []byte
	URL         string
	Duration    time.Duration
	RequestBody string
}

// GetBodyString 获取响应体字符串
func (r *HTTPResponse) GetBodyString() string {
	return string(r.Body)
}

// HTTPClient HTTP 客户端
type HTTPClient struct {
	BaseURL     string
	Client      *http.Client
	Headers     map[string]string
	Cookies     map[string]string
	JWTToken    string
	APIKey      string
	Timeout     time.Duration
}

// NewHTTPClient 创建 HTTP 客户端
func NewHTTPClient(baseURL string, timeout time.Duration) *HTTPClient {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	
	return &HTTPClient{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
		Headers: make(map[string]string),
		Cookies: make(map[string]string),
		Timeout: timeout,
	}
}
```

- [ ] **Step 1.2: 实现认证和配置方法**

```go
// SetHeader 设置请求头
func (c *HTTPClient) SetHeader(key, value string) {
	c.Headers[key] = value
}

// SetCookie 设置 Cookie
func (c *HTTPClient) SetCookie(name, value string) {
	c.Cookies[name] = value
}

// SetJWTToken 设置 JWT Token
func (c *HTTPClient) SetJWTToken(token string) {
	c.JWTToken = token
}

// SetAPIKey 设置 API Key
func (c *HTTPClient) SetAPIKey(key string) {
	c.APIKey = key
}
```

- [ ] **Step 1.3: 实现基础 HTTP 方法**

```go
// Get 发送 GET 请求
func (c *HTTPClient) Get(path string, params map[string]string) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)
	
	if len(params) > 0 {
		query := url.Values{}
		for k, v := range params {
			query.Set(k, v)
		}
		fullURL = fullURL + "?" + query.Encode()
	}
	
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	
	return c.doRequest(req)
}

// Post 发送 POST 请求
func (c *HTTPClient) Post(path string, body []byte) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)
	
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	
	req, err := http.NewRequest("POST", fullURL, bodyReader)
	if err != nil {
		return nil, err
	}
	
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	return c.doRequest(req)
}

// Put 发送 PUT 请求
func (c *HTTPClient) Put(path string, body []byte) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)
	
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	
	req, err := http.NewRequest("PUT", fullURL, bodyReader)
	if err != nil {
		return nil, err
	}
	
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	return c.doRequest(req)
}

// Delete 发送 DELETE 请求
func (c *HTTPClient) Delete(path string) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)
	req, err := http.NewRequest("DELETE", fullURL, nil)
	if err != nil {
		return nil, err
	}
	
	return c.doRequest(req)
}

// buildURL 构建完整 URL
func (c *HTTPClient) buildURL(path string) string {
	if len(path) > 0 && path[0] == '/' {
		return c.BaseURL + path
	}
	return c.BaseURL + "/" + path
}
```

- [ ] **Step 1.4: 实现请求执行和响应处理**

```go
// doRequest 执行请求
func (c *HTTPClient) doRequest(req *http.Request) (*HTTPResponse, error) {
	// 设置默认请求头
	req.Header.Set("User-Agent", "GoodNewsRing-Security-Scanner/1.0")
	
	// 应用自定义请求头
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}
	
	// 设置认证信息
	if c.JWTToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.JWTToken)
	}
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}
	
	// 设置 Cookie
	if len(c.Cookies) > 0 {
		for name, value := range c.Cookies {
			req.AddCookie(&http.Cookie{Name: name, Value: value})
		}
	}
	
	// 执行请求
	start := time.Now()
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	duration := time.Since(start)
	
	return &HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
		URL:        req.URL.String(),
		Duration:   duration,
	}, nil
}

// IsSuccess 检查是否为成功响应
func (r *HTTPResponse) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// IsClientError 检查是否为客户端错误
func (r *HTTPResponse) IsClientError() bool {
	return r.StatusCode >= 400 && r.StatusCode < 500
}

// IsServerError 检查是否为服务器错误
func (r *HTTPResponse) IsServerError() bool {
	return r.StatusCode >= 500 && r.StatusCode < 600
}
```

- [ ] **Step 1.5: Commit HTTP 工具模块**

```bash
cd GoodNewsRingSecurityTests
git add pkg/utils/http.go
git commit -m "feat: add HTTP utility module with authentication support

- Implement HTTPClient with GET/POST/PUT/DELETE methods
- Support JWT, API Key, Cookie, and custom header authentication
- Add response helpers for status code checking
- Include TLS skip verify for testing environments"
```

---

## Task 2: 完善配置管理模块

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/config/config.go`

**Purpose:** 实现完整的配置加载、验证和管理功能

- [ ] **Step 2.1: 编写配置结构体定义**

```go
package config

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 配置结构体
type Config struct {
	Target  TargetConfig  `yaml:"target"`
	Auth    AuthConfig    `yaml:"auth"`
	Scan    ScanConfig    `yaml:"scan"`
	Report  ReportConfig  `yaml:"report"`
}

// TargetConfig 目标配置
type TargetConfig struct {
	BaseURL      string            `yaml:"base_url"`
	FrontendURL  string            `yaml:"frontend_url"`
	APIPrefix    string            `yaml:"api_prefix"`
	ExcludePaths []string          `yaml:"exclude_paths"`
	Headers      map[string]string `yaml:"headers"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Type         string            `yaml:"type"`
	JWTToken     string            `yaml:"jwt_token"`
	APIKey       string            `yaml:"api_key"`
	Username     string            `yaml:"username"`
	Password     string            `yaml:"password"`
	GithubClientID     string      `yaml:"github_client_id"`
	GithubClientSecret string      `yaml:"github_client_secret"`
	Cookies      map[string]string `yaml:"cookies"`
}

// ScanConfig 扫描配置
type ScanConfig struct {
	Threads        int           `yaml:"threads"`
	Timeout        time.Duration `yaml:"timeout"`
	MaxDepth       int           `yaml:"max_depth"`
	RateLimit      int           `yaml:"rate_limit"`
	FollowRedirect bool          `yaml:"follow_redirect"`
	EnableModules  []string      `yaml:"enable_modules"`
}

// ReportConfig 报告配置
type ReportConfig struct {
	OutputDir string   `yaml:"output_dir"`
	Formats   []string `yaml:"formats"`
}

var (
	instance *Config
	once     sync.Once
)

// GetConfig 获取配置单例
func GetConfig() *Config {
	once.Do(func() {
		instance = &Config{
			Target: TargetConfig{
				BaseURL:     "http://localhost:58306",
				FrontendURL: "http://localhost:58307",
				APIPrefix:   "/api",
				Headers:     make(map[string]string),
			},
			Auth: AuthConfig{
				Type:    "jwt",
				Cookies: make(map[string]string),
			},
			Scan: ScanConfig{
				Threads:        10,
				Timeout:        30 * time.Second,
				MaxDepth:       3,
				RateLimit:      100,
				FollowRedirect: true,
				EnableModules:  []string{"sql", "xss", "authz", "api"},
			},
			Report: ReportConfig{
				OutputDir: "reports",
				Formats:   []string{"html", "markdown", "json"},
			},
		}
	})
	return instance
}
```

- [ ] **Step 2.2: 实现配置加载和保存方法**

```go
// LoadFromFile 从文件加载配置
func (c *Config) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return c.Validate()
}

// SaveToFile 保存配置到文件
func (c *Config) SaveToFile(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Target.BaseURL == "" {
		return fmt.Errorf("目标 URL 不能为空")
	}

	if c.Scan.Threads < 1 || c.Scan.Threads > 100 {
		return fmt.Errorf("线程数必须在 1-100 之间")
	}

	if c.Scan.Timeout < 5*time.Second {
		return fmt.Errorf("超时时间至少为 5 秒")
	}

	return nil
}
```

- [ ] **Step 2.3: 实现配置修改和辅助方法**

```go
// SetTargetURL 设置目标 URL
func (c *Config) SetTargetURL(url string) {
	c.Target.BaseURL = url
}

// SetAuthToken 设置认证 Token
func (c *Config) SetAuthToken(token string) {
	c.Auth.JWTToken = token
}

// GetFullAPIPath 获取完整 API 路径
func (c *Config) GetFullAPIPath(path string) string {
	if c.Target.APIPrefix != "" && len(path) > 0 && path[0] == '/' {
		return c.Target.BaseURL + c.Target.APIPrefix + path
	}
	return c.Target.BaseURL + path
}

// IsModuleEnabled 检查模块是否启用
func (c *Config) IsModuleEnabled(module string) bool {
	for _, m := range c.Scan.EnableModules {
		if m == module || m == "all" {
			return true
		}
	}
	return false
}

// GetTimeout 获取超时时间
func (c *Config) GetTimeout() time.Duration {
	return c.Scan.Timeout
}

// GetThreads 获取线程数
func (c *Config) GetThreads() int {
	return c.Scan.Threads
}
```

- [ ] **Step 2.4: Commit 配置模块完善**

```bash
cd GoodNewsRingSecurityTests
git add pkg/config/config.go
git commit -m "feat: implement complete configuration management

- Add Config struct with Target, Auth, Scan, Report sections
- Implement LoadFromFile and SaveToFile methods
- Add configuration validation
- Support for module enablement checking"
```

---

## Task 3: 完善 XSS 检测器

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/xss.go`

**Purpose:** 实现完整的 XSS（跨站脚本）漏洞检测，支持反射型和存储型 XSS

- [ ] **Step 3.1: 编写 XSS 检测器结构体和初始化**

```go
package detector

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// XSSScanner XSS 扫描器
type XSSScanner struct {
	client      *utils.HTTPClient
	payloads    []XSSPayload
	markers     []string
}

// XSSPayload XSS 测试 Payload
type XSSPayload struct {
	Value       string
	Type        string // reflected, stored, dom
	Context     string // html, attribute, javascript, url
}

// NewXSSScanner 创建 XSS 扫描器
func NewXSSScanner() *XSSScanner {
	return &XSSScanner{
		payloads: getXSSPayloads(),
		markers:  []string{"<script>", "javascript:", "onerror=", "onload=", "alert(", "confirm(", "prompt("},
	}
}

// Name 返回扫描器名称
func (s *XSSScanner) Name() string {
	return "XSSScanner"
}

// Description 返回扫描器描述
func (s *XSSScanner) Description() string {
	return "检测 XSS 跨站脚本漏洞，支持反射型、存储型、DOM 型"
}
```

- [ ] **Step 3.2: 实现核心扫描逻辑**

```go
// Scan 执行 XSS 扫描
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

	// 定义需要测试的 API 端点
	apiEndpoints := s.getAPIEndpoints()

	for _, endpoint := range apiEndpoints {
		for _, param := range endpoint.Parameters {
			for _, payload := range s.payloads {
				vuln := s.testXSS(endpoint, param, payload)
				if vuln != nil {
					vulnerabilities = append(vulnerabilities, *vuln)
					break
				}
			}
		}
	}

	return vulnerabilities, nil
}

// testXSS 测试单个 payload 的 XSS
func (s *XSSScanner) testXSS(endpoint scanner.APITarget, param scanner.Parameter, payload XSSPayload) *scanner.Vulnerability {
	// 生成唯一标记用于检测反射
	marker := fmt.Sprintf("GNR_XSS_%d", len(payload.Value))
	testPayload := strings.Replace(payload.Value, "XSS_MARKER", marker, -1)

	// 发送请求
	resp, err := s.sendRequest(endpoint, param, testPayload)
	if err != nil {
		return nil
	}

	body := resp.GetBodyString()

	// 检查响应中是否包含反射
	if s.checkReflection(body, testPayload, marker) {
		// 检查是否未经过滤直接反射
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
			vuln.Evidence = fmt.Sprintf("Payload 未经过滤直接反射到响应中: %s", testPayload)
			vuln.Description = fmt.Sprintf("在 %s 接口的 %s 参数中发现 %s 型 XSS 漏洞，用户输入未经过滤直接反射到页面", 
				endpoint.Path, param.Name, s.getXSSChineseType(payload.Type))
			vuln.Remediation = "对用户输入进行 HTML 实体编码，使用 DOMPurify 等库清理 HTML，实施内容安全策略 (CSP)"
			vuln.CWE = "CWE-79"
			vuln.CVSS = 6.1
			if payload.Type == "stored" {
				vuln.CVSS = 9.6
			}
			vuln.Scanner = s.Name()
			vuln.AddTag(payload.Type)
			vuln.AddTag(payload.Context)
			vuln.AddReference("https://owasp.org/www-community/attacks/xss/")
			return vuln
		}
	}

	return nil
}
```

- [ ] **Step 3.3: 实现反射检测和辅助方法**

```go
// checkReflection 检查是否有反射
func (s *XSSScanner) checkReflection(body, payload, marker string) bool {
	// 检查标记是否在响应中
	if marker != "" && strings.Contains(body, marker) {
		return true
	}
	// 检查完整 payload 是否在响应中
	if strings.Contains(body, payload) {
		return true
	}
	return false
}

// checkUnfilteredReflection 检查是否未经过滤反射
func (s *XSSScanner) checkUnfilteredReflection(body, payload string) bool {
	// 检查危险字符是否未编码
	dangerousPatterns := []string{
		"<script",
		"javascript:",
		"onerror=",
		"onload=",
		"onclick=",
		`<img src=`,
		`<iframe`,
		`<object`,
		`<embed`,
	}

	for _, pattern := range dangerousPatterns {
		if strings.Contains(strings.ToLower(body), pattern) {
			return true
		}
	}

	// 检查 HTML 实体编码
	if strings.Contains(body, "&lt;") || strings.Contains(body, "&gt;") {
		return false // 已编码，相对安全
	}

	return strings.Contains(body, payload)
}

// getXSSChineseType 获取 XSS 类型的中文名称
func (s *XSSScanner) getXSSChineseType(xssType string) string {
	switch xssType {
	case "reflected":
		return "反射"
	case "stored":
		return "存储"
	case "dom":
		return "DOM"
	default:
		return "未知"
	}
}

// sendRequest 发送请求
func (s *XSSScanner) sendRequest(endpoint scanner.APITarget, param scanner.Parameter, value string) (*utils.HTTPResponse, error) {
	switch param.Type {
	case "query":
		params := map[string]string{param.Name: value}
		return s.client.Get(endpoint.Path, params)
	case "body":
		body := fmt.Sprintf(`{"%s": "%s"}`, param.Name, value)
		return s.client.Post(endpoint.Path, []byte(body))
	case "path":
		path := strings.Replace(endpoint.Path, "{:"+param.Name+"}", value, 1)
		return s.client.Get(path, nil)
	default:
		return nil, fmt.Errorf("不支持的参数类型: %s", param.Type)
	}
}
```

- [ ] **Step 3.4: 实现 Payload 定义和 API 端点**

```go
// getXSSPayloads 获取 XSS Payload 列表
func getXSSPayloads() []XSSPayload {
	return []XSSPayload{
		// 反射型 XSS - HTML 上下文
		{Value: `<script>alert('XSS_MARKER')</script>`, Type: "reflected", Context: "html"},
		{Value: `<img src=x onerror=alert('XSS_MARKER')>`, Type: "reflected", Context: "html"},
		{Value: `<svg onload=alert('XSS_MARKER')>`, Type: "reflected", Context: "html"},
		{Value: `<body onload=alert('XSS_MARKER')>`, Type: "reflected", Context: "html"},
		
		// 反射型 XSS - 属性上下文
		{Value: `" onerror=alert('XSS_MARKER') "`, Type: "reflected", Context: "attribute"},
		{Value: `' onerror=alert('XSS_MARKER') '`, Type: "reflected", Context: "attribute"},
		
		// 反射型 XSS - JavaScript 上下文
		{Value: `';alert('XSS_MARKER');//'`, Type: "reflected", Context: "javascript"},
		{Value: `";alert('XSS_MARKER');//"`, Type: "reflected", Context: "javascript"},
		{Value: `'-alert('XSS_MARKER')-'`, Type: "reflected", Context: "javascript"},
		{Value: `\';alert('XSS_MARKER');//`, Type: "reflected", Context: "javascript"},
		
		// 反射型 XSS - URL 上下文
		{Value: `javascript:alert('XSS_MARKER')`, Type: "reflected", Context: "url"},
		{Value: `data:text/html,<script>alert('XSS_MARKER')</script>`, Type: "reflected", Context: "url"},
		
		// 存储型 XSS（用于 POST 请求）
		{Value: `<script>alert('stored_xss')</script>`, Type: "stored", Context: "html"},
		{Value: `<img src=x onerror=alert('stored_xss')>`, Type: "stored", Context: "html"},
		{Value: `<iframe src="javascript:alert('stored_xss')">`, Type: "stored", Context: "html"},
		
		// 其他变形
		{Value: `<scr<script>ipt>alert('XSS_MARKER')</scr</script>ipt>`, Type: "reflected", Context: "html"},
		{Value: `<img src=javascript:alert('XSS_MARKER')>`, Type: "reflected", Context: "html"},
		{Value: `<input onfocus=alert('XSS_MARKER') autofocus>`, Type: "reflected", Context: "html"},
	}
}

// getAPIEndpoints 获取 API 端点列表
func (s *XSSScanner) getAPIEndpoints() []scanner.APITarget {
	return []scanner.APITarget{
		{
			Path:       "/api/products",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "search", Type: "query", DefaultValue: "test"}},
		},
		{
			Path:   "/api/products",
			Method: "POST",
			Parameters: []scanner.Parameter{
				{Name: "name", Type: "body", DefaultValue: "test"},
				{Name: "description", Type: "body", DefaultValue: "test"},
			},
		},
		{
			Path:   "/api/products/:id",
			Method: "PUT",
			Parameters: []scanner.Parameter{
				{Name: "id", Type: "path", DefaultValue: "1"},
				{Name: "name", Type: "body", DefaultValue: "test"},
				{Name: "description", Type: "body", DefaultValue: "test"},
			},
		},
	}
}
```

- [ ] **Step 3.5: Commit XSS 检测器**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/xss.go
git commit -m "feat: implement comprehensive XSS vulnerability scanner

- Support reflected, stored, and DOM-based XSS detection
- Multiple context support: HTML, attribute, JavaScript, URL
- Check for unfiltered reflection of dangerous characters
- Include comprehensive payload library with evasion techniques"
```

---

## Task 4: 完善越权访问检测器

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/authz.go`

**Purpose:** 实现水平越权和垂直越权漏洞检测

- [ ] **Step 4.1: 编写越权检测器结构体**

```go
package detector

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// AuthzScanner 越权访问扫描器
type AuthzScanner struct {
	client          *utils.HTTPClient
	testUsers       []TestUser
	endpoints       []AuthzEndpoint
}

// TestUser 测试用户
type TestUser struct {
	ID       string
	Username string
	Token    string
	Role     string // admin, user, guest
}

// AuthzEndpoint 需要测试的端点
type AuthzEndpoint struct {
	Path           string
	Method         string
	RequiredRole   string
	ResourceParam  string
	ResourceType   string // product, metric, user
}

// NewAuthzScanner 创建越权扫描器
func NewAuthzScanner() *AuthzScanner {
	return &AuthzScanner{
		testUsers: getTestUsers(),
		endpoints: getAuthzEndpoints(),
	}
}

// Name 返回扫描器名称
func (s *AuthzScanner) Name() string {
	return "AuthzScanner"
}

// Description 返回扫描器描述
func (s *AuthzScanner) Description() string {
	return "检测水平越权和垂直越权漏洞"
}
```

- [ ] **Step 4.2: 实现核心扫描逻辑**

```go
// Scan 执行越权扫描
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

	// 1. 测试水平越权（访问其他用户的资源）
	for _, endpoint := range s.endpoints {
		if endpoint.ResourceParam != "" {
			vuln := s.testHorizontalAuthz(endpoint)
			if vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 2. 测试垂直越权（使用低权限访问高权限接口）
	for _, endpoint := range s.endpoints {
		if endpoint.RequiredRole == "admin" {
			vuln := s.testVerticalAuthz(endpoint)
			if vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 3. 测试未认证访问
	for _, endpoint := range s.endpoints {
		vuln := s.testUnauthenticatedAccess(endpoint)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities, nil
}
```

- [ ] **Step 4.3: 实现水平越权检测**

```go
// testHorizontalAuthz 测试水平越权
func (s *AuthzScanner) testHorizontalAuthz(endpoint AuthzEndpoint) *scanner.Vulnerability {
	// 尝试访问不属于自己的资源 ID
	// 通常 ID 1, 2, 3 是测试数据，尝试访问其他 ID
	testIDs := []string{"9999", "10000", "00000000000000000000"}

	for _, testID := range testIDs {
		path := strings.Replace(endpoint.Path, ":"+endpoint.ResourceParam, testID, -1)
		path = strings.Replace(path, "{:"+endpoint.ResourceParam+"}", testID, -1)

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
		}

		if err != nil {
			continue
		}

		// 如果成功访问到不属于自己的资源，存在越权
		if resp.IsSuccess() {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeAuthz,
				"水平越权访问漏洞",
				scanner.SeverityHigh,
			)
			vuln.URL = resp.URL
			vuln.Method = endpoint.Method
			vuln.Parameter = endpoint.ResourceParam
			vuln.Payload = testID
			vuln.Evidence = fmt.Sprintf("使用 ID %s 成功访问资源，状态码: %d", testID, resp.StatusCode)
			vuln.Description = fmt.Sprintf("在 %s 接口中发现水平越权漏洞，用户可以访问不属于自己权限范围内的 %s 资源", 
				endpoint.Path, endpoint.ResourceType)
			vuln.Remediation = "在服务端验证用户是否有权限访问请求的资源，使用基于资源的访问控制 (RBAC)"
			vuln.CWE = "CWE-639"
			vuln.CVSS = 8.2
			vuln.Scanner = s.Name()
			vuln.AddTag("horizontal-privilege-escalation")
			vuln.AddReference("https://owasp.org/www-project-top-ten/2017/A5_2017-Broken_Access_Control")
			return vuln
		}
	}

	return nil
}
```

- [ ] **Step 4.4: 实现垂直越权和未认证检测**

```go
// testVerticalAuthz 测试垂直越权
func (s *AuthzScanner) testVerticalAuthz(endpoint AuthzEndpoint) *scanner.Vulnerability {
	// 清除认证信息，模拟普通用户访问管理员接口
	oldClient := s.client
	s.client = utils.NewHTTPClient(oldClient.BaseURL, oldClient.Timeout)

	path := endpoint.Path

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
	}

	// 恢复认证
	s.client = oldClient

	if err != nil {
		return nil
	}

	// 如果未认证能访问管理员接口，存在越权
	if resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthz,
			"垂直越权访问漏洞（未认证访问管理员接口）",
			scanner.SeverityCritical,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = fmt.Sprintf("未认证成功访问管理员接口，状态码: %d", resp.StatusCode)
		vuln.Description = fmt.Sprintf("在 %s 管理员接口中发现垂直越权漏洞，未认证用户可访问管理员功能", endpoint.Path)
		vuln.Remediation = "在所有管理员接口上强制实施身份验证和授权检查，使用角色基础的访问控制"
		vuln.CWE = "CWE-306"
		vuln.CVSS = 9.1
		vuln.Scanner = s.Name()
		vuln.AddTag("vertical-privilege-escalation")
		vuln.AddTag("missing-authentication")
		vuln.AddReference("https://owasp.org/www-project-top-ten/2017/A5_2017-Broken_Access_Control")
		return vuln
	}

	return nil
}

// testUnauthenticatedAccess 测试未认证访问
func (s *AuthzScanner) testUnauthenticatedAccess(endpoint AuthzEndpoint) *scanner.Vulnerability {
	// 清除认证信息
	oldClient := s.client
	s.client = utils.NewHTTPClient(oldClient.BaseURL, oldClient.Timeout)

	path := endpoint.Path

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
	}

	// 恢复认证
	s.client = oldClient

	if err != nil {
		return nil
	}

	// 如果应该需要认证的接口可以被未认证访问
	if endpoint.RequiredRole != "" && resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"未认证访问漏洞",
			scanner.SeverityHigh,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = fmt.Sprintf("未认证成功访问需要认证的接口，状态码: %d", resp.StatusCode)
		vuln.Description = fmt.Sprintf("在 %s 接口中发现未认证访问漏洞，应该需要认证的接口可以被未认证用户访问", endpoint.Path)
		vuln.Remediation = "在所有需要认证的接口上实施身份验证中间件"
		vuln.CWE = "CWE-306"
		vuln.CVSS = 7.5
		vuln.Scanner = s.Name()
		vuln.AddTag("missing-authentication")
		vuln.AddReference("https://owasp.org/www-project-top-ten/2017/A2_2017-Broken_Authentication")
		return vuln
	}

	return nil
}
```

- [ ] **Step 4.5: 实现测试数据和 Commit**

```go
// getTestUsers 获取测试用户列表
func getTestUsers() []TestUser {
	return []TestUser{
		{ID: "1", Username: "admin", Role: "admin", Token: ""},
		{ID: "2", Username: "user1", Role: "user", Token: ""},
		{ID: "3", Username: "user2", Role: "user", Token: ""},
	}
}

// getAuthzEndpoints 获取需要测试的端点
func getAuthzEndpoints() []AuthzEndpoint {
	return []AuthzEndpoint{
		// 产品相关
		{Path: "/api/products/:id", Method: "GET", RequiredRole: "user", ResourceParam: "id", ResourceType: "product"},
		{Path: "/api/products/:id", Method: "PUT", RequiredRole: "user", ResourceParam: "id", ResourceType: "product"},
		{Path: "/api/products/:id", Method: "DELETE", RequiredRole: "user", ResourceParam: "id", ResourceType: "product"},
		{Path: "/api/products/:id/members", Method: "GET", RequiredRole: "user", ResourceParam: "id", ResourceType: "product"},
		{Path: "/api/products/:id/members", Method: "POST", RequiredRole: "user", ResourceParam: "id", ResourceType: "product"},
		
		// 指标相关
		{Path: "/api/metrics/:metric_id", Method: "GET", RequiredRole: "user", ResourceParam: "metric_id", ResourceType: "metric"},
		{Path: "/api/metrics/:metric_id/history", Method: "GET", RequiredRole: "user", ResourceParam: "metric_id", ResourceType: "metric"},
		{Path: "/api/metrics/:metric_id/report", Method: "POST", RequiredRole: "user", ResourceParam: "metric_id", ResourceType: "metric"},
		
		// 管理员接口
		{Path: "/api/admin/users", Method: "GET", RequiredRole: "admin", ResourceType: "user"},
		{Path: "/api/admin/products", Method: "GET", RequiredRole: "admin", ResourceType: "product"},
		{Path: "/api/admin/metrics", Method: "GET", RequiredRole: "admin", ResourceType: "metric"},
	}
}
```

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/authz.go
git commit -m "feat: implement authorization bypass vulnerability scanner

- Support horizontal privilege escalation detection
- Support vertical privilege escalation detection
- Detect unauthenticated access to protected endpoints
- Include comprehensive endpoint coverage for products, metrics, admin"
```

---

## Task 5: 完善 API 安全扫描器

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/api_scanner.go`

**Purpose:** 实现 API 端点发现和安全测试

- [ ] **Step 5.1: 编写 API 扫描器结构体**

```go
package detector

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// APIScanner API 安全扫描器
type APIScanner struct {
	client      *utils.HTTPClient
	endpoints   []scanner.APITarget
	findings    []APIFinding
}

// APIFinding API 安全发现
type APIFinding struct {
	Type        string
	Severity    scanner.Severity
	Endpoint    string
	Description string
	Evidence    string
	Remediation string
}

// NewAPIScanner 创建 API 扫描器
func NewAPIScanner() *APIScanner {
	return &APIScanner{
		endpoints: []scanner.APITarget{},
		findings:  []APIFinding{},
	}
}

// Name 返回扫描器名称
func (s *APIScanner) Name() string {
	return "APIScanner"
}

// Description 返回扫描器描述
func (s *APIScanner) Description() string {
	return "API 端点发现和安全测试"
}
```

- [ ] **Step 5.2: 实现核心扫描逻辑**

```go
// Scan 执行 API 安全扫描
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

	// 定义要测试的 API 端点
	s.endpoints = s.getAPIEndpoints()

	// 执行各类 API 安全测试
	tests := []func() *scanner.Vulnerability{
		s.testCORS,
		s.testSecurityHeaders,
		s.testHTTPMethods,
		s.testInformationDisclosure,
		s.testSensitiveFiles,
	}

	for _, test := range tests {
		if vuln := test(); vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities, nil
}
```

- [ ] **Step 5.3: 实现 CORS 和响应头测试**

```go
// testCORS 测试 CORS 配置
func (s *APIScanner) testCORS() *scanner.Vulnerability {
	// 发送带有 Origin 头的请求
	s.client.SetHeader("Origin", "https://evil.com")
	
	resp, err := s.client.Get("/api/products", nil)
	if err != nil {
		return nil
	}

	// 检查 CORS 头
	acao := resp.Headers.Get("Access-Control-Allow-Origin")
	acac := resp.Headers.Get("Access-Control-Allow-Credentials")

	// 如果允许任意 Origin 且允许 Credentials，存在安全风险
	if acao == "*" || acao == "https://evil.com" {
		if acac == "true" {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"CORS 配置错误（允许任意来源带凭证）",
				scanner.SeverityHigh,
			)
			vuln.URL = resp.URL
			vuln.Method = "GET"
			vuln.Evidence = fmt.Sprintf("Access-Control-Allow-Origin: %s, Access-Control-Allow-Credentials: %s", acao, acac)
			vuln.Description = "CORS 配置允许任意来源访问且允许携带凭证，可能导致敏感信息泄露"
			vuln.Remediation = "限制 CORS 允许的 Origin 为白名单，或禁止携带凭证时允许任意 Origin"
			vuln.CWE = "CWE-942"
			vuln.CVSS = 6.5
			vuln.Scanner = s.Name()
			vuln.AddTag("cors")
			vuln.AddTag("misconfiguration")
			vuln.AddReference("https://owasp.org/www-community/attacks/CORS_OriginHeaderScrutiny")
			return vuln
		}

		// 仅允许任意 Origin，不携带凭证，风险较低
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeMisconfig,
			"CORS 配置警告（允许任意来源）",
			scanner.SeverityLow,
		)
		vuln.URL = resp.URL
		vuln.Method = "GET"
		vuln.Evidence = fmt.Sprintf("Access-Control-Allow-Origin: %s", acao)
		vuln.Description = "CORS 配置允许任意来源访问，如果 API 返回敏感信息，建议限制来源"
		vuln.Remediation = "限制 CORS 允许的 Origin 为特定的可信域名"
		vuln.CWE = "CWE-942"
		vuln.CVSS = 3.7
		vuln.Scanner = s.Name()
		vuln.AddTag("cors")
		return vuln
	}

	return nil
}

// testSecurityHeaders 测试安全响应头
func (s *APIScanner) testSecurityHeaders() *scanner.Vulnerability {
	resp, err := s.client.Get("/api/products", nil)
	if err != nil {
		return nil
	}

	missingHeaders := []string{}
	
	securityHeaders := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"X-XSS-Protection":          "1; mode=block",
		"Content-Security-Policy":   "",
		"Strict-Transport-Security": "",
	}

	for header := range securityHeaders {
		if resp.Headers.Get(header) == "" {
			missingHeaders = append(missingHeaders, header)
		}
	}

	if len(missingHeaders) >= 3 {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeMisconfig,
			"缺少安全响应头",
			scanner.SeverityMedium,
		)
		vuln.URL = resp.URL
		vuln.Method = "GET"
		vuln.Evidence = fmt.Sprintf("缺少以下安全响应头: %s", strings.Join(missingHeaders, ", "))
		vuln.Description = "API 响应缺少重要的安全响应头，可能增加 XSS、Clickjacking 等攻击风险"
		vuln.Remediation = "添加安全响应头: X-Content-Type-Options, X-Frame-Options, X-XSS-Protection, Content-Security-Policy"
		vuln.CWE = "CWE-693"
		vuln.CVSS = 5.3
		vuln.Scanner = s.Name()
		vuln.AddTag("security-headers")
		vuln.AddTag("misconfiguration")
		vuln.AddReference("https://owasp.org/www-project-secure-headers/")
		return vuln
	}

	return nil
}
```

- [ ] **Step 5.4: 实现 HTTP 方法和信息泄露测试**

```go
// testHTTPMethods 测试 HTTP 方法
func (s *APIScanner) testHTTPMethods() *scanner.Vulnerability {
	// 测试危险的 HTTP 方法
	dangerousMethods := []string{"TRACE", "TRACK", "OPTIONS", "PUT", "DELETE"}
	allowedMethods := []string{}

	for _, method := range dangerousMethods {
		var resp *utils.HTTPResponse
		var err error

		switch method {
		case "OPTIONS":
			resp, err = s.client.Get("/api/products", nil)
			if err == nil {
				allow := resp.Headers.Get("Allow")
				if allow != "" {
					allowedMethods = append(allowedMethods, fmt.Sprintf("%s: %s", method, allow))
				}
			}
		default:
			// 尝试发送请求
			req, _ := http.NewRequest(method, s.client.BaseURL+"/api/products", nil)
			resp, err := s.client.Client.Do(req)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode != 405 && resp.StatusCode != 501 {
					allowedMethods = append(allowedMethods, method)
				}
			}
		}
	}

	// 检查是否允许 TRACE 或 TRACK（XST 攻击）
	for _, m := range allowedMethods {
		if strings.Contains(m, "TRACE") || strings.Contains(m, "TRACK") {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"危险的 HTTP 方法启用 (XST)",
				scanner.SeverityMedium,
			)
			vuln.URL = s.client.BaseURL + "/api/products"
			vuln.Method = "TRACE"
			vuln.Evidence = "服务器允许 TRACE/TRACK 方法"
			vuln.Description = "服务器允许 TRACE 或 TRACK HTTP 方法，可能存在跨站追踪 (XST) 攻击风险"
			vuln.Remediation = "禁用 TRACE 和 TRACK HTTP 方法"
			vuln.CWE = "CWE-693"
			vuln.CVSS = 5.3
			vuln.Scanner = s.Name()
			vuln.AddTag("xst")
			vuln.AddTag("http-methods")
			return vuln
		}
	}

	return nil
}

// testInformationDisclosure 测试信息泄露
func (s *APIScanner) testInformationDisclosure() *scanner.Vulnerability {
	resp, err := s.client.Get("/api/products", nil)
	if err != nil {
		return nil
	}

	body := resp.GetBodyString()

	// 检查敏感信息泄露模式
	patterns := map[string]*regexp.Regexp{
		"email":      regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
		"phone":      regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`),
		"api_key":    regexp.MustCompile(`["']?(api[_-]?key|apikey)["']?\s*[:=]\s*["']?[a-zA-Z0-9]{32,}["']?`),
		"password":   regexp.MustCompile(`["']?(password|passwd|pwd)["']?\s*[:=]\s*["']?[^"']+["']?`),
		"secret":     regexp.MustCompile(`["']?(secret|token)["']?\s*[:=]\s*["']?[a-zA-Z0-9]{20,}["']?`),
	}

	findings := []string{}
	for name, pattern := range patterns {
		if matches := pattern.FindAllString(body, 3); len(matches) > 0 {
			findings = append(findings, name)
		}
	}

	if len(findings) > 0 {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeInfoLeak,
			"API 响应信息泄露",
			scanner.SeverityMedium,
		)
		vuln.URL = resp.URL
		vuln.Method = "GET"
		vuln.Evidence = fmt.Sprintf("响应中可能包含以下敏感信息类型: %s", strings.Join(findings, ", "))
		vuln.Description = "API 响应中可能包含敏感信息（邮箱、API Key、密码等），存在信息泄露风险"
		vuln.Remediation = "审查 API 响应内容，移除不必要的敏感字段，实施响应过滤机制"
		vuln.CWE = "CWE-200"
		vuln.CVSS = 5.3
		vuln.Scanner = s.Name()
		vuln.AddTag("information-disclosure")
		return vuln
	}

	return nil
}
```

- [ ] **Step 5.5: 实现敏感文件测试和 Commit**

```go
// testSensitiveFiles 测试敏感文件暴露
func (s *APIScanner) testSensitiveFiles() *scanner.Vulnerability {
	sensitivePaths := []string{
		"/.env",
		"/.git/config",
		"/config.yaml",
		"/config.yml",
		"/application.properties",
		"/docker-compose.yml",
		"/Dockerfile",
		"/package.json",
		"/go.mod",
		"/swagger.json",
		"/swagger.yaml",
		"/api-docs",
		"/v2/api-docs",
	}

	foundPaths := []string{}

	for _, path := range sensitivePaths {
		resp, err := s.client.Get(path, nil)
		if err != nil {
			continue
		}

		// 如果返回 200 且内容不为空，可能存在敏感文件暴露
		if resp.IsSuccess() && len(resp.Body) > 0 {
			// 检查内容是否包含敏感信息特征
			body := resp.GetBodyString()
			if strings.Contains(body, "password") ||
			   strings.Contains(body, "secret") ||
			   strings.Contains(body, "API_KEY") ||
			   strings.Contains(body, "database") ||
			   strings.Contains(body, "private") {
				foundPaths = append(foundPaths, path)
			}
		}
	}

	if len(foundPaths) > 0 {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeInfoLeak,
			"敏感配置文件暴露",
			scanner.SeverityHigh,
		)
		vuln.URL = s.client.BaseURL + foundPaths[0]
		vuln.Method = "GET"
		vuln.Evidence = fmt.Sprintf("发现可访问的敏感文件: %s", strings.Join(foundPaths, ", "))
		vuln.Description = "服务器上存在可访问的敏感配置文件，可能导致密码、密钥等重要信息泄露"
		vuln.Remediation = "移除或限制对敏感配置文件的访问，使用 .htaccess 或 nginx 配置阻止访问"
		vuln.CWE = "CWE-522"
		vuln.CVSS = 7.5
		vuln.Scanner = s.Name()
		vuln.AddTag("sensitive-files")
		vuln.AddTag("information-disclosure")
		return vuln
	}

	return nil
}

// getAPIEndpoints 获取 API 端点列表
func (s *APIScanner) getAPIEndpoints() []scanner.APITarget {
	return []scanner.APITarget{
		{Path: "/api/products", Method: "GET"},
		{Path: "/api/products", Method: "POST"},
		{Path: "/api/products/:id", Method: "GET"},
		{Path: "/api/products/:id", Method: "PUT"},
		{Path: "/api/products/:id", Method: "DELETE"},
		{Path: "/api/metrics", Method: "GET"},
		{Path: "/api/metrics/:id", Method: "GET"},
		{Path: "/api/users", Method: "GET"},
	}
}
```

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/api_scanner.go
git commit -m "feat: implement comprehensive API security scanner

- Add CORS configuration testing
- Check for missing security headers
- Test for dangerous HTTP methods (XST)
- Detect information disclosure in API responses
- Scan for exposed sensitive files"
```

---

## Task 6: 完善 Nuclei 集成扫描器

**Files:**
- Modify: `GoodNewsRingSecurityTests/pkg/detector/nuclei.go`

**Purpose:** 集成 Nuclei 漏洞扫描工具

- [ ] **Step 6.1: 编写 Nuclei 扫描器结构体**

```go
package detector

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
)

// NucleiScanner Nuclei 扫描器
type NucleiScanner struct {
	nucleiPath string
	templates  []string
}

// NucleiResult Nuclei 扫描结果结构
type NucleiResult struct {
	TemplateID   string   `json:"template-id"`
	TemplatePath string   `json:"template-path"`
	Info         NucleiInfo `json:"info"`
	Type         string   `json:"type"`
	Host         string   `json:"host"`
	Matched      string   `json:"matched-at"`
	IP           string   `json:"ip"`
	Timestamp    string   `json:"timestamp"`
	MatcherStatus bool    `json:"matcher-status"`
	ExtractedResults []string `json:"extracted-results,omitempty"`
}

// NucleiInfo Nuclei 模板信息
type NucleiInfo struct {
	Name        string            `json:"name"`
	Author      string            `json:"author"`
	Severity    string            `json:"severity"`
	Description string            `json:"description"`
	Tags        []string          `json:"tags"`
	Reference   []string          `json:"reference,omitempty"`
	Classification NucleiClassification `json:"classification,omitempty"`
}

// NucleiClassification CWE/CVSS 分类
type NucleiClassification struct {
	CWEID    []string `json:"cwe-id,omitempty"`
	CVSSScore float64 `json:"cvss-score,omitempty"`
}

// NewNucleiScanner 创建 Nuclei 扫描器
func NewNucleiScanner() *NucleiScanner {
	return &NucleiScanner{
		nucleiPath: "nuclei",
		templates: []string{
			"http/default-logins",
			"http/exposures",
			"http/misconfiguration",
			"http/vulnerabilities",
		},
	}
}

// Name 返回扫描器名称
func (s *NucleiScanner) Name() string {
	return "NucleiScanner"
}

// Description 返回扫描器描述
func (s *NucleiScanner) Description() string {
	return "集成 Nuclei 漏洞扫描工具，检测已知 CVE 和配置问题"
}
```

- [ ] **Step 6.2: 实现 Nuclei 扫描核心逻辑**

```go
// Scan 执行 Nuclei 扫描
func (s *NucleiScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability

	// 检查 Nuclei 是否安装
	if !s.isNucleiInstalled() {
		return nil, fmt.Errorf("nuclei 未安装，跳过扫描")
	}

	// 创建临时输出文件
	tempDir := os.TempDir()
	outputFile := filepath.Join(tempDir, fmt.Sprintf("nuclei-output-%d.json", time.Now().Unix()))

	// 构建 Nuclei 命令
	args := []string{
		"-u", target,
		"-json",
		"-o", outputFile,
		"-nc", // 禁用颜色输出
		"-silent",
	}

	// 添加模板选择
	if len(s.templates) > 0 {
		for _, template := range s.templates {
			args = append(args, "-t", template)
		}
	}

	// 设置并发数
	if options.Threads > 0 {
		args = append(args, "-c", fmt.Sprintf("%d", options.Threads))
	}

	// 设置超时
	if options.Timeout > 0 {
		args = append(args, "-timeout", fmt.Sprintf("%d", int(options.Timeout.Seconds())))
	}

	// 添加认证头
	if options.AuthToken != "" {
		args = append(args, "-H", fmt.Sprintf("Authorization: Bearer %s", options.AuthToken))
	}

	// 执行 Nuclei
	cmd := exec.Command(s.nucleiPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// Nuclei 可能以非零退出码结束，但仍然生成了结果
		fmt.Printf("Nuclei 执行完成: %v\n", err)
	}

	// 解析结果
	results, err := s.parseResults(outputFile)
	if err != nil {
		return nil, fmt.Errorf("解析 Nuclei 结果失败: %w", err)
	}

	// 转换为漏洞对象
	for _, result := range results {
		vuln := s.convertToVulnerability(result)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	// 清理临时文件
	os.Remove(outputFile)

	return vulnerabilities, nil
}

// isNucleiInstalled 检查 Nuclei 是否已安装
func (s *NucleiScanner) isNucleiInstalled() bool {
	_, err := exec.LookPath(s.nucleiPath)
	return err == nil
}
```

- [ ] **Step 6.3: 实现结果解析和转换**

```go
// parseResults 解析 Nuclei JSON 输出
func (s *NucleiScanner) parseResults(outputFile string) ([]NucleiResult, error) {
	data, err := os.ReadFile(outputFile)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []NucleiResult{}, nil
	}

	var results []NucleiResult
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var result NucleiResult
		if err := json.Unmarshal([]byte(line), &result); err != nil {
			// 跳过无法解析的行
			continue
		}

		results = append(results, result)
	}

	return results, nil
}

// convertToVulnerability 将 Nuclei 结果转换为漏洞对象
func (s *NucleiScanner) convertToVulnerability(result NucleiResult) *scanner.Vulnerability {
	// 映射严重程度
	severity := s.mapSeverity(result.Info.Severity)

	// 确定漏洞类型
	vulnType := s.mapVulnType(result.TemplateID, result.Info.Tags)

	vuln := scanner.NewVulnerability(
		vulnType,
		result.Info.Name,
		severity,
	)

	vuln.URL = result.Host
	vuln.Description = result.Info.Description
	vuln.Evidence = fmt.Sprintf("Template: %s, Matched at: %s", result.TemplateID, result.Matched)
	vuln.Scanner = s.Name()

	// 添加 CWE
	if len(result.Info.Classification.CWEID) > 0 {
		vuln.CWE = result.Info.Classification.CWEID[0]
	}

	// 添加 CVSS
	if result.Info.Classification.CVSSScore > 0 {
		vuln.CVSS = result.Info.Classification.CVSSScore
	}

	// 添加参考链接
	for _, ref := range result.Info.Reference {
		vuln.AddReference(ref)
	}

	// 添加标签
	for _, tag := range result.Info.Tags {
		vuln.AddTag(tag)
	}

	return vuln
}

// mapSeverity 映射严重程度
func (s *NucleiScanner) mapSeverity(nucleiSeverity string) scanner.Severity {
	switch strings.ToLower(nucleiSeverity) {
	case "critical":
		return scanner.SeverityCritical
	case "high":
		return scanner.SeverityHigh
	case "medium":
		return scanner.SeverityMedium
	case "low":
		return scanner.SeverityLow
	case "info":
		return scanner.SeverityInfo
	default:
		return scanner.SeverityMedium
	}
}

// mapVulnType 映射漏洞类型
func (s *NucleiScanner) mapVulnType(templateID string, tags []string) scanner.VulnerabilityType {
	templateLower := strings.ToLower(templateID)

	for _, tag := range tags {
		tagLower := strings.ToLower(tag)

		switch {
		case contains(tagLower, []string{"sqli", "sql-injection"}):
			return scanner.VulnTypeSQLInjection
		case contains(tagLower, []string{"xss", "cross-site-scripting"}):
			return scanner.VulnTypeXSS
		case contains(tagLower, []string{"lfi", "local-file-inclusion"}):
			return scanner.VulnTypeLFI
		case contains(tagLower, []string{"rfi", "remote-file-inclusion"}):
			return scanner.VulnTypeRFI
		case contains(tagLower, []string{"rce", "remote-code-execution"}):
			return scanner.VulnTypeCommand
		case contains(tagLower, []string{"xxe", "xml-external-entity"}):
			return scanner.VulnTypeXXE
		case contains(tagLower, []string{"ssrf", "server-side-request-forgery"}):
			return scanner.VulnTypeSSRF
		case contains(tagLower, []string{"csrf", "cross-site-request-forgery"}):
			return scanner.VulnTypeCSRF
		}
	}

	// 基于模板 ID 判断
	switch {
	case strings.Contains(templateLower, "exposure") || strings.Contains(templateLower, "disclosure"):
		return scanner.VulnTypeInfoLeak
	case strings.Contains(templateLower, "default-login") || strings.Contains(templateLower, "weak-password"):
		return scanner.VulnTypeWeakPass
	default:
		return scanner.VulnTypeMisconfig
	}
}

// contains 检查字符串是否包含列表中的任意一个
func contains(s string, list []string) bool {
	for _, item := range list {
		if strings.Contains(s, item) {
			return true
		}
	}
	return false
}
```

- [ ] **Step 6.4: Commit Nuclei 集成**

```bash
cd GoodNewsRingSecurityTests
git add pkg/detector/nuclei.go
git commit -m "feat: integrate Nuclei vulnerability scanner

- Add Nuclei execution and result parsing
- Map Nuclei severity and vulnerability types
- Support authentication headers
- Include CVSS and CWE information from Nuclei"
```

---

## Task 7: 创建测试用例

**Files:**
- Create: `GoodNewsRingSecurityTests/testcases/sqlinjection/payloads.json`
- Create: `GoodNewsRingSecurityTests/testcases/xss/payloads.json`
- Create: `GoodNewsRingSecurityTests/testcases/authz/scenarios.json`

**Purpose:** 提供标准化的测试用例集合

- [ ] **Step 7.1: 创建 SQL 注入测试用例**

```json
{
  "name": "SQL Injection Test Cases",
  "version": "1.0.0",
  "test_cases": [
    {
      "id": "sqli-001",
      "name": "Basic Single Quote Error",
      "payload": "'",
      "type": "error-based",
      "database": ["mysql", "postgresql", "mssql", "oracle"],
      "description": "单引号闭合测试",
      "severity": "CRITICAL"
    },
    {
      "id": "sqli-002",
      "name": "Union Select NULL",
      "payload": "' UNION SELECT NULL-- ",
      "type": "union-based",
      "database": ["mysql", "postgresql", "mssql"],
      "description": "联合查询注入",
      "severity": "CRITICAL"
    },
    {
      "id": "sqli-003",
      "name": "MySQL Time-Based",
      "payload": "' AND (SELECT * FROM (SELECT(SLEEP(5)))a)-- ",
      "type": "time-based",
      "database": ["mysql"],
      "description": "MySQL 时间盲注",
      "severity": "HIGH"
    },
    {
      "id": "sqli-004",
      "name": "PostgreSQL Time-Based",
      "payload": "' AND pg_sleep(5)-- ",
      "type": "time-based",
      "database": ["postgresql"],
      "description": "PostgreSQL 时间盲注",
      "severity": "HIGH"
    },
    {
      "id": "sqli-005",
      "name": "Boolean-Based True",
      "payload": "' AND '1'='1",
      "type": "boolean-based",
      "database": ["mysql", "postgresql", "mssql", "oracle"],
      "description": "布尔真条件测试",
      "severity": "HIGH"
    },
    {
      "id": "sqli-006",
      "name": "Boolean-Based False",
      "payload": "' AND '1'='2",
      "type": "boolean-based",
      "database": ["mysql", "postgresql", "mssql", "oracle"],
      "description": "布尔假条件测试",
      "severity": "HIGH"
    },
    {
      "id": "sqli-007",
      "name": "Stacked Query",
      "payload": "'; DROP TABLE users-- ",
      "type": "stacked",
      "database": ["mssql", "postgresql"],
      "description": "堆叠查询注入",
      "severity": "CRITICAL"
    },
    {
      "id": "sqli-008",
      "name": "Extract Value",
      "payload": "' AND EXTRACTVALUE(1, CONCAT(0x5c, (SELECT password FROM users LIMIT 1)))-- ",
      "type": "error-based",
      "database": ["mysql"],
      "description": "MySQL 报错注入",
      "severity": "CRITICAL"
    }
  ]
}
```

- [ ] **Step 7.2: 创建 XSS 测试用例**

```json
{
  "name": "XSS Test Cases",
  "version": "1.0.0",
  "test_cases": [
    {
      "id": "xss-001",
      "name": "Basic Script Tag",
      "payload": "<script>alert('XSS')</script>",
      "type": "reflected",
      "context": "html",
      "description": "基础脚本标签注入",
      "severity": "HIGH"
    },
    {
      "id": "xss-002",
      "name": "Image Onerror",
      "payload": "<img src=x onerror=alert('XSS')>",
      "type": "reflected",
      "context": "html",
      "description": "图片错误事件注入",
      "severity": "HIGH"
    },
    {
      "id": "xss-003",
      "name": "SVG Onload",
      "payload": "<svg onload=alert('XSS')>",
      "type": "reflected",
      "context": "html",
      "description": "SVG 加载事件注入",
      "severity": "HIGH"
    },
    {
      "id": "xss-004",
      "name": "JavaScript Protocol",
      "payload": "javascript:alert('XSS')",
      "type": "reflected",
      "context": "url",
      "description": "JavaScript 伪协议",
      "severity": "MEDIUM"
    },
    {
      "id": "xss-005",
      "name": "Attribute Onerror Double Quote",
      "payload": "\" onerror=alert('XSS') \"",
      "type": "reflected",
      "context": "attribute",
      "description": "双引号属性注入",
      "severity": "HIGH"
    },
    {
      "id": "xss-006",
      "name": "JavaScript Context Break",
      "payload": "';alert('XSS');//'",
      "type": "reflected",
      "context": "javascript",
      "description": "JavaScript 上下文注入",
      "severity": "HIGH"
    },
    {
      "id": "xss-007",
      "name": "Stored XSS Script",
      "payload": "<script>alert('stored')</script>",
      "type": "stored",
      "context": "html",
      "description": "存储型 XSS",
      "severity": "CRITICAL"
    },
    {
      "id": "xss-008",
      "name": "Polyglot Payload",
      "payload": "'\"--></script><script>alert('XSS')</script>",
      "type": "reflected",
      "context": "multi",
      "description": "多上下文 Payload",
      "severity": "HIGH"
    }
  ]
}
```

- [ ] **Step 7.3: 创建越权测试用例**

```json
{
  "name": "Authorization Bypass Test Cases",
  "version": "1.0.0",
  "test_cases": [
    {
      "id": "authz-001",
      "name": "Horizontal Privilege Escalation - Product Access",
      "type": "horizontal",
      "target": "/api/products/{id}",
      "method": "GET",
      "resource_type": "product",
      "test_ids": ["9999", "10000", "00000000000000000000"],
      "description": "测试用户是否可以访问不属于自己的产品资源",
      "severity": "HIGH"
    },
    {
      "id": "authz-002",
      "name": "Horizontal Privilege Escalation - Metric Access",
      "type": "horizontal",
      "target": "/api/metrics/{metric_id}",
      "method": "GET",
      "resource_type": "metric",
      "test_ids": ["9999", "10000"],
      "description": "测试用户是否可以访问不属于自己的指标资源",
      "severity": "HIGH"
    },
    {
      "id": "authz-003",
      "name": "Vertical Privilege Escalation - Admin Users",
      "type": "vertical",
      "target": "/api/admin/users",
      "method": "GET",
      "required_role": "admin",
      "test_roles": ["user", "guest"],
      "description": "测试普通用户是否可以访问管理员接口",
      "severity": "CRITICAL"
    },
    {
      "id": "authz-004",
      "name": "Vertical Privilege Escalation - Admin Products",
      "type": "vertical",
      "target": "/api/admin/products",
      "method": "GET",
      "required_role": "admin",
      "test_roles": ["user", "guest"],
      "description": "测试普通用户是否可以访问管理员产品接口",
      "severity": "CRITICAL"
    },
    {
      "id": "authz-005",
      "name": "Unauthenticated Access - Products",
      "type": "unauthenticated",
      "target": "/api/products",
      "method": "GET",
      "description": "测试未认证用户是否可以访问需要认证的接口",
      "severity": "HIGH"
    },
    {
      "id": "authz-006",
      "name": "Unauthenticated Access - Metrics",
      "type": "unauthenticated",
      "target": "/api/metrics",
      "method": "GET",
      "description": "测试未认证用户是否可以访问需要认证的指标接口",
      "severity": "HIGH"
    }
  ]
}
```

- [ ] **Step 7.4: Commit 测试用例**

```bash
cd GoodNewsRingSecurityTests
mkdir -p testcases/sqlinjection testcases/xss testcases/authz
git add testcases/
git commit -m "test: add comprehensive security test cases

- Add SQL injection test payloads for multiple databases
- Add XSS test cases for various contexts (HTML, attribute, JS, URL)
- Add authorization bypass test scenarios
- Include severity ratings and descriptions"
```

---

## Task 8: 创建辅助脚本

**Files:**
- Create: `GoodNewsRingSecurityTests/scripts/run-security-tests.sh`

**Purpose:** 提供一键执行安全测试的脚本

- [ ] **Step 8.1: 编写安全测试执行脚本**

```bash
#!/bin/bash

set -e

# GoodNewsRing Security Tests Runner
# 一键执行安全测试

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
REPORTS_DIR="$PROJECT_DIR/reports"

# 默认配置
TARGET_URL="${TARGET_URL:-http://localhost:58306}"
OUTPUT_DIR="${OUTPUT_DIR:-$REPORTS_DIR}"
THREADS="${THREADS:-10}"
TIMEOUT="${TIMEOUT:-30}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 打印 Banner
print_banner() {
    echo ""
    echo "╔══════════════════════════════════════════════════════════╗"
    echo "║          GoodNewsRing Security Tests Runner              ║"
    echo "╚══════════════════════════════════════════════════════════╝"
    echo ""
}

# 检查依赖
check_dependencies() {
    print_info "检查依赖..."
    
    # 检查 Go
    if ! command -v go &> /dev/null; then
        print_error "Go 未安装，请先安装 Go 1.21+"
        exit 1
    fi
    
    # 检查 jq（用于解析 JSON）
    if ! command -v jq &> /dev/null; then
        print_warning "jq 未安装，JSON 解析功能将受限"
    fi
    
    print_success "依赖检查完成"
}

# 编译扫描器
build_scanner() {
    print_info "编译安全扫描器..."
    
    cd "$PROJECT_DIR"
    
    if [ ! -f "go.mod" ]; then
        print_info "初始化 Go 模块..."
        go mod init github.com/GoodNewsRing/GoodNewsRingSecurityTests 2>/dev/null || true
    fi
    
    go mod tidy
    go build -o gnr-security-scanner cmd/scanner/main.go
    
    if [ ! -f "$PROJECT_DIR/gnr-security-scanner" ]; then
        print_error "编译失败"
        exit 1
    fi
    
    print_success "扫描器编译完成"
}

# 创建输出目录
setup_output_dir() {
    print_info "设置输出目录: $OUTPUT_DIR"
    mkdir -p "$OUTPUT_DIR"
}

# 运行扫描
run_scan() {
    local scan_type=$1
    local extra_args=$2
    
    print_info "运行 $scan_type 扫描..."
    
    cd "$PROJECT_DIR"
    
    ./gnr-security-scanner \
        -target "$TARGET_URL" \
        -output "$OUTPUT_DIR" \
        -threads "$THREADS" \
        -timeout "$TIMEOUT" \
        $extra_args
    
    if [ $? -eq 0 ]; then
        print_success "$scan_type 扫描完成"
    else
        print_warning "$scan_type 扫描可能遇到问题，但继续执行"
    fi
}

# 分析结果
analyze_results() {
    print_info "分析扫描结果..."
    
    local report_file="$OUTPUT_DIR/security-report.json"
    
    if [ ! -f "$report_file" ]; then
        print_warning "未找到报告文件: $report_file"
        return
    fi
    
    if command -v jq &> /dev/null; then
        local total_vulns=$(jq '.vulnerabilities | length' "$report_file")
        local critical=$(jq '[.vulnerabilities[] | select(.severity == "CRITICAL")] | length' "$report_file")
        local high=$(jq '[.vulnerabilities[] | select(.severity == "HIGH")] | length' "$report_file")
        local medium=$(jq '[.vulnerabilities[] | select(.severity == "MEDIUM")] | length' "$report_file")
        
        echo ""
        echo "════════════════════════════════════════════════════════════"
        echo "                    扫描结果摘要"
        echo "════════════════════════════════════════════════════════════"
        echo "  目标: $TARGET_URL"
        echo "  总漏洞数: $total_vulns"
        echo "  严重: $critical | 高危: $high | 中危: $medium"
        echo "════════════════════════════════════════════════════════════"
        echo ""
        
        if [ "$critical" -gt 0 ] || [ "$high" -gt 0 ]; then
            print_error "发现严重或高危漏洞，请立即修复！"
            return 1
        elif [ "$medium" -gt 0 ]; then
            print_warning "发现中危漏洞，建议尽快修复"
        else
            print_success "未发现高危漏洞"
        fi
    else
        print_info "报告已生成: $report_file"
    fi
}

# 显示报告
show_reports() {
    echo ""
    print_info "生成的报告文件:"
    ls -lh "$OUTPUT_DIR"/security-report.* 2>/dev/null || true
    echo ""
    print_info "查看 HTML 报告:"
    echo "  open $OUTPUT_DIR/security-report.html"
}

# 主函数
main() {
    print_banner
    
    # 解析命令行参数
    SCAN_TYPE="all"
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --target)
                TARGET_URL="$2"
                shift 2
                ;;
            --output)
                OUTPUT_DIR="$2"
                shift 2
                ;;
            --threads)
                THREADS="$2"
                shift 2
                ;;
            --timeout)
                TIMEOUT="$2"
                shift 2
                ;;
            --sql-only)
                SCAN_TYPE="sql"
                shift
                ;;
            --xss-only)
                SCAN_TYPE="xss"
                shift
                ;;
            --authz-only)
                SCAN_TYPE="authz"
                shift
                ;;
            --api-only)
                SCAN_TYPE="api"
                shift
                ;;
            --help)
                echo "用法: $0 [选项]"
                echo ""
                echo "选项:"
                echo "  --target <url>      目标 URL (默认: http://localhost:58306)"
                echo "  --output <dir>      输出目录 (默认: reports/)"
                echo "  --threads <num>     线程数 (默认: 10)"
                echo "  --timeout <sec>     超时时间 (默认: 30)"
                echo "  --sql-only          仅运行 SQL 注入扫描"
                echo "  --xss-only          仅运行 XSS 扫描"
                echo "  --authz-only        仅运行越权扫描"
                echo "  --api-only          仅运行 API 安全扫描"
                echo "  --help              显示此帮助"
                exit 0
                ;;
            *)
                print_error "未知选项: $1"
                exit 1
                ;;
        esac
    done
    
    print_info "目标: $TARGET_URL"
    print_info "输出: $OUTPUT_DIR"
    
    # 执行步骤
    check_dependencies
    build_scanner
    setup_output_dir
    
    # 根据扫描类型执行
    case $SCAN_TYPE in
        sql)
            run_scan "SQL 注入" "-sql"
            ;;
        xss)
            run_scan "XSS" "-xss"
            ;;
        authz)
            run_scan "越权访问" "-authz"
            ;;
        api)
            run_scan "API 安全" "-api"
            ;;
        all)
            run_scan "完整" "-all"
            ;;
    esac
    
    # 分析结果
    analyze_results
    
    # 显示报告
    show_reports
}

# 运行主函数
main "$@"
```

- [ ] **Step 8.2: 设置脚本权限并 Commit**

```bash
cd GoodNewsRingSecurityTests
chmod +x scripts/run-security-tests.sh
git add scripts/
git commit -m "feat: add security test runner script

- One-click security scanning with dependency checking
- Support for selective scan types (SQL, XSS, Authz, API)
- Automatic report generation and analysis
- Color-coded output for better readability"
```

---

## Task 9: 更新 Makefile

**Files:**
- Modify: `GoodNewsRingSecurityTests/Makefile`

**Purpose:** 提供更便捷的构建和测试命令

- [ ] **Step 9.1: 编写完整的 Makefile**

```makefile
.PHONY: all build test clean install run help
.PHONY: scan scan-sql scan-xss scan-authz scan-api scan-all
.PHONY: report deps fmt lint

# 配置
BINARY_NAME=gnr-security-scanner
BUILD_DIR=.
CMD_DIR=cmd/scanner
OUTPUT_DIR=reports

# Go 配置
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# 默认目标
all: deps build

# 构建
build:
	@echo "🔨 构建 $(BINARY_NAME)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/main.go
	@echo "✅ 构建完成"

# 清理
clean:
	@echo "🧹 清理构建文件..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf $(OUTPUT_DIR)/*
	@echo "✅ 清理完成"

# 安装依赖
deps:
	@echo "📦 安装依赖..."
	$(GOMOD) tidy
	@echo "✅ 依赖安装完成"

# 格式化代码
fmt:
	@echo "📝 格式化代码..."
	$(GOCMD) fmt ./...
	@echo "✅ 格式化完成"

# 运行测试
test:
	@echo "🧪 运行测试..."
	$(GOTEST) -v ./...
	@echo "✅ 测试完成"

# 运行完整扫描
run: build
	@echo "🔍 运行完整安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -all

# 扫描命令
scan: scan-all

scan-all: build
	@echo "🔍 运行完整安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -all -output $(OUTPUT_DIR)

scan-sql: build
	@echo "🔍 运行 SQL 注入扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -sql -output $(OUTPUT_DIR)

scan-xss: build
	@echo "🔍 运行 XSS 扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -xss -output $(OUTPUT_DIR)

scan-authz: build
	@echo "🔍 运行越权扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -authz -output $(OUTPUT_DIR)

scan-api: build
	@echo "🔍 运行 API 安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -api -output $(OUTPUT_DIR)

# 使用脚本运行
scan-script:
	@echo "🔍 使用脚本运行安全扫描..."
	./scripts/run-security-tests.sh

# 查看报告
report:
	@if [ -f $(OUTPUT_DIR)/security-report.html ]; then \
		echo "📊 打开报告..."; \
		open $(OUTPUT_DIR)/security-report.html || xdg-open $(OUTPUT_DIR)/security-report.html || echo "请手动打开: $(OUTPUT_DIR)/security-report.html"; \
	else \
		echo "❌ 报告不存在，请先运行扫描"; \
	fi

# 查看 JSON 报告
cat-report:
	@if [ -f $(OUTPUT_DIR)/security-report.json ]; then \
		cat $(OUTPUT_DIR)/security-report.json | jq '.'; \
	else \
		echo "❌ JSON 报告不存在"; \
	fi

# 安装到系统
install: build
	@echo "📥 安装到 /usr/local/bin..."
	cp $(BINARY_NAME) /usr/local/bin/
	@echo "✅ 安装完成"

# 卸载
uninstall:
	@echo "🗑️  卸载..."
	rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "✅ 卸载完成"

# 帮助
help:
	@echo "GoodNewsRing Security Tests - Makefile 帮助"
	@echo ""
	@echo "构建命令:"
	@echo "  make build       - 构建扫描器"
	@echo "  make deps        - 安装依赖"
	@echo "  make clean       - 清理构建文件"
	@echo "  make fmt         - 格式化代码"
	@echo ""
	@echo "扫描命令:"
	@echo "  make scan        - 运行完整扫描"
	@echo "  make scan-sql    - 仅运行 SQL 注入扫描"
	@echo "  make scan-xss    - 仅运行 XSS 扫描"
	@echo "  make scan-authz  - 仅运行越权扫描"
	@echo "  make scan-api    - 仅运行 API 安全扫描"
	@echo ""
	@echo "报告命令:"
	@echo "  make report      - 打开 HTML 报告"
	@echo "  make cat-report  - 查看 JSON 报告"
	@echo ""
	@echo "其他命令:"
	@echo "  make test        - 运行测试"
	@echo "  make install     - 安装到系统"
	@echo "  make uninstall   - 从系统卸载"
	@echo "  make help        - 显示此帮助"
```

- [ ] **Step 9.2: Commit Makefile**

```bash
cd GoodNewsRingSecurityTests
git add Makefile
git commit -m "feat: update Makefile with comprehensive commands

- Add build, clean, deps, fmt, test targets
- Add selective scan targets (sql, xss, authz, api)
- Add report viewing commands
- Include install/uninstall targets"
```

---

## Task 10: 验证和测试

**Files:**
- Execute: Build and test commands

**Purpose:** 确保所有组件正常工作

- [ ] **Step 10.1: 下载依赖并构建**

```bash
cd GoodNewsRingSecurityTests
go mod tidy
go build -o gnr-security-scanner cmd/scanner/main.go
```

Expected: 构建成功，生成可执行文件

- [ ] **Step 10.2: 测试扫描器帮助信息**

```bash
cd GoodNewsRingSecurityTests
./gnr-security-scanner -help
```

Expected: 显示帮助信息和可用选项

- [ ] **Step 10.3: 运行快速扫描测试**

```bash
cd GoodNewsRingSecurityTests
./gnr-security-scanner -target http://localhost:58306 -api -output reports
```

Expected: 扫描完成，生成报告文件

- [ ] **Step 10.4: 验证报告生成**

```bash
cd GoodNewsRingSecurityTests
ls -la reports/
```

Expected: 生成 security-report.html, security-report.md, security-report.json

- [ ] **Step 10.5: 最终 Commit**

```bash
cd GoodNewsRingSecurityTests
git add -A
git commit -m "feat: complete security testing framework implementation

- Implement all detector modules: SQL injection, XSS, Authz, API, Nuclei
- Add HTTP utility module with authentication support
- Complete configuration management with YAML support
- Add comprehensive test cases for all vulnerability types
- Create helper scripts and enhanced Makefile
- All components tested and working"
```

---

## Task 11: 更新 go.mod 依赖

**Files:**
- Modify: `GoodNewsRingSecurityTests/go.mod`

- [ ] **Step 11.1: 确保 go.mod 包含所有依赖**

```bash
cd GoodNewsRingSecurityTests
go mod tidy
go mod verify
```

- [ ] **Step 11.2: Commit 依赖更新**

```bash
cd GoodNewsRingSecurityTests
git add go.mod go.sum
git commit -m "chore: update go.mod dependencies

- Add YAML configuration support
- Verify all dependencies"
```

---

## 成功标准

- ✅ HTTP 工具模块完整实现，支持认证和多种 HTTP 方法
- ✅ 配置管理模块支持 YAML 加载和验证
- ✅ 所有检测器实现完成：SQL 注入、XSS、越权、API 安全、Nuclei
- ✅ 测试用例覆盖主要漏洞类型
- ✅ 辅助脚本和 Makefile 便于使用
- ✅ 扫描器可成功编译和运行
- ✅ 报告生成正常工作（HTML、Markdown、JSON）

## 后续建议

1. **持续集成**: 在 CI/CD 流程中集成安全扫描
2. **定期更新**: 更新漏洞 payload 和测试用例
3. **扩展覆盖**: 添加更多 API 端点和业务场景测试
4. **性能优化**: 添加并发控制和扫描速度优化
5. **报告增强**: 添加漏洞趋势分析和历史对比

