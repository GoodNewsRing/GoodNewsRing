package detector

import (
	"fmt"
	"strings"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// SQLInjectionScanner SQL 注入扫描器
type SQLInjectionScanner struct {
	client  *utils.HTTPClient
	payloads []string
	errors   []string
}

// NewSQLInjectionScanner 创建 SQL 注入扫描器
func NewSQLInjectionScanner() *SQLInjectionScanner {
	return &SQLInjectionScanner{
		payloads: getSQLInjectionPayloads(),
		errors:   getSQLInjectionErrors(),
	}
}

// Name 返回扫描器名称
func (s *SQLInjectionScanner) Name() string {
	return "SQLInjectionScanner"
}

// Description 返回扫描器描述
func (s *SQLInjectionScanner) Description() string {
	return "检测 SQL 注入漏洞，支持错误型、布尔盲注、时间盲注"
}

// Scan 执行 SQL 注入扫描
func (s *SQLInjectionScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

	// 使用 API 目录获取所有端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 获取所有需要测试的端点
	endpoints := s.filterSQLEndpoints(applyEndpointSelection(catalog, options))

	for _, endpoint := range endpoints {
		for _, param := range endpoint.Parameters {
			// 只测试字符串类型的参数
			if param.DataType != "string" && param.DataType != "object" {
				continue
			}

			for _, payload := range s.payloads {
				vuln := s.testInjectionWithEndpoint(endpoint, param, payload)
				if vuln != nil {
					vulnerabilities = append(vulnerabilities, *vuln)
					break
				}
			}
		}
	}

	return vulnerabilities, nil
}

// testInjection 测试单个 payload 的注入
func (s *SQLInjectionScanner) testInjection(endpoint scanner.APITarget, param scanner.Parameter, payload string) *scanner.Vulnerability {
	// 根据参数类型构建请求
	var resp *utils.HTTPResponse
	var err error

	switch param.Type {
	case "query":
		params := map[string]string{param.Name: payload}
		resp, err = s.client.Get(endpoint.Path, params)
	case "body":
		body := fmt.Sprintf(`{"%s": "%s"}`, param.Name, payload)
		resp, err = s.client.Post(endpoint.Path, []byte(body))
	case "path":
		path := strings.Replace(endpoint.Path, "{:"+param.Name+"}", payload, 1)
		resp, err = s.client.Get(path, nil)
	default:
		return nil
	}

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
		vuln.AddReference("https://owasp.org/www-community/attacks/SQL_Injection")
		return vuln
	}

	// 检查布尔盲注
	if s.checkBooleanBasedInjection(endpoint, param) {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeSQLInjection,
			"SQL 注入漏洞 (布尔盲注)",
			scanner.SeverityHigh,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Parameter = param.Name
		vuln.Payload = payload
		vuln.Evidence = "通过布尔条件观察到响应差异"
		vuln.Description = fmt.Sprintf("在 %s 接口的 %s 参数中发现布尔盲注漏洞", endpoint.Path, param.Name)
		vuln.Remediation = "使用参数化查询，避免动态拼接 SQL 语句"
		vuln.CWE = "CWE-89"
		vuln.CVSS = 8.1
		vuln.Scanner = s.Name()
		vuln.AddTag("boolean-based")
		vuln.AddReference("https://owasp.org/www-community/attacks/Blind_SQL_Injection")
		return vuln
	}

	// 检查时间盲注
	if s.checkTimeBasedInjection(endpoint, param) {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeSQLInjection,
			"SQL 注入漏洞 (时间盲注)",
			scanner.SeverityHigh,
		)
		vuln.URL = resp.URL
		vuln.Method = endpoint.Method
		vuln.Parameter = param.Name
		vuln.Payload = payload
		vuln.Evidence = "通过时间延迟观察到响应时间差异"
		vuln.Description = fmt.Sprintf("在 %s 接口的 %s 参数中发现时间盲注漏洞", endpoint.Path, param.Name)
		vuln.Remediation = "使用参数化查询，限制数据库查询执行时间"
		vuln.CWE = "CWE-89"
		vuln.CVSS = 8.1
		vuln.Scanner = s.Name()
		vuln.AddTag("time-based")
		vuln.AddReference("https://owasp.org/www-community/attacks/Blind_SQL_Injection")
		return vuln
	}

	return nil
}

// checkErrorBasedInjection 检查错误型 SQL 注入
func (s *SQLInjectionScanner) checkErrorBasedInjection(resp *utils.HTTPResponse) bool {
	body := resp.GetBodyString()
	for _, errPattern := range s.errors {
		if strings.Contains(body, errPattern) {
			return true
		}
	}
	return false
}

// checkBooleanBasedInjection 检查布尔盲注
func (s *SQLInjectionScanner) checkBooleanBasedInjection(endpoint scanner.APITarget, param scanner.Parameter) bool {
	// 测试真条件
	truePayload := param.DefaultValue + "' AND '1'='1"
	trueResp, err := s.sendRequest(endpoint, param, truePayload)
	if err != nil {
		return false
	}

	// 测试假条件
	falsePayload := param.DefaultValue + "' AND '1'='2"
	falseResp, err := s.sendRequest(endpoint, param, falsePayload)
	if err != nil {
		return false
	}

	// 比较响应差异
	trueBody := trueResp.GetBodyString()
	falseBody := falseResp.GetBodyString()

	// 如果真条件和假条件的响应明显不同，可能存在布尔盲注
	return len(trueBody) > len(falseBody)+100 || strings.Contains(trueBody, "success")
}

// checkTimeBasedInjection 检查时间盲注
func (s *SQLInjectionScanner) checkTimeBasedInjection(endpoint scanner.APITarget, param scanner.Parameter) bool {
	// 测试延迟 payload
	timePayloads := []string{
		param.DefaultValue + "' AND (SELECT * FROM (SELECT(SLEEP(3)))a) -- ",
		param.DefaultValue + "' AND pg_sleep(3) -- ",
		param.DefaultValue + "; WAITFOR DELAY '00:00:03' -- ",
	}

	for _, payload := range timePayloads {
		start := time.Now()
		_, err := s.sendRequest(endpoint, param, payload)
		if err != nil {
			continue
		}
		duration := time.Since(start)

		// 如果响应时间超过 2 秒，可能存在时间盲注
		if duration > 2*time.Second {
			return true
		}
	}

	return false
}

// sendRequest 发送请求
func (s *SQLInjectionScanner) sendRequest(endpoint scanner.APITarget, param scanner.Parameter, value string) (*utils.HTTPResponse, error) {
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

// getAPIEndpoints 获取 API 端点列表
func (s *SQLInjectionScanner) getAPIEndpoints() []scanner.APITarget {
	return []scanner.APITarget{
		{
			Path:       "/api/products",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "search", Type: "query", DefaultValue: "test"}},
		},
		{
			Path:       "/api/products/:id",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "id", Type: "path", DefaultValue: "1"}},
		},
		{
			Path:       "/api/products/:id/metrics",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "id", Type: "path", DefaultValue: "1"}},
		},
		{
			Path:       "/api/metrics/:metric_id/history",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "metric_id", Type: "path", DefaultValue: "1"}},
		},
		{
			Path:       "/api/products/:id/dashboard-metrics",
			Method:     "GET",
			Parameters: []scanner.Parameter{{Name: "id", Type: "path", DefaultValue: "1"}},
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
			Path:   "/api/products/:id/members",
			Method: "POST",
			Parameters: []scanner.Parameter{
				{Name: "id", Type: "path", DefaultValue: "1"},
				{Name: "email", Type: "body", DefaultValue: "test@test.com"},
			},
		},
		{
			Path:   "/api/metrics/:metric_id/report",
			Method: "POST",
			Parameters: []scanner.Parameter{
				{Name: "metric_id", Type: "path", DefaultValue: "1"},
				{Name: "value", Type: "body", DefaultValue: "100"},
			},
		},
	}
}

// getSQLInjectionPayloads 获取 SQL 注入 payload 列表
func getSQLInjectionPayloads() []string {
	return []string{
		// 错误型注入
		"'",
		"''",
		"`",
		"\\\"",
		"\\'",
		// 注释型
		"'-- ",
		"'/*",
		"' OR '1'='1",
		"' OR '1'='1'-- ",
		"' OR '1'='1'/*",
		// 联合查询
		"' UNION SELECT NULL-- ",
		"' UNION SELECT NULL,NULL-- ",
		"' UNION SELECT NULL,NULL,NULL-- ",
		// 时间盲注
		"' AND SLEEP(3)-- ",
		"' AND (SELECT * FROM (SELECT(SLEEP(3)))a)-- ",
		// 布尔盲注
		"' AND 1=1-- ",
		"' AND 1=2-- ",
		// 堆叠查询
		"'; DROP TABLE users-- ",
		// MySQL 特定
		"' AND EXTRACTVALUE(1, CONCAT(0x5c, (SELECT password FROM users LIMIT 1)))-- ",
		// PostgreSQL 特定
		"' AND pg_sleep(3)-- ",
		// MSSQL 特定
		"'; WAITFOR DELAY '00:00:03'-- ",
		// Oracle 特定
		"' AND 1=DBMS_PIPE.RECEIVE_MESSAGE(CHR(65)||CHR(66)||CHR(67),3)-- ",
	}
}

// getSQLInjectionErrors 获取 SQL 错误特征
func getSQLInjectionErrors() []string {
	return []string{
		// MySQL
		"SQL syntax",
		"mysql_fetch_array",
		"mysql_num_rows",
		"supplied argument is not a valid MySQL result resource",
		"check the manual that corresponds to your MySQL",
		"MySQL server version for the right syntax to use",
		"You have an error in your SQL syntax",
		"Warning: mysql_",
		"MySqlException",
		// PostgreSQL
		"PostgreSQL query failed",
		"pg_query",
		"pg_fetch_array",
		"PSQLException",
		"Query failed: ERROR:",
		// MSSQL
		"Microsoft SQL Native Client error",
		"OLE DB Provider",
		"SqlException",
		"System.Data.SqlClient",
		"Unclosed quotation mark",
		// Oracle
		"ORA-",
		"Oracle error",
		"Oracle driver",
		"quoted string not properly terminated",
		// SQLite
		"SQLite/JDBCDriver",
		"sqlite_query",
		"SQLiteException",
		// 通用
		"syntax error",
		"unexpected",
		"invalid",
	}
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

// testInjectionWithEndpoint 使用 config.Endpoint 测试单个 payload 的注入
func (s *SQLInjectionScanner) testInjectionWithEndpoint(endpoint config.Endpoint, param config.Parameter, payload string) *scanner.Vulnerability {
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
