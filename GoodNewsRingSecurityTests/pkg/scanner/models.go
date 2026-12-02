package scanner

import (
	"time"
)

// Severity 漏洞严重程度
type Severity string

const (
	SeverityCritical Severity = "CRITICAL"
	SeverityHigh     Severity = "HIGH"
	SeverityMedium   Severity = "MEDIUM"
	SeverityLow      Severity = "LOW"
	SeverityInfo     Severity = "INFO"
)

// VulnerabilityType 漏洞类型
type VulnerabilityType string

const (
	VulnTypeSQLInjection VulnerabilityType = "SQL_INJECTION"
	VulnTypeXSS          VulnerabilityType = "XSS"
	VulnTypeCSRF         VulnerabilityType = "CSRF"
	VulnTypeSSRF         VulnerabilityType = "SSRF"
	VulnTypeLFI          VulnerabilityType = "LFI"
	VulnTypeRFI          VulnerabilityType = "RFI"
	VulnTypeXXE          VulnerabilityType = "XXE"
	VulnTypeCommand      VulnerabilityType = "COMMAND_INJECTION"
	VulnTypeAuthz        VulnerabilityType = "AUTHORIZATION_BYPASS"
	VulnTypeAuthn        VulnerabilityType = "AUTHENTICATION_BYPASS"
	VulnTypeInfoLeak     VulnerabilityType = "INFORMATION_LEAKAGE"
	VulnTypeMisconfig    VulnerabilityType = "MISCONFIGURATION"
	VulnTypeWeakPass     VulnerabilityType = "WEAK_PASSWORD"
)

// Vulnerability 漏洞信息
type Vulnerability struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Type            VulnerabilityType   `json:"type"`
	Severity        Severity            `json:"severity"`
	Description     string              `json:"description"`
	URL             string              `json:"url"`
	Method          string              `json:"method"`
	Parameter       string              `json:"parameter"`
	Payload         string              `json:"payload"`
	Evidence        string              `json:"evidence"`
	Remediation     string              `json:"remediation"`
	Request         string              `json:"request,omitempty"`
	Response        string              `json:"response,omitempty"`
	Timestamp       time.Time           `json:"timestamp"`
	Scanner         string              `json:"scanner"`
	CWE             string              `json:"cwe,omitempty"`
	CVSS            float64             `json:"cvss,omitempty"`
	Tags            []string            `json:"tags,omitempty"`
	References      []string            `json:"references,omitempty"`
}

// ScanResult 扫描结果
type ScanResult struct {
	Target          string            `json:"target"`
	StartTime       time.Time         `json:"start_time"`
	EndTime         time.Time         `json:"end_time"`
	Duration        time.Duration     `json:"duration"`
	Vulnerabilities []Vulnerability   `json:"vulnerabilities"`
	Statistics      ScanStatistics    `json:"statistics"`
	Errors          []string          `json:"errors,omitempty"`
}

// ScanStatistics 扫描统计
type ScanStatistics struct {
	TotalRequests   int            `json:"total_requests"`
	TotalEndpoints  int            `json:"total_endpoints"`
	VulnCount       map[Severity]int `json:"vuln_count"`
	ScannerStats    map[string]ScannerStat `json:"scanner_stats"`
}

// ScannerStat 扫描器统计
type ScannerStat struct {
	Requests    int    `json:"requests"`
	VulnsFound  int    `json:"vulns_found"`
	Duration    time.Duration `json:"duration"`
}

// APITarget API 目标
type APITarget struct {
	Path        string            `json:"path"`
	Method      string            `json:"method"`
	Parameters  []Parameter       `json:"parameters"`
	Headers     map[string]string `json:"headers"`
	AuthRequired bool             `json:"auth_required"`
	Description string            `json:"description"`
}

// Parameter 请求参数
type Parameter struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // query, body, path, header
	DataType    string `json:"data_type"` // string, int, bool, etc.
	Required    bool   `json:"required"`
	DefaultValue string `json:"default_value,omitempty"`
}

// ScanOptions 扫描选项
type ScanOptions struct {
	TargetURL       string
	OutputDir       string
	Threads         int
	Timeout         time.Duration
	Category        string
	EnableSQL       bool
	EnableXSS       bool
	EnableAuthz     bool
	EnableAPI       bool
	EnableNuclei    bool
	EnableCSRF      bool
	EnableSSRF      bool
	EnableCmdInjection bool
	EnableFileUpload   bool
	EnableJWT          bool
	EnableRateLimit    bool
	Headers         map[string]string
	Cookies         map[string]string
	AuthToken       string
	APIToken        string
	DiscoveredEndpoints map[string]bool
	SkipTLSVerify   bool
	MaxDepth        int
	RateLimit       int
}

// Scanner 扫描器接口
type Scanner interface {
	Name() string
	Description() string
	Scan(target string, options *ScanOptions) ([]Vulnerability, error)
}

// NewVulnerability 创建新的漏洞实例
func NewVulnerability(vulnType VulnerabilityType, name string, severity Severity) *Vulnerability {
	return &Vulnerability{
		ID:        generateVulnID(),
		Type:      vulnType,
		Name:      name,
		Severity:  severity,
		Timestamp: time.Now(),
		Tags:      []string{},
		References: []string{},
	}
}

// generateVulnID 生成漏洞 ID
func generateVulnID() string {
	return "VULN-" + time.Now().Format("20060102-150405") + "-" + randomString(6)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		n := time.Now().UnixNano() + int64(i)
		result[i] = charset[n%int64(len(charset))]
	}
	return string(result)
}

// AddTag 添加标签
func (v *Vulnerability) AddTag(tag string) {
	for _, t := range v.Tags {
		if t == tag {
			return
		}
	}
	v.Tags = append(v.Tags, tag)
}

// AddReference 添加参考链接
func (v *Vulnerability) AddReference(ref string) {
	for _, r := range v.References {
		if r == ref {
			return
		}
	}
	v.References = append(v.References, ref)
}

// IsHighOrCritical 检查是否为高危或严重漏洞
func (v *Vulnerability) IsHighOrCritical() bool {
	return v.Severity == SeverityHigh || v.Severity == SeverityCritical
}

// GetSeverityScore 获取严重程度分数
func (s Severity) GetSeverityScore() int {
	switch s {
	case SeverityCritical:
		return 4
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 1
	default:
		return 0
	}
}

// String 返回字符串表示
func (s Severity) String() string {
	return string(s)
}

// NewScanResult 创建新的扫描结果
func NewScanResult(target string) *ScanResult {
	return &ScanResult{
		Target:          target,
		StartTime:       time.Now(),
		Vulnerabilities: []Vulnerability{},
		Statistics: ScanStatistics{
			VulnCount:    make(map[Severity]int),
			ScannerStats: make(map[string]ScannerStat),
		},
		Errors: []string{},
	}
}

// AddVulnerability 添加漏洞
func (r *ScanResult) AddVulnerability(v Vulnerability) {
	r.Vulnerabilities = append(r.Vulnerabilities, v)
	r.Statistics.VulnCount[v.Severity]++
}

// AddError 添加错误
func (r *ScanResult) AddError(err string) {
	r.Errors = append(r.Errors, err)
}

// Complete 完成扫描
func (r *ScanResult) Complete() {
	r.EndTime = time.Now()
	r.Duration = r.EndTime.Sub(r.StartTime)
}

// GetVulnerabilityCount 获取指定严重程度的漏洞数量
func (r *ScanResult) GetVulnerabilityCount(severity Severity) int {
	return r.Statistics.VulnCount[severity]
}

// GetTotalVulnerabilityCount 获取总漏洞数量
func (r *ScanResult) GetTotalVulnerabilityCount() int {
	total := 0
	for _, count := range r.Statistics.VulnCount {
		total += count
	}
	return total
}

// FilterBySeverity 按严重程度过滤漏洞
func (r *ScanResult) FilterBySeverity(severity Severity) []Vulnerability {
	var filtered []Vulnerability
	for _, v := range r.Vulnerabilities {
		if v.Severity == severity {
			filtered = append(filtered, v)
		}
	}
	return filtered
}

// FilterByType 按类型过滤漏洞
func (r *ScanResult) FilterByType(vulnType VulnerabilityType) []Vulnerability {
	var filtered []Vulnerability
	for _, v := range r.Vulnerabilities {
		if v.Type == vulnType {
			filtered = append(filtered, v)
		}
	}
	return filtered
}

// GetRiskScore 获取风险评分 (0-100)
func (r *ScanResult) GetRiskScore() int {
	score := 0
	for severity, count := range r.Statistics.VulnCount {
		score += severity.GetSeverityScore() * count * 10
	}
	if score > 100 {
		return 100
	}
	return score
}

// GetRiskLevel 获取风险等级
func (r *ScanResult) GetRiskLevel() string {
	score := r.GetRiskScore()
	switch {
	case score >= 80:
		return "极高"
	case score >= 60:
		return "高"
	case score >= 40:
		return "中"
	case score >= 20:
		return "低"
	default:
		return "极低"
	}
}
