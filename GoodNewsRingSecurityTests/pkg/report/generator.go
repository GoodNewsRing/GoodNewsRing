package report

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
)

// Reporter 报告生成器
type Reporter struct {
	outputDir string
	formats   []string
}

// NewReporter 创建报告生成器
func NewReporter(outputDir string, formats []string) *Reporter {
	return &Reporter{
		outputDir: outputDir,
		formats:   formats,
	}
}

// Generate 生成报告
func (r *Reporter) Generate(result *scanner.ScanResult) error {
	// 确保输出目录存在
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	for _, format := range r.formats {
		switch strings.ToLower(format) {
		case "html":
			if err := r.generateHTML(result); err != nil {
				return fmt.Errorf("生成 HTML 报告失败: %w", err)
			}
		case "markdown", "md":
			if err := r.generateMarkdown(result); err != nil {
				return fmt.Errorf("生成 Markdown 报告失败: %w", err)
			}
		case "json":
			if err := r.generateJSON(result); err != nil {
				return fmt.Errorf("生成 JSON 报告失败: %w", err)
			}
		case "csv":
			if err := r.generateCSV(result); err != nil {
				return fmt.Errorf("生成 CSV 报告失败: %w", err)
			}
		}
	}

	return nil
}

// generateHTML 生成 HTML 报告
func (r *Reporter) generateHTML(result *scanner.ScanResult) error {
	outputPath := filepath.Join(r.outputDir, "security-report.html")

	tmpl := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>GoodNewsRing 安全测试报告</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f7fa; color: #333; line-height: 1.6; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 40px; border-radius: 10px; margin-bottom: 30px; }
        .header h1 { font-size: 2.5em; margin-bottom: 10px; }
        .header .meta { opacity: 0.9; font-size: 1.1em; }
        .summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 20px; margin-bottom: 30px; }
        .card { background: white; padding: 25px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.08); }
        .card h3 { font-size: 0.9em; color: #666; margin-bottom: 10px; text-transform: uppercase; letter-spacing: 1px; }
        .card .value { font-size: 2.5em; font-weight: bold; }
        .card.critical .value { color: #dc2626; }
        .card.high .value { color: #ea580c; }
        .card.medium .value { color: #d97706; }
        .card.low .value { color: #65a30d; }
        .card.info .value { color: #0891b2; }
        .risk-score { text-align: center; padding: 40px; background: white; border-radius: 10px; margin-bottom: 30px; }
        .risk-score h2 { margin-bottom: 20px; color: #666; }
        .score { font-size: 4em; font-weight: bold; }
        .score.critical { color: #dc2626; }
        .score.high { color: #ea580c; }
        .score.medium { color: #d97706; }
        .score.low { color: #65a30d; }
        .vulnerabilities { background: white; border-radius: 10px; padding: 30px; box-shadow: 0 2px 10px rgba(0,0,0,0.08); }
        .vulnerabilities h2 { margin-bottom: 25px; padding-bottom: 15px; border-bottom: 2px solid #e5e7eb; }
        .vuln-item { border-left: 4px solid; padding: 20px; margin-bottom: 20px; background: #f9fafb; border-radius: 0 8px 8px 0; }
        .vuln-item.critical { border-color: #dc2626; }
        .vuln-item.high { border-color: #ea580c; }
        .vuln-item.medium { border-color: #d97706; }
        .vuln-item.low { border-color: #65a30d; }
        .vuln-item.info { border-color: #0891b2; }
        .vuln-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
        .vuln-title { font-size: 1.2em; font-weight: bold; color: #1f2937; }
        .severity-badge { padding: 5px 15px; border-radius: 20px; font-size: 0.8em; font-weight: bold; text-transform: uppercase; }
        .severity-badge.critical { background: #fee2e2; color: #dc2626; }
        .severity-badge.high { background: #ffedd5; color: #ea580c; }
        .severity-badge.medium { background: #fef3c7; color: #d97706; }
        .severity-badge.low { background: #ecfccb; color: #65a30d; }
        .severity-badge.info { background: #cffafe; color: #0891b2; }
        .vuln-meta { display: flex; gap: 20px; margin-bottom: 15px; font-size: 0.9em; color: #6b7280; }
        .vuln-meta span { display: flex; align-items: center; gap: 5px; }
        .vuln-description { margin-bottom: 15px; color: #4b5563; }
        .vuln-evidence { background: #1f2937; color: #e5e7eb; padding: 15px; border-radius: 6px; font-family: 'Courier New', monospace; font-size: 0.9em; overflow-x: auto; margin-bottom: 15px; }
        .vuln-remediation { background: #eff6ff; border-left: 4px solid #3b82f6; padding: 15px; border-radius: 0 6px 6px 0; }
        .vuln-remediation h4 { color: #1e40af; margin-bottom: 8px; }
        .tags { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 15px; }
        .tag { background: #e5e7eb; padding: 4px 10px; border-radius: 4px; font-size: 0.8em; color: #374151; }
        .footer { text-align: center; padding: 30px; color: #9ca3af; margin-top: 30px; }
        .stats-table { width: 100%; border-collapse: collapse; margin-top: 20px; }
        .stats-table th, .stats-table td { padding: 12px; text-align: left; border-bottom: 1px solid #e5e7eb; }
        .stats-table th { background: #f9fafb; font-weight: 600; color: #4b5563; }
        @media print {
            body { background: white; }
            .container { max-width: 100%; padding: 0; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔒 GoodNewsRing 安全测试报告</h1>
            <div class="meta">
                <p>目标: {{.Target}} | 扫描时间: {{.StartTime.Format "2006-01-02 15:04:05"}} | 总耗时: {{.Duration}}</p>
            </div>
        </div>

        <div class="summary">
            <div class="card critical">
                <h3>严重漏洞</h3>
                <div class="value">{{getVulnCount . "CRITICAL"}}</div>
            </div>
            <div class="card high">
                <h3>高危漏洞</h3>
                <div class="value">{{getVulnCount . "HIGH"}}</div>
            </div>
            <div class="card medium">
                <h3>中危漏洞</h3>
                <div class="value">{{getVulnCount . "MEDIUM"}}</div>
            </div>
            <div class="card low">
                <h3>低危漏洞</h3>
                <div class="value">{{getVulnCount . "LOW"}}</div>
            </div>
        </div>

        <div class="risk-score">
            <h2>风险评分</h2>
            <div class="score {{getRiskClass .}}">{{getRiskScore .}}</div>
            <p>风险等级: <strong>{{getRiskLevel .}}</strong></p>
        </div>

        <div class="vulnerabilities">
            <h2>🐛 发现的漏洞 (共 {{len .Vulnerabilities}} 个)</h2>
            {{range .Vulnerabilities}}
            <div class="vuln-item {{.Severity | lower}}">
                <div class="vuln-header">
                    <div class="vuln-title">{{.Name}}</div>
                    <span class="severity-badge {{.Severity | lower}}">{{.Severity}}</span>
                </div>
                <div class="vuln-meta">
                    <span>📍 {{.URL}}</span>
                    <span>📝 {{.Method}}</span>
                    <span>🔧 {{.Scanner}}</span>
                    {{if .CWE}}<span>⚠️ {{.CWE}}</span>{{end}}
                    {{if .CVSS}}<span>📊 CVSS: {{.CVSS}}</span>{{end}}
                </div>
                <div class="vuln-description">{{.Description}}</div>
                {{if .Evidence}}
                <div class="vuln-evidence">{{.Evidence}}</div>
                {{end}}
                <div class="vuln-remediation">
                    <h4>💡 修复建议</h4>
                    <p>{{.Remediation}}</p>
                </div>
                {{if .Tags}}
                <div class="tags">
                    {{range .Tags}}<span class="tag">{{.}}</span>{{end}}
                </div>
                {{end}}
            </div>
            {{end}}
        </div>

        <div class="footer">
            <p>由 GoodNewsRing Security Tests 生成 | {{.EndTime.Format "2006-01-02 15:04:05"}}</p>
        </div>
    </div>
</body>
</html>
`

	funcMap := template.FuncMap{
		"lower": strings.ToLower,
		"getRiskScore": func(r *scanner.ScanResult) int {
			return r.GetRiskScore()
		},
		"getRiskLevel": func(r *scanner.ScanResult) string {
			return r.GetRiskLevel()
		},
		"getRiskClass": func(r *scanner.ScanResult) string {
			score := r.GetRiskScore()
			switch {
			case score >= 80:
				return "critical"
			case score >= 60:
				return "high"
			case score >= 40:
				return "medium"
			default:
				return "low"
			}
		},
		"getVulnCount": func(r *scanner.ScanResult, severity string) int {
			switch severity {
			case "CRITICAL":
				return r.Statistics.VulnCount[scanner.SeverityCritical]
			case "HIGH":
				return r.Statistics.VulnCount[scanner.SeverityHigh]
			case "MEDIUM":
				return r.Statistics.VulnCount[scanner.SeverityMedium]
			case "LOW":
				return r.Statistics.VulnCount[scanner.SeverityLow]
			case "INFO":
				return r.Statistics.VulnCount[scanner.SeverityInfo]
			default:
				return 0
			}
		},
	}

	t := template.Must(template.New("report").Funcs(funcMap).Parse(tmpl))

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	return t.Execute(file, result)
}

// generateMarkdown 生成 Markdown 报告
func (r *Reporter) generateMarkdown(result *scanner.ScanResult) error {
	outputPath := filepath.Join(r.outputDir, "security-report.md")

	var sb strings.Builder

	sb.WriteString("# 🔒 GoodNewsRing 安全测试报告\n\n")
	sb.WriteString(fmt.Sprintf("**目标:** %s\n\n", result.Target))
	sb.WriteString(fmt.Sprintf("**扫描时间:** %s\n\n", result.StartTime.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**总耗时:** %s\n\n", result.Duration))
	sb.WriteString("---\n\n")

	// 概览
	sb.WriteString("## 📊 漏洞概览\n\n")
	sb.WriteString("| 严重程度 | 数量 |\n")
	sb.WriteString("|---------|------|\n")
	sb.WriteString(fmt.Sprintf("| 🔴 严重 | %d |\n", result.Statistics.VulnCount[scanner.SeverityCritical]))
	sb.WriteString(fmt.Sprintf("| 🟠 高危 | %d |\n", result.Statistics.VulnCount[scanner.SeverityHigh]))
	sb.WriteString(fmt.Sprintf("| 🟡 中危 | %d |\n", result.Statistics.VulnCount[scanner.SeverityMedium]))
	sb.WriteString(fmt.Sprintf("| 🟢 低危 | %d |\n", result.Statistics.VulnCount[scanner.SeverityLow]))
	sb.WriteString(fmt.Sprintf("| 🔵 信息 | %d |\n", result.Statistics.VulnCount[scanner.SeverityInfo]))
	sb.WriteString(fmt.Sprintf("| **总计** | **%d** |\n\n", result.GetTotalVulnerabilityCount()))

	// 风险评分
	sb.WriteString("## 🎯 风险评分\n\n")
	sb.WriteString(fmt.Sprintf("**风险评分:** %d/100\n\n", result.GetRiskScore()))
	sb.WriteString(fmt.Sprintf("**风险等级:** %s\n\n", result.GetRiskLevel()))
	sb.WriteString("---\n\n")

	// 漏洞详情
	sb.WriteString(fmt.Sprintf("## 🐛 漏洞详情 (共 %d 个)\n\n", len(result.Vulnerabilities)))

	for i, vuln := range result.Vulnerabilities {
		sb.WriteString(fmt.Sprintf("### %d. %s\n\n", i+1, vuln.Name))
		sb.WriteString(fmt.Sprintf("- **严重程度:** %s\n", vuln.Severity))
		sb.WriteString(fmt.Sprintf("- **类型:** %s\n", vuln.Type))
		sb.WriteString(fmt.Sprintf("- **URL:** %s\n", vuln.URL))
		sb.WriteString(fmt.Sprintf("- **方法:** %s\n", vuln.Method))
		sb.WriteString(fmt.Sprintf("- **扫描器:** %s\n", vuln.Scanner))
		if vuln.CWE != "" {
			sb.WriteString(fmt.Sprintf("- **CWE:** %s\n", vuln.CWE))
		}
		if vuln.CVSS > 0 {
			sb.WriteString(fmt.Sprintf("- **CVSS:** %.1f\n", vuln.CVSS))
		}
		sb.WriteString(fmt.Sprintf("\n**描述:**\n%s\n\n", vuln.Description))
		if vuln.Evidence != "" {
			sb.WriteString(fmt.Sprintf("**证据:**\n```\n%s\n```\n\n", vuln.Evidence))
		}
		sb.WriteString(fmt.Sprintf("**修复建议:**\n%s\n\n", vuln.Remediation))
		if len(vuln.Tags) > 0 {
			sb.WriteString(fmt.Sprintf("**标签:** %s\n\n", strings.Join(vuln.Tags, ", ")))
		}
		if len(vuln.References) > 0 {
			sb.WriteString("**参考链接:**\n")
			for _, ref := range vuln.References {
				sb.WriteString(fmt.Sprintf("- %s\n", ref))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("---\n\n")
	}

	// 页脚
	sb.WriteString("\n*由 GoodNewsRing Security Tests 生成*\n")

	return os.WriteFile(outputPath, []byte(sb.String()), 0644)
}

// generateJSON 生成 JSON 报告
func (r *Reporter) generateJSON(result *scanner.ScanResult) error {
	outputPath := filepath.Join(r.outputDir, "security-report.json")

	// 添加额外的元数据
	type ExtendedResult struct {
		*scanner.ScanResult
		GeneratedAt time.Time `json:"generated_at"`
		Version     string    `json:"version"`
	}

	extended := ExtendedResult{
		ScanResult:  result,
		GeneratedAt: time.Now(),
		Version:     "1.0.0",
	}

	data, err := json.MarshalIndent(extended, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, data, 0644)
}

// generateCSV 生成 CSV 报告
func (r *Reporter) generateCSV(result *scanner.ScanResult) error {
	outputPath := filepath.Join(r.outputDir, "security-report.csv")

	var lines []string

	// 表头
	headers := []string{"ID", "名称", "类型", "严重程度", "URL", "方法", "参数", "描述", "证据", "修复建议", "CWE", "CVSS", "扫描器", "时间戳"}
	lines = append(lines, strings.Join(headers, ","))

	// 数据行
	for _, vuln := range result.Vulnerabilities {
		row := []string{
			vuln.ID,
			escapeCSV(vuln.Name),
			string(vuln.Type),
			string(vuln.Severity),
			escapeCSV(vuln.URL),
			vuln.Method,
			escapeCSV(vuln.Parameter),
			escapeCSV(vuln.Description),
			escapeCSV(vuln.Evidence),
			escapeCSV(vuln.Remediation),
			vuln.CWE,
			fmt.Sprintf("%.1f", vuln.CVSS),
			vuln.Scanner,
			vuln.Timestamp.Format("2006-01-02 15:04:05"),
		}
		lines = append(lines, strings.Join(row, ","))
	}

	content := strings.Join(lines, "\n")
	return os.WriteFile(outputPath, []byte(content), 0644)
}

// escapeCSV 转义 CSV 字段
func escapeCSV(field string) string {
	if strings.Contains(field, ",") || strings.Contains(field, "\"") || strings.Contains(field, "\n") {
		field = strings.ReplaceAll(field, "\"", "\"\"")
		field = "\"" + field + "\""
	}
	return field
}
