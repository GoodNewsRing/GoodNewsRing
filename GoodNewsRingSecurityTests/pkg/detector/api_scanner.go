package detector

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// APIScanner API 安全扫描器
type APIScanner struct {
	client    *utils.HTTPClient
	endpoints []scanner.APITarget
	findings  []APIFinding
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

// Scan 执行 API 安全扫描
func (s *APIScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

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
		{"SensitiveFiles", func(e config.Endpoint) *scanner.Vulnerability { return s.testSensitiveFiles() }},
	}

	// 测试公开端点
	for _, endpoint := range applyPublicEndpointSelection(catalog, options) {
		for _, test := range tests {
			if vuln := test.fn(endpoint); vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 测试认证端点
	for _, endpoint := range applyProtectedEndpointSelection(catalog, options) {
		for _, test := range tests {
			if vuln := test.fn(endpoint); vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	return vulnerabilities, nil
}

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
		"email":    regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
		"phone":    regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`),
		"api_key":  regexp.MustCompile(`["']?(api[_-]?key|apikey)["']?\s*[:=]\s*["']?[a-zA-Z0-9]{32,}["']?`),
		"password": regexp.MustCompile(`["']?(password|passwd|pwd)["']?\s*[:=]\s*["']?[^"']+["']?`),
		"secret":   regexp.MustCompile(`["']?(secret|token)["']?\s*[:=]\s*["']?[a-zA-Z0-9]{20,}["']?`),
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
// testCORSWithEndpoint 测试 CORS 配置
func (s *APIScanner) testCORSWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	s.client.SetHeader("Origin", "https://evil.com")

	path := endpoint.Path
	// 替换路径参数
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	resp, err := s.client.Get(path, nil)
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
	path := endpoint.Path
	// 替换路径参数
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	resp, err := s.client.Get(path, nil)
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

	path := endpoint.Path
	// 替换路径参数
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	for _, method := range dangerousMethods {
		req, _ := http.NewRequest(method, s.client.BaseURL+path, nil)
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
			vuln.URL = s.client.BaseURL + path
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

// testSensitiveFilesWithEndpoint 测试敏感文件暴露（endpoint 版本）
func (s *APIScanner) testSensitiveFilesWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	// 复用现有的 testSensitiveFiles 逻辑
	return s.testSensitiveFiles()
}
