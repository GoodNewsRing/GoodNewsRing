package detector

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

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

// NewCSRFScanner 创建CSRF扫描器
func NewCSRFScanner() *CSRFScanner {
	return &CSRFScanner{
		payloads: getCSRFDefaultPayloads(),
	}
}

// Name 返回扫描器名称
func (s *CSRFScanner) Name() string {
	return "CSRFScanner"
}

// Description 返回扫描器描述
func (s *CSRFScanner) Description() string {
	return "检测API端点是否缺乏CSRF保护"
}

// Scan 执行CSRF扫描
func (s *CSRFScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

	// 使用API目录获取端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 测试状态变更端点
	endpoints := s.getStateChangingEndpoints(catalog, options)

	for _, endpoint := range endpoints {
		vuln := s.testCSRFProtection(endpoint)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities, nil
}

// getStateChangingEndpoints 获取状态变更端点
func (s *CSRFScanner) getStateChangingEndpoints(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	var endpoints []config.Endpoint

	allEndpoints := applyEndpointSelection(catalog, options)
	for _, endpoint := range allEndpoints {
		// 只测试 POST, PUT, DELETE 方法
		if endpoint.Method == "POST" || endpoint.Method == "PUT" || endpoint.Method == "DELETE" {
			endpoints = append(endpoints, endpoint)
		}
	}

	return endpoints
}

// testCSRFProtection 测试CSRF保护
func (s *CSRFScanner) testCSRFProtection(endpoint config.Endpoint) *scanner.Vulnerability {
	// 构建请求路径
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

	var resp *utils.HTTPResponse
	var err error

	// 发送不带CSRF token的请求
	switch endpoint.Method {
	case "POST":
		body := s.buildRequestBody(endpoint)
		resp, err = s.client.Post(path, []byte(body))
	case "PUT":
		body := s.buildRequestBody(endpoint)
		resp, err = s.client.Put(path, []byte(body))
	case "DELETE":
		resp, err = s.client.Delete(path)
	default:
		return nil
	}

	if err != nil {
		return nil
	}

	// 检查是否成功执行了状态变更操作
	if resp.IsSuccess() {
		// 检查响应头中是否有CSRF防护相关头
		csrfHeader := resp.Headers.Get("X-CSRF-Token")
		xFrameOptions := resp.Headers.Get("X-Frame-Options")
		csp := resp.Headers.Get("Content-Security-Policy")

		// 如果成功执行且无CSRF防护，记录漏洞
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthz,
			"CSRF保护缺失",
			scanner.SeverityHigh,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = fmt.Sprintf("请求成功执行(状态码: %d)，未检测到CSRF防护机制", resp.StatusCode)
		vuln.Description = fmt.Sprintf("%s %s 端点缺乏CSRF保护，攻击者可构造恶意请求，在用户不知情的情况下执行状态变更操作", endpoint.Method, endpoint.Path)
		vuln.Remediation = "实施CSRF防护措施: 1) 使用CSRF Token验证; 2) 检查Origin/Referer头; 3) 对状态变更操作使用SameSite Cookie; 4) 添加X-Frame-Options和CSP响应头防止点击劫持"
		vuln.CWE = "CWE-352"
		vuln.CVSS = 6.5
		vuln.Scanner = s.Name()
		vuln.AddTag("csrf")
		vuln.AddTag("missing-protection")

		// 添加防护状态信息
		if csrfHeader == "" {
			vuln.Evidence += "; 无 X-CSRF-Token 头"
		}
		if xFrameOptions == "" {
			vuln.Evidence += "; 无 X-Frame-Options 头"
		}
		if csp == "" {
			vuln.Evidence += "; 无 Content-Security-Policy 头"
		}

		vuln.AddReference("https://owasp.org/www-community/attacks/csrf")
		vuln.AddReference("https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html")

		return vuln
	}

	return nil
}

// buildRequestBody 构建请求体
func (s *CSRFScanner) buildRequestBody(endpoint config.Endpoint) string {
	if len(endpoint.Parameters) == 0 {
		return "{}"
	}

	var fields []string
	for _, param := range endpoint.Parameters {
		if param.Type == "body" {
			value := "test"
			if param.DataType == "number" {
				value = "1"
			} else if param.DataType == "boolean" {
				value = "true"
			}
			fields = append(fields, fmt.Sprintf(`"%s":"%s"`, param.Name, value))
		}
	}

	if len(fields) == 0 {
		return "{}"
	}

	return "{" + strings.Join(fields, ",") + "}"
}

// testOriginValidation 测试Origin头验证
func (s *CSRFScanner) testOriginValidation(endpoint config.Endpoint) *scanner.Vulnerability {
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

	// 设置伪造的Origin头
	s.client.SetHeader("Origin", "https://evil.com")
	s.client.SetHeader("Referer", "https://evil.com/malicious")

	body := s.buildRequestBody(endpoint)
	resp, err := s.client.Post(path, []byte(body))

	if err != nil {
		return nil
	}

	if resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthz,
			"CSRF: Origin/Referer验证缺失",
			scanner.SeverityMedium,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Evidence = "请求成功执行，未验证Origin/Referer头"
		vuln.Description = fmt.Sprintf("%s %s 端点未验证Origin或Referer头，无法有效防御CSRF攻击", endpoint.Method, endpoint.Path)
		vuln.Remediation = "验证请求的Origin和Referer头，确保请求来自合法的源站"
		vuln.CWE = "CWE-352"
		vuln.CVSS = 5.3
		vuln.Scanner = s.Name()
		vuln.AddTag("csrf")
		vuln.AddTag("origin-validation")
		vuln.AddReference("https://owasp.org/www-community/attacks/csrf")

		return vuln
	}

	return nil
}

// LoadPayloadsFromFile 从文件加载CSRF payloads
func (s *CSRFScanner) LoadPayloadsFromFile(filepath string) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	var payloads []CSRFPayload
	if err := json.Unmarshal(data, &payloads); err != nil {
		return err
	}

	s.payloads = payloads
	return nil
}

// getCSRFDefaultPayloads 获取默认CSRF payloads
func getCSRFDefaultPayloads() []CSRFPayload {
	return []CSRFPayload{
		{
			Method:      "POST",
			Path:        "/api/products",
			Body:        `{"name":"CSRF Test","description":"Test Product"}`,
			Headers:     map[string]string{"Content-Type": "application/json"},
			Description: "测试产品创建接口的CSRF保护",
		},
		{
			Method:      "PUT",
			Path:        "/api/products/1",
			Body:        `{"name":"CSRF Test Modified"}`,
			Headers:     map[string]string{"Content-Type": "application/json"},
			Description: "测试产品更新接口的CSRF保护",
		},
		{
			Method:      "DELETE",
			Path:        "/api/products/1",
			Description: "测试产品删除接口的CSRF保护",
		},
	}
}
