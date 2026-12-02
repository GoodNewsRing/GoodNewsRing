package detector

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// RateLimitScanner 速率限制测试扫描器
type RateLimitScanner struct {
	client *utils.HTTPClient
	tests  []RateLimitTest
}

// RateLimitTest 速率限制测试配置
type RateLimitTest struct {
	Name            string
	Endpoint        string
	Method          string
	BurstCount      int
	ConcurrentCount int
	DelayBetween    time.Duration
	ExpectedStatus  int
}

// RateLimitResult 速率限制测试结果
type RateLimitResult struct {
	TestName          string
	TotalRequests     int
	SuccessCount      int
	RateLimitedCount  int
	ErrorCount        int
	FirstLimitHit     int
	ResponseTimeAvg   time.Duration
	HasRateLimit      bool
	RateLimitHeaders  map[string]string
}

// NewRateLimitScanner 创建速率限制扫描器
func NewRateLimitScanner() *RateLimitScanner {
	return &RateLimitScanner{
	tests: getDefaultRateLimitTests(),
	}
}

// Name 返回扫描器名称
func (s *RateLimitScanner) Name() string {
	return "RateLimitScanner"
}

// Description 返回扫描器描述
func (s *RateLimitScanner) Description() string {
	return "检测API端点是否实施速率限制保护"
}

// Scan 执行速率限制测试
func (s *RateLimitScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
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

	// 使用API目录获取端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 执行速率限制测试
	for _, test := range s.tests {
		result := s.executeRateLimitTest(test)

		// 分析测试结果
		if vuln := s.analyzeResult(result, test, target); vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	// 测试特定敏感端点
	sensitiveVulns := s.testSensitiveEndpoints(catalog)
	vulnerabilities = append(vulnerabilities, sensitiveVulns...)

	return vulnerabilities, nil
}

// executeRateLimitTest 执行速率限制测试
func (s *RateLimitScanner) executeRateLimitTest(test RateLimitTest) *RateLimitResult {
	result := &RateLimitResult{
		TestName:         test.Name,
		TotalRequests:    test.BurstCount,
		RateLimitHeaders: make(map[string]string),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	rateLimitedCount := 0
	errorCount := 0
	firstLimitHit := -1
	var totalResponseTime time.Duration

	// 使用通道控制并发
	semaphore := make(chan bool, test.ConcurrentCount)

	for i := 0; i < test.BurstCount; i++ {
		wg.Add(1)
		semaphore <- true

		go func(index int) {
			defer wg.Done()
			defer func() { <-semaphore }()

			start := time.Now()
			resp, err := s.sendRequest(test.Endpoint, test.Method)
			elapsed := time.Since(start)

			mu.Lock()
			defer mu.Unlock()

			totalResponseTime += elapsed

			if err != nil {
				errorCount++
				return
			}

			// 检查速率限制响应码 (429)
			if resp.StatusCode == 429 {
				rateLimitedCount++
				if firstLimitHit == -1 {
					firstLimitHit = index + 1
				}
				result.HasRateLimit = true

				// 提取速率限制头
				for _, header := range []string{"X-RateLimit-Limit", "X-RateLimit-Remaining",
					"X-RateLimit-Reset", "Retry-After", "X-RateLimit-Window"} {
					if value := resp.Headers.Get(header); value != "" {
						result.RateLimitHeaders[header] = value
					}
				}
			} else if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				successCount++
			} else {
				errorCount++
			}
		}(i)

		// 请求间隔延迟
		if test.DelayBetween > 0 {
			time.Sleep(test.DelayBetween)
		}
	}

	wg.Wait()

	result.SuccessCount = successCount
	result.RateLimitedCount = rateLimitedCount
	result.ErrorCount = errorCount
	result.FirstLimitHit = firstLimitHit

	if test.BurstCount > 0 {
		result.ResponseTimeAvg = totalResponseTime / time.Duration(test.BurstCount)
	}

	return result
}

// sendRequest 发送测试请求
func (s *RateLimitScanner) sendRequest(path, method string) (*utils.HTTPResponse, error) {
	// 替换路径参数
	path = strings.Replace(path, ":id", "1", -1)
	path = strings.Replace(path, ":product_id", "1", -1)
	path = strings.Replace(path, ":metric_id", "1", -1)
	path = strings.Replace(path, ":user_id", "1", -1)

	switch method {
	case "GET":
		return s.client.Get(path, nil)
	case "POST":
		return s.client.Post(path, []byte(`{"test":"data"}`))
	case "PUT":
		return s.client.Put(path, []byte(`{"test":"data"}`))
	case "DELETE":
		return s.client.Delete(path)
	default:
		return s.client.Get(path, nil)
	}
}

// analyzeResult 分析测试结果
func (s *RateLimitScanner) analyzeResult(result *RateLimitResult, test RateLimitTest, target string) *scanner.Vulnerability {
	// 如果没有触发速率限制且所有请求都成功，说明缺少保护
	if !result.HasRateLimit && result.SuccessCount == test.BurstCount {
		// 只有当请求数量足够大时才报告漏洞
		if test.BurstCount >= 20 {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"缺少速率限制保护",
				scanner.SeverityMedium,
			)
			vuln.URL = target + test.Endpoint
			vuln.Method = test.Method
			vuln.Evidence = fmt.Sprintf("在 %d 个并发请求内未触发任何速率限制 (成功率: %d/%d)",
				test.ConcurrentCount, result.SuccessCount, result.TotalRequests)
			vuln.Description = fmt.Sprintf("%s %s 端点缺少速率限制保护，可能导致暴力破解或资源耗尽攻击", test.Method, test.Endpoint)
			vuln.Remediation = "实施速率限制措施: 1) 基于IP地址的请求频率限制; 2) 基于用户账户的请求限制; 3) 对敏感操作实施更严格的限制; 4) 使用滑动窗口或令牌桶算法实现平滑限流"
			vuln.CWE = "CWE-770"
			vuln.CVSS = 5.3
			vuln.Scanner = s.Name()
			vuln.AddTag("rate-limit")
			vuln.AddTag("brute-force")
			vuln.AddReference("https://owasp.org/www-community/attacks/Rate_limiting")
			return vuln
		}
	}

	return nil
}

// testSensitiveEndpoints 测试敏感端点的速率限制
func (s *RateLimitScanner) testSensitiveEndpoints(catalog *config.APICatalog) []scanner.Vulnerability {
	var vulnerabilities []scanner.Vulnerability

	// 定义敏感端点测试
	sensitiveTests := []RateLimitTest{
		{Name: "Login Brute Force", Endpoint: "/api/auth/login", Method: "POST", BurstCount: 10, ConcurrentCount: 5},
		{Name: "Register Abuse", Endpoint: "/api/auth/register", Method: "POST", BurstCount: 10, ConcurrentCount: 5},
		{Name: "Password Reset Abuse", Endpoint: "/api/auth/forgot-password", Method: "POST", BurstCount: 10, ConcurrentCount: 3},
		{Name: "API Key Create Abuse", Endpoint: "/api/auth/api-keys", Method: "POST", BurstCount: 15, ConcurrentCount: 5},
	}

	for _, test := range sensitiveTests {
		// 检查端点是否存在
		endpointExists := false
		allEndpoints := catalog.GetAllEndpoints()
		for _, ep := range allEndpoints {
			if ep.Path == test.Endpoint && ep.Method == test.Method {
				endpointExists = true
				break
			}
		}

		if !endpointExists {
			continue
		}

		result := s.executeRateLimitTest(test)

		// 敏感端点应该有更严格的速率限制
		if !result.HasRateLimit {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeMisconfig,
				"敏感端点缺少速率限制",
				scanner.SeverityHigh,
			)
			vuln.URL = catalog.BaseURL + test.Endpoint
			vuln.Method = test.Method
			vuln.Evidence = fmt.Sprintf("敏感操作 %s 未实施速率限制保护 (测试请求数: %d)", test.Name, test.BurstCount)
			vuln.Description = fmt.Sprintf("敏感端点 %s %s 缺少速率限制保护，容易受到暴力破解或滥用攻击", test.Method, test.Endpoint)
			vuln.Remediation = "对敏感端点实施严格的速率限制: 1) 登录接口限制每分钟3-5次尝试; 2) 注册接口限制每小时10次; 3) 密码重置限制每小时3次; 4) 实施账户锁定策略"
			vuln.CWE = "CWE-307"
			vuln.CVSS = 6.5
			vuln.Scanner = s.Name()
			vuln.AddTag("rate-limit")
			vuln.AddTag("sensitive-endpoint")
			vuln.AddTag("brute-force")
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	return vulnerabilities
}

// getDefaultRateLimitTests 获取默认速率限制测试
func getDefaultRateLimitTests() []RateLimitTest {
	return []RateLimitTest{
		{
			Name:            "General API Burst Test",
			Endpoint:        "/api/products",
			Method:          "GET",
			BurstCount:      30,
			ConcurrentCount: 10,
			DelayBetween:    10 * time.Millisecond,
		},
		{
			Name:            "Create Operation Test",
			Endpoint:        "/api/products",
			Method:          "POST",
			BurstCount:      20,
			ConcurrentCount: 5,
			DelayBetween:    50 * time.Millisecond,
		},
		{
			Name:            "Sequential Request Test",
			Endpoint:        "/api/metrics",
			Method:          "GET",
			BurstCount:      50,
			ConcurrentCount: 1,
			DelayBetween:    0,
		},
	}
}

// measureResponseTimeVariance 测量响应时间变化
func (s *RateLimitScanner) measureResponseTimeVariance(test RateLimitTest) (avg, variance time.Duration) {
	var times []time.Duration

	for i := 0; i < 10; i++ {
		start := time.Now()
		s.sendRequest(test.Endpoint, test.Method)
		times = append(times, time.Since(start))
		time.Sleep(100 * time.Millisecond)
	}

	// 计算平均值
	var total time.Duration
	for _, t := range times {
		total += t
	}
	avg = total / time.Duration(len(times))

	// 计算方差
	var sumSquares time.Duration
	for _, t := range times {
		diff := t - avg
		sumSquares += diff * diff
	}
	variance = sumSquares / time.Duration(len(times))

	return avg, variance
}

// checkRateLimitHeaders 检查速率限制响应头
func (s *RateLimitScanner) checkRateLimitHeaders(headers map[string][]string) map[string]string {
	rateLimitHeaders := make(map[string]string)

	headerNames := []string{
		"X-RateLimit-Limit",
		"X-RateLimit-Remaining",
		"X-RateLimit-Reset",
		"X-RateLimit-Window",
		"Retry-After",
		"X-Rate-Limit-Limit",
		"X-Rate-Limit-Remaining",
		"RateLimit-Limit",
		"RateLimit-Remaining",
		"RateLimit-Reset",
	}

	for _, name := range headerNames {
		if values, ok := headers[name]; ok && len(values) > 0 {
			rateLimitHeaders[name] = values[0]
		}
	}

	return rateLimitHeaders
}

// calculateOptimalBurst 计算最佳测试爆发值
func (s *RateLimitScanner) calculateOptimalBurst(endpoint string) int {
	// 基于端点类型返回推荐的爆发请求数
	if strings.Contains(endpoint, "auth") || strings.Contains(endpoint, "login") {
		return 10 // 认证端点使用较小的爆发值
	}
	if strings.Contains(endpoint, "admin") {
		return 15 // 管理员端点
	}
	return 30 // 普通端点
}
