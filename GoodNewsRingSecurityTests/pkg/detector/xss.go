package detector

import (
	"fmt"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// XSSScanner XSS 扫描器
type XSSScanner struct {
	client   *utils.HTTPClient
	payloads []XSSPayload
	markers  []string
}

// XSSPayload XSS 测试 Payload
type XSSPayload struct {
	Value   string
	Type    string // reflected, stored, dom
	Context string // html, attribute, javascript, url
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

// Scan 执行 XSS 扫描
func (s *XSSScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 获取所有需要测试的端点
	endpoints := s.filterXSSEndpoints(applyEndpointSelection(catalog, options))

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
// filterXSSEndpoints 过滤可能存在 XSS 的端点
func (s *XSSScanner) filterXSSEndpoints(endpoints []config.Endpoint) []config.Endpoint {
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
			strings.Contains(endpoint.Path, "notifications") {
			filtered = append(filtered, endpoint)
		}
	}

	return filtered
}

// testXSSWithEndpoint 使用 config.Endpoint 测试单个 payload 的 XSS
func (s *XSSScanner) testXSSWithEndpoint(endpoint config.Endpoint, param config.Parameter, payload XSSPayload) *scanner.Vulnerability {
	// 生成唯一标记用于检测反射
	marker := fmt.Sprintf("GNR_XSS_%d", len(payload.Value))
	testPayload := strings.Replace(payload.Value, "XSS_MARKER", marker, -1)

	// 发送请求
	resp, err := s.sendRequestWithEndpoint(endpoint, param, testPayload)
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

// sendRequestWithEndpoint 使用 config.Endpoint 发送请求
func (s *XSSScanner) sendRequestWithEndpoint(endpoint config.Endpoint, param config.Parameter, value string) (*utils.HTTPResponse, error) {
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
