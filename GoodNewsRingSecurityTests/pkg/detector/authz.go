package detector

import (
	"fmt"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// AuthzScanner 越权访问扫描器
type AuthzScanner struct {
	client    *utils.HTTPClient
	testUsers []TestUser
	endpoints []AuthzEndpoint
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
	Path          string
	Method        string
	RequiredRole  string
	ResourceParam string
	ResourceType  string // product, metric, user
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

// Scan 执行越权扫描
func (s *AuthzScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 获取所有需要认证的端点
	protectedEndpoints := applyProtectedEndpointSelection(catalog, options)

	// 1. 测试水平越权（访问其他用户的资源）
	for _, endpoint := range protectedEndpoints {
		if hasPathParam(endpoint) {
			vuln := s.testHorizontalAuthzWithEndpoint(endpoint)
			if vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
			}
		}
	}

	// 2. 测试垂直越权（使用低权限访问管理员接口）
	adminEndpoints := applyAdminEndpointSelection(catalog, options)
	for _, endpoint := range adminEndpoints {
		vuln := s.testVerticalAuthzWithEndpoint(endpoint)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	// 3. 测试未认证访问
	for _, endpoint := range protectedEndpoints {
		vuln := s.testUnauthenticatedAccessWithEndpoint(endpoint)
		if vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities, nil
}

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
// hasPathParam 检查端点是否有路径参数
func hasPathParam(endpoint config.Endpoint) bool {
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			return true
		}
	}
	return false
}

// getPathParam 获取路径参数名
func getPathParam(endpoint config.Endpoint) (string, bool) {
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			return param.Name, true
		}
	}
	return "", false
}

// testHorizontalAuthzWithEndpoint 使用 config.Endpoint 测试水平越权
func (s *AuthzScanner) testHorizontalAuthzWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	paramName, ok := getPathParam(endpoint)
	if !ok {
		return nil
	}

	// 尝试访问不属于自己的资源 ID
	testIDs := []string{"9999", "10000", "00000000000000000000"}

	for _, testID := range testIDs {
		path := strings.Replace(endpoint.Path, ":"+paramName, testID, -1)
		path = strings.Replace(path, "{:"+paramName+"}", testID, -1)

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
			vuln.Parameter = paramName
			vuln.Payload = testID
			vuln.Evidence = fmt.Sprintf("使用 ID %s 成功访问资源，状态码: %d", testID, resp.StatusCode)
			vuln.Description = fmt.Sprintf("在 %s 接口中发现水平越权漏洞，用户可以访问不属于自己权限范围内的资源", endpoint.Path)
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

// testVerticalAuthzWithEndpoint 使用 config.Endpoint 测试垂直越权
func (s *AuthzScanner) testVerticalAuthzWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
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

// testUnauthenticatedAccessWithEndpoint 使用 config.Endpoint 测试未认证访问
func (s *AuthzScanner) testUnauthenticatedAccessWithEndpoint(endpoint config.Endpoint) *scanner.Vulnerability {
	// 跳过 WebSocket 端点
	if endpoint.Method == "WS" {
		return nil
	}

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
	if resp.IsSuccess() {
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
