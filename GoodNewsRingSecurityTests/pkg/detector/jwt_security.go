package detector

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// JWTSecurityScanner JWT安全扫描器
type JWTSecurityScanner struct {
	client   *utils.HTTPClient
	payloads []JWTPayload
	weakKeys []string
}

// JWTPayload JWT测试配置
type JWTPayload struct {
	AttackType  string `json:"attack_type"`
	Header      string `json:"header,omitempty"`
	Payload     string `json:"payload,omitempty"`
	Secret      string `json:"secret,omitempty"`
	Description string `json:"description"`
}

// NewJWTSecurityScanner 创建JWT安全扫描器
func NewJWTSecurityScanner() *JWTSecurityScanner {
	return &JWTSecurityScanner{
		payloads: getJWTDefaultPayloads(),
		weakKeys: getWeakJWTSecrets(),
	}
}

// Name 返回扫描器名称
func (s *JWTSecurityScanner) Name() string {
	return "JWTSecurityScanner"
}

// Description 返回扫描器描述
func (s *JWTSecurityScanner) Description() string {
	return "检测JWT实现的安全缺陷"
}

// Scan 执行JWT安全扫描
func (s *JWTSecurityScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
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

	// 如果有提供JWT token，进行详细分析
	if options.AuthToken != "" {
		// 1. 测试算法混淆攻击
		if vuln := s.testAlgorithmConfusion(options.AuthToken); vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}

		// 2. 测试弱密钥
		if vuln := s.testWeakSecret(options.AuthToken); vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}

		// 3. 分析token结构
		if vuln := s.analyzeTokenStructure(options.AuthToken); vuln != nil {
			vulnerabilities = append(vulnerabilities, *vuln)
		}
	}

	// 4. 测试需要认证的端点的JWT验证
	vulns := s.testJWTValidation(target)
	vulnerabilities = append(vulnerabilities, vulns...)

	return vulnerabilities, nil
}

// testAlgorithmConfusion 测试算法混淆攻击 (alg: none, RS256->HS256)
func (s *JWTSecurityScanner) testAlgorithmConfusion(token string) *scanner.Vulnerability {
	// 解析原始token
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}

	// 1. 测试 alg: none
	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	noneToken := noneHeader + "." + parts[1] + "."

	// 尝试使用 alg:none token 访问端点
	if s.isTokenAccepted(noneToken) {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"JWT算法混淆漏洞 (alg: none)",
			scanner.SeverityCritical,
		)
		vuln.Payload = noneToken[:50] + "..."
		vuln.Evidence = "服务器接受了 alg:none 签名的JWT token"
		vuln.Description = "JWT实现未验证算法类型，攻击者可使用 alg:none 伪造token，完全绕过签名验证"
		vuln.Remediation = "严格验证JWT header中的alg字段，拒绝'none'算法；使用白名单限制允许的算法"
		vuln.CWE = "CWE-327"
		vuln.CVSS = 9.8
		vuln.Scanner = s.Name()
		vuln.AddTag("jwt")
		vuln.AddTag("algorithm-confusion")
		vuln.AddTag("alg-none")
		vuln.AddReference("https://auth0.com/blog/critical-vulnerabilities-in-json-web-token-libraries/")
		return vuln
	}

	// 2. 测试 RS256 -> HS256 切换 (需要公钥，这里只是检测是否存在此漏洞模式)
	hs256Header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	hs256Token := hs256Header + "." + parts[1] + "." + parts[2]

	if s.isTokenAcceptedWithDifferentBehavior(hs256Token, token) {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"JWT算法混淆漏洞 (RS256->HS256)",
			scanner.SeverityHigh,
		)
		vuln.Payload = hs256Token[:50] + "..."
		vuln.Evidence = "服务器在算法切换后表现出不同的验证行为"
		vuln.Description = "JWT实现可能存在算法混淆漏洞，攻击者可能使用RS256的公钥作为HS256的密钥来伪造token"
		vuln.Remediation = "强制使用特定的签名算法，不接受客户端指定的算法；分离不同算法的密钥管理"
		vuln.CWE = "CWE-327"
		vuln.CVSS = 8.1
		vuln.Scanner = s.Name()
		vuln.AddTag("jwt")
		vuln.AddTag("algorithm-confusion")
		vuln.AddTag("rs256-to-hs256")
		vuln.AddReference("https://auth0.com/blog/critical-vulnerabilities-in-json-web-token-libraries/")
		return vuln
	}

	return nil
}

// testWeakSecret 测试弱密钥
func (s *JWTSecurityScanner) testWeakSecret(token string) *scanner.Vulnerability {
	// 解析token获取header和payload
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}

	headerJSON, _ := base64.RawURLEncoding.DecodeString(parts[0])
	_, _ = base64.RawURLEncoding.DecodeString(parts[1])

	// 检查是否是HS256或HS512算法
	var header map[string]interface{}
	json.Unmarshal(headerJSON, &header)

	alg, _ := header["alg"].(string)
	if alg != "HS256" && alg != "HS384" && alg != "HS512" {
		return nil // 只测试HMAC算法
	}

	// 尝试用弱密钥生成签名并比较
	for _, secret := range s.weakKeys {
		if s.verifySignature(parts[0]+"."+parts[1], parts[2], secret, alg) {
			vuln := scanner.NewVulnerability(
				scanner.VulnTypeWeakPass,
				"JWT弱密钥漏洞",
				scanner.SeverityCritical,
			)
			vuln.Payload = "密钥: " + secret
			vuln.Evidence = fmt.Sprintf("成功使用弱密钥 '%s' 验证了JWT签名", secret)
			vuln.Description = "JWT使用弱密钥进行签名，攻击者可通过暴力破解伪造有效的JWT token"
			vuln.Remediation = "使用至少256位(32字节)的强随机密钥；定期轮换密钥；使用密钥管理系统"
			vuln.CWE = "CWE-326"
			vuln.CVSS = 9.1
			vuln.Scanner = s.Name()
			vuln.AddTag("jwt")
			vuln.AddTag("weak-secret")
			vuln.AddTag("brute-force")
			vuln.AddReference("https://tools.ietf.org/html/rfc7518")
			return vuln
		}
	}

	return nil
}

// analyzeTokenStructure 分析token结构问题
func (s *JWTSecurityScanner) analyzeTokenStructure(token string) *scanner.Vulnerability {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}

	var header map[string]interface{}
	var payload map[string]interface{}

	json.Unmarshal(headerJSON, &header)
	json.Unmarshal(payloadJSON, &payload)

	issues := []string{}

	// 检查过期时间
	if exp, ok := payload["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			issues = append(issues, "Token已过期")
		}
	} else {
		issues = append(issues, "Token缺少exp(过期时间)声明")
	}

	// 检查签发时间
	if _, ok := payload["iat"].(float64); !ok {
		issues = append(issues, "Token缺少iat(签发时间)声明")
	}

	// 检查签发者
	if _, ok := payload["iss"].(string); !ok {
		issues = append(issues, "Token缺少iss(签发者)声明")
	}

	// 检查受众
	if _, ok := payload["aud"].(string); !ok {
		issues = append(issues, "Token缺少aud(受众)声明")
	}

	// 检查算法强度
	alg, _ := header["alg"].(string)
	if alg == "none" {
		issues = append(issues, "使用了不安全的'none'算法")
	} else if alg == "HS256" {
		// HS256本身没问题，但可以建议使用更强的算法
		// issues = append(issues, "建议使用更强的签名算法(如RS256或HS512)")
	}

	if len(issues) > 2 {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeMisconfig,
			"JWT配置安全问题",
			scanner.SeverityMedium,
		)
		vuln.Evidence = strings.Join(issues, "; ")
		vuln.Description = "JWT token存在配置安全问题，可能导致安全风险"
		vuln.Remediation = "完善JWT配置: 1) 始终设置exp(过期时间); 2) 包含iat(签发时间); 3) 设置iss(签发者)和aud(受众); 4) 使用安全的签名算法"
		vuln.CWE = "CWE-613"
		vuln.CVSS = 5.3
		vuln.Scanner = s.Name()
		vuln.AddTag("jwt")
		vuln.AddTag("configuration")
		return vuln
	}

	return nil
}

// testJWTValidation 测试JWT验证逻辑
func (s *JWTSecurityScanner) testJWTValidation(target string) []scanner.Vulnerability {
	var vulnerabilities []scanner.Vulnerability

	// 使用API目录获取需要认证的端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	protectedEndpoints := catalog.GetProtectedEndpoints()
	if len(protectedEndpoints) == 0 {
		return vulnerabilities
	}

	// 测试第一个受保护端点
	testEndpoint := protectedEndpoints[0]
	path := testEndpoint.Path
	for _, param := range testEndpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	// 1. 测试无token访问
	resp, _ := s.client.Get(path, nil)
	if resp != nil && resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"JWT验证缺失",
			scanner.SeverityCritical,
		)
		vuln.URL = target + path
		vuln.Method = testEndpoint.Method
		vuln.Evidence = fmt.Sprintf("未提供JWT token即可访问受保护资源(状态码: %d)", resp.StatusCode)
		vuln.Description = "API端点未正确验证JWT token，允许未认证访问受保护资源"
		vuln.Remediation = "在所有受保护端点实施JWT验证中间件，拒绝无有效token的请求"
		vuln.CWE = "CWE-306"
		vuln.CVSS = 9.1
		vuln.Scanner = s.Name()
		vuln.AddTag("jwt")
		vuln.AddTag("missing-validation")
		vulnerabilities = append(vulnerabilities, *vuln)
	}

	// 2. 测试过期token
	expiredToken := s.createExpiredToken()
	s.client.SetJWTToken(expiredToken)
	resp, _ = s.client.Get(path, nil)
	if resp != nil && resp.IsSuccess() {
		vuln := scanner.NewVulnerability(
			scanner.VulnTypeAuthn,
			"JWT过期token被接受",
			scanner.SeverityHigh,
		)
		vuln.URL = target + path
		vuln.Method = testEndpoint.Method
		vuln.Payload = expiredToken[:50] + "..."
		vuln.Evidence = "服务器接受了已过期的JWT token"
		vuln.Description = "JWT实现未正确验证token的exp声明，允许使用过期token访问资源"
		vuln.Remediation = "严格验证JWT的exp声明，拒绝过期token"
		vuln.CWE = "CWE-613"
		vuln.CVSS = 7.5
		vuln.Scanner = s.Name()
		vuln.AddTag("jwt")
		vuln.AddTag("expired-token")
		vulnerabilities = append(vulnerabilities, *vuln)
	}

	return vulnerabilities
}

// isTokenAccepted 检查token是否被服务器接受
func (s *JWTSecurityScanner) isTokenAccepted(token string) bool {
	// 使用简单端点测试token是否有效
	catalog := config.GetDefaultAPICatalog()
	protectedEndpoints := catalog.GetProtectedEndpoints()
	if len(protectedEndpoints) == 0 {
		return false
	}

	testEndpoint := protectedEndpoints[0]
	path := testEndpoint.Path

	// 替换路径参数
	for _, param := range testEndpoint.Parameters {
		if param.Type == "path" {
			path = strings.Replace(path, ":"+param.Name, "1", -1)
		}
	}

	// 创建临时客户端测试
	testClient := utils.NewHTTPClient(s.client.BaseURL, s.client.Timeout)
	testClient.SetJWTToken(token)

	resp, err := testClient.Get(path, nil)
	if err != nil {
		return false
	}

	// 如果响应不是401/403，可能token被接受了
	return resp.StatusCode != 401 && resp.StatusCode != 403
}

// isTokenAcceptedWithDifferentBehavior 检查token切换后是否有不同行为
func (s *JWTSecurityScanner) isTokenAcceptedWithDifferentBehavior(testToken, originalToken string) bool {
	// 简化检测：比较两种token的响应状态码
	accepted1 := s.isTokenAccepted(testToken)
	accepted2 := s.isTokenAccepted(originalToken)

	return accepted1 != accepted2
}

// verifySignature 验证JWT签名
func (s *JWTSecurityScanner) verifySignature(message, signature, secret, alg string) bool {
	// 简化实现：这里仅做字符串比较，实际应使用crypto/hmac计算
	// 在实际实现中，应该根据算法使用正确的HMAC或RSA验证

	// 对于演示目的，返回false，实际实现需要正确的签名验证
	return false
}

// createExpiredToken 创建一个过期的token
func (s *JWTSecurityScanner) createExpiredToken() string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sub":"test","exp":%d,"iat":%d}`, time.Now().Add(-time.Hour).Unix(), time.Now().Add(-2*time.Hour).Unix())))
	return header + "." + payload + ".invalidsignature"
}

// getJWTDefaultPayloads 获取默认JWT payloads
func getJWTDefaultPayloads() []JWTPayload {
	return []JWTPayload{
		{AttackType: "alg_none", Header: `{"alg":"none","typ":"JWT"}`, Description: "算法混淆 - alg:none"},
		{AttackType: "alg_confusion", Header: `{"alg":"HS256","typ":"JWT"}`, Description: "算法混淆 - RS256转HS256"},
		{AttackType: "weak_secret", Secret: "secret", Description: "弱密钥测试"},
		{AttackType: "empty_secret", Secret: "", Description: "空密钥测试"},
	}
}

// getWeakJWTSecrets 获取常见弱密钥列表
func getWeakJWTSecrets() []string {
	return []string{
		"secret",
		"Secret",
		"SECRET",
		"password",
		"Password",
		"123456",
		"12345678",
		"qwerty",
		"abc123",
		"letmein",
		"welcome",
		"admin",
		"root",
		"toor",
		"pass",
		"passw0rd",
		"login",
		"user",
		"test",
		"test123",
		"demo",
		"example",
		"jwt",
		"token",
		"auth",
		"key",
		"private",
		"default",
		"changeme",
		"",
	}
}

// decodeJWT 解码JWT（不验证签名）
func (s *JWTSecurityScanner) decodeJWT(token string) (header, payload map[string]interface{}, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, nil, fmt.Errorf("invalid JWT format")
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, nil, err
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, nil, err
	}

	header = make(map[string]interface{})
	payload = make(map[string]interface{})

	json.Unmarshal(headerJSON, &header)
	json.Unmarshal(payloadJSON, &payload)

	return header, payload, nil
}

// getTokenAge 获取token年龄
func (s *JWTSecurityScanner) getTokenAge(payload map[string]interface{}) time.Duration {
	if iat, ok := payload["iat"].(float64); ok {
		age := time.Since(time.Unix(int64(iat), 0))
		return age
	}
	return 0
}

// extractKid 提取key ID
func (s *JWTSecurityScanner) extractKid(header map[string]interface{}) string {
	if kid, ok := header["kid"].(string); ok {
		return kid
	}
	return ""
}

// isSensitiveClaim 检查是否包含敏感声明
func (s *JWTSecurityScanner) isSensitiveClaim(claim string) bool {
	sensitiveClaims := []string{"password", "secret", "key", "token", "credential", "auth"}
	claimLower := strings.ToLower(claim)
	for _, sensitive := range sensitiveClaims {
		if strings.Contains(claimLower, sensitive) {
			return true
		}
	}
	return false
}

// sanitizeBase64 清理base64字符串
func (s *JWTSecurityScanner) sanitizeBase64(str string) string {
	// 移除base64填充并处理URL安全字符
	str = strings.TrimRight(str, "=")
	str = strings.ReplaceAll(str, "-", "+")
	str = strings.ReplaceAll(str, "_", "/")
	return str
}

// detectJWTInResponse 在响应中检测JWT
func (s *JWTSecurityScanner) detectJWTInResponse(body string) []string {
	// JWT模式匹配
	jwtPattern := regexp.MustCompile(`eyJ[a-zA-Z0-9_-]*\.eyJ[a-zA-Z0-9_-]*\.[a-zA-Z0-9_-]*`)
	return jwtPattern.FindAllString(body, -1)
}
