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
	TemplateID    string   `json:"template-id"`
	TemplatePath  string   `json:"template-path"`
	Info          NucleiInfo `json:"info"`
	Type          string   `json:"type"`
	Host          string   `json:"host"`
	Matched       string   `json:"matched-at"`
	IP            string   `json:"ip"`
	Timestamp     string   `json:"timestamp"`
	MatcherStatus bool     `json:"matcher-status"`
	ExtractedResults []string `json:"extracted-results,omitempty"`
}

// NucleiInfo Nuclei 模板信息
type NucleiInfo struct {
	Name           string               `json:"name"`
	Author         string               `json:"author"`
	Severity       string               `json:"severity"`
	Description    string               `json:"description"`
	Tags           []string             `json:"tags"`
	Reference      []string             `json:"reference,omitempty"`
	Classification NucleiClassification `json:"classification,omitempty"`
}

// NucleiClassification CWE/CVSS 分类
type NucleiClassification struct {
	CWEID     []string `json:"cwe-id,omitempty"`
	CVSSScore float64  `json:"cvss-score,omitempty"`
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
