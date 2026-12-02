package detector

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// FileUploadScanner 文件上传安全扫描器
type FileUploadScanner struct {
	client    *utils.HTTPClient
	testFiles []UploadTestFile
}

// UploadTestFile 上传测试文件配置
type UploadTestFile struct {
	Filename    string
	ContentType string
	Content     []byte
	TestType    string
	Description string
	Dangerous   bool
}

// NewFileUploadScanner 创建文件上传扫描器
func NewFileUploadScanner() *FileUploadScanner {
	return &FileUploadScanner{
		testFiles: getDefaultUploadTestFiles(),
	}
}

// Name 返回扫描器名称
func (s *FileUploadScanner) Name() string {
	return "FileUploadScanner"
}

// Description 返回扫描器描述
func (s *FileUploadScanner) Description() string {
	return "检测文件上传功能的安全缺陷"
}

// Scan 执行文件上传安全扫描
func (s *FileUploadScanner) Scan(target string, options *scanner.ScanOptions) ([]scanner.Vulnerability, error) {
	var vulnerabilities []scanner.Vulnerability
	s.client = newConfiguredHTTPClient(target, options)

	// 使用API目录获取端点
	catalog := config.GetDefaultAPICatalog()
	catalog.BaseURL = target

	// 获取文件上传相关端点
	uploadEndpoints := s.getUploadEndpoints(catalog, options)

	for _, endpoint := range uploadEndpoints {
		for _, testFile := range s.testFiles {
			vuln := s.testFileUpload(endpoint, testFile)
			if vuln != nil {
				vulnerabilities = append(vulnerabilities, *vuln)
				if testFile.Dangerous {
					break // 危险文件测试找到一个就停止
				}
			}
		}
	}

	return vulnerabilities, nil
}

// getUploadEndpoints 获取文件上传相关端点
func (s *FileUploadScanner) getUploadEndpoints(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	var endpoints []config.Endpoint

	uploadKeywords := []string{"upload", "file", "image", "avatar", "document", "import", "attachment"}

	allEndpoints := applyEndpointSelection(catalog, options)
	for _, endpoint := range allEndpoints {
		// 跳过 WebSocket 端点
		if endpoint.Method == "WS" {
			continue
		}

		// 检查路径是否包含上传相关关键词
		pathLower := strings.ToLower(endpoint.Path)
		for _, keyword := range uploadKeywords {
			if strings.Contains(pathLower, keyword) {
				endpoints = append(endpoints, endpoint)
				break
			}
		}

		// 检查参数是否包含文件相关类型
		for _, param := range endpoint.Parameters {
			if strings.Contains(strings.ToLower(param.DataType), "file") ||
				strings.Contains(strings.ToLower(param.Name), "file") ||
				strings.Contains(strings.ToLower(param.Name), "image") ||
				strings.Contains(strings.ToLower(param.Name), "upload") {
				// 避免重复
				alreadyAdded := false
				for _, e := range endpoints {
					if e.Path == endpoint.Path && e.Method == endpoint.Method {
						alreadyAdded = true
						break
					}
				}
				if !alreadyAdded {
					endpoints = append(endpoints, endpoint)
				}
				break
			}
		}
	}

	return endpoints
}

// testFileUpload 测试文件上传
func (s *FileUploadScanner) testFileUpload(endpoint config.Endpoint, testFile UploadTestFile) *scanner.Vulnerability {
	path := endpoint.Path

	// 替换路径参数
	for _, p := range endpoint.Parameters {
		if p.Type == "path" {
			defaultValue := "1"
			if p.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+p.Name, defaultValue, -1)
		}
	}

	// 构建multipart表单
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	// 添加文件字段
	fileWriter, err := writer.CreateFormFile("file", testFile.Filename)
	if err != nil {
		return nil
	}

	_, err = fileWriter.Write(testFile.Content)
	if err != nil {
		return nil
	}

	// 添加其他表单字段
	for _, param := range endpoint.Parameters {
		if param.Type == "body" && param.Name != "file" {
			writer.WriteField(param.Name, "test_value")
		}
	}

	writer.Close()

	// 发送请求
	req, err := http.NewRequest(endpoint.Method, s.client.BaseURL+path, &requestBody)
	if err != nil {
		return nil
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 添加认证头
	if s.client.JWTToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.client.JWTToken)
	}

	// 执行请求
	resp, err := s.client.Client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	// 分析响应
	return s.analyzeUploadResponse(endpoint, testFile, resp)
}

// analyzeUploadResponse 分析上传响应
func (s *FileUploadScanner) analyzeUploadResponse(endpoint config.Endpoint, testFile UploadTestFile, resp *http.Response) *scanner.Vulnerability {
	// 检查是否成功上传了危险文件
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if testFile.Dangerous {
			severity := scanner.SeverityHigh
			if strings.HasSuffix(testFile.Filename, ".php") ||
				strings.HasSuffix(testFile.Filename, ".jsp") ||
				strings.HasSuffix(testFile.Filename, ".asp") ||
				strings.HasSuffix(testFile.Filename, ".aspx") {
				severity = scanner.SeverityCritical
			}

			vuln := scanner.NewVulnerability(
				scanner.VulnTypeCommand,
				"文件上传安全漏洞",
				severity,
			)
			vuln.URL = resp.Request.URL.String()
			vuln.Method = endpoint.Method
			vuln.Payload = testFile.Filename
			vuln.Evidence = fmt.Sprintf("成功上传潜在危险文件: %s (Content-Type: %s)", testFile.Filename, testFile.ContentType)
			vuln.Description = fmt.Sprintf("在 %s 接口中发现文件上传安全漏洞。%s", endpoint.Path, testFile.Description)
			vuln.Remediation = "实施文件上传安全措施: 1) 使用白名单验证文件扩展名; 2) 验证文件MIME类型与内容; 3) 重命名上传文件，移除原始扩展名; 4) 将上传文件存储在非Web可访问目录; 5) 使用内容安全策略限制文件执行; 6) 扫描上传文件是否包含恶意代码"
			vuln.CWE = "CWE-434"
			vuln.CVSS = 8.8
			if severity == scanner.SeverityCritical {
				vuln.CVSS = 9.8
			}
			vuln.Scanner = s.Name()
			vuln.AddTag("file-upload")
			vuln.AddTag("unrestricted-upload")
			vuln.AddReference("https://owasp.org/www-community/vulnerabilities/Unrestricted_File_Upload")
			vuln.AddReference("https://portswigger.net/web-security/file-upload")

			return vuln
		}
	}

	return nil
}

// testExtensionBypass 测试扩展名绕过
func (s *FileUploadScanner) testExtensionBypass(endpoint config.Endpoint) *scanner.Vulnerability {
	bypassPayloads := []UploadTestFile{
		{Filename: "test.php.jpg", ContentType: "image/jpeg", Content: []byte("<?php echo 'shell'; ?>"), TestType: "double_extension", Description: "双扩展名绕过(.php.jpg)", Dangerous: true},
		{Filename: "test.php%00.jpg", ContentType: "image/jpeg", Content: []byte("<?php echo 'shell'; ?>"), TestType: "null_byte", Description: "空字节截断绕过", Dangerous: true},
		{Filename: "test.PHP", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "case_bypass", Description: "大小写绕过(.PHP)", Dangerous: true},
		{Filename: "test.pHp", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "mixed_case", Description: "混合大小写绕过", Dangerous: true},
		{Filename: "test.php.", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "trailing_dot", Description: "尾部点绕过", Dangerous: true},
		{Filename: "test.php...", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "multiple_dots", Description: "多点绕过", Dangerous: true},
		{Filename: "test.php5", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "alternative_ext", Description: "替代扩展名(.php5)", Dangerous: true},
		{Filename: "test.phtml", ContentType: "application/x-php", Content: []byte("<?php echo 'shell'; ?>"), TestType: "alternative_ext", Description: "替代扩展名(.phtml)", Dangerous: true},
	}

	for _, testFile := range bypassPayloads {
		vuln := s.testFileUpload(endpoint, testFile)
		if vuln != nil {
			vuln.Name = "文件上传: 扩展名绕过"
			vuln.Evidence += fmt.Sprintf(" (绕过技术: %s)", testFile.TestType)
			return vuln
		}
	}

	return nil
}

// testMIMETypeBypass 测试MIME类型欺骗
func (s *FileUploadScanner) testMIMETypeBypass(endpoint config.Endpoint) *scanner.Vulnerability {
	mimeBypassPayloads := []UploadTestFile{
		{Filename: "test.php", ContentType: "image/jpeg", Content: []byte("<?php echo 'shell'; ?>"), TestType: "mime_spoof", Description: "MIME类型欺骗(image/jpeg伪装)", Dangerous: true},
		{Filename: "test.php", ContentType: "image/png", Content: []byte("<?php echo 'shell'; ?>"), TestType: "mime_spoof", Description: "MIME类型欺骗(image/png伪装)", Dangerous: true},
		{Filename: "test.php", ContentType: "application/pdf", Content: []byte("<?php echo 'shell'; ?>"), TestType: "mime_spoof", Description: "MIME类型欺骗(pdf伪装)", Dangerous: true},
	}

	for _, testFile := range mimeBypassPayloads {
		vuln := s.testFileUpload(endpoint, testFile)
		if vuln != nil {
			vuln.Name = "文件上传: MIME类型验证绕过"
			return vuln
		}
	}

	return nil
}

// getDefaultUploadTestFiles 获取默认上传测试文件
func getDefaultUploadTestFiles() []UploadTestFile {
	return []UploadTestFile{
		// Web Shell 文件
		{Filename: "test.php", ContentType: "application/x-php", Content: []byte("<?php echo 'Test Upload'; ?>"), TestType: "php_shell", Description: "PHP Web Shell", Dangerous: true},
		{Filename: "test.jsp", ContentType: "application/jsp", Content: []byte("<% out.println(\"Test Upload\"); %>"), TestType: "jsp_shell", Description: "JSP Web Shell", Dangerous: true},
		{Filename: "test.asp", ContentType: "application/asp", Content: []byte("<% Response.Write(\"Test Upload\") %>"), TestType: "asp_shell", Description: "ASP Web Shell", Dangerous: true},
		{Filename: "test.aspx", ContentType: "application/aspx", Content: []byte("<%@ Page Language=\"C#\" %><% Response.Write(\"Test Upload\"); %>"), TestType: "aspx_shell", Description: "ASPX Web Shell", Dangerous: true},

		// 配置文件
		{Filename: ".htaccess", ContentType: "application/octet-stream", Content: []byte("Options +ExecCGI\nAddHandler cgi-script .txt"), TestType: "htaccess", Description: "Apache .htaccess配置覆盖", Dangerous: true},
		{Filename: "web.config", ContentType: "application/xml", Content: []byte("<?xml version=\"1.0\"?><configuration></configuration>"), TestType: "webconfig", Description: "IIS web.config配置覆盖", Dangerous: true},

		// 脚本文件
		{Filename: "test.js", ContentType: "application/javascript", Content: []byte("alert('XSS')"), TestType: "js_file", Description: "JavaScript文件", Dangerous: false},
		{Filename: "test.html", ContentType: "text/html", Content: []byte("<script>alert('XSS')</script>"), TestType: "html_file", Description: "HTML文件(含XSS)", Dangerous: false},
		{Filename: "test.svg", ContentType: "image/svg+xml", Content: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" onload=\"alert('XSS')\">"), TestType: "svg_xss", Description: "SVG文件(含XSS)", Dangerous: false},

		// 正常文件
		{Filename: "test.jpg", ContentType: "image/jpeg", Content: []byte("JFIF"), TestType: "normal_jpg", Description: "正常JPEG图片", Dangerous: false},
		{Filename: "test.png", ContentType: "image/png", Content: []byte("PNG"), TestType: "normal_png", Description: "正常PNG图片", Dangerous: false},
		{Filename: "test.txt", ContentType: "text/plain", Content: []byte("Test content"), TestType: "normal_txt", Description: "正常文本文件", Dangerous: false},
	}
}
