package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/detector"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/report"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
)

const (
	version = "1.0.0"
	banner  = `
  ██████╗  ██████╗  ██████╗ ██████╗ ███╗   ██╗███████╗██╗   ██╗███████╗
 ██╔════╝ ██╔═══██╗██╔═══██╗██╔══██╗████╗  ██║██╔════╝██║   ██║██╔════╝
 ██║  ███╗██║   ██║██║   ██║██████╔╝██╔██╗ ██║█████╗  ██║   ██║███████╗
 ██║   ██║██║   ██║██║   ██║██╔══██╗██║╚██╗██║██╔══╝  ██║   ██║╚════██║
 ╚██████╔╝╚██████╔╝╚██████╔╝██║  ██║██║ ╚████║██║     ╚██████╔╝███████║
  ╚═════╝  ╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝      ╚═════╝ ╚══════╝

         ███████╗███████╗ ██████╗██╗   ██╗██████╗ ██╗████████╗██╗   ██╗
         ██╔════╝██╔════╝██╔════╝██║   ██║██╔══██╗██║╚══██╔══╝╚██╗ ██╔╝
         ███████╗█████╗  ██║     ██║   ██║██████╔╝██║   ██║    ╚████╔╝
         ╚════██║██╔══╝  ██║     ██║   ██║██╔══██╗██║   ██║     ╚██╔╝
         ███████║███████╗╚██████╗╚██████╔╝██║  ██║██║   ██║      ██║
         ╚══════╝╚══════╝ ╚═════╝ ╚═════╝ ╚═╝  ╚═╝╚═╝   ╚═╝      ╚═╝
                                                                         Security Scanner v%s
`
)

var (
	targetFlag     = flag.String("target", "", "目标 URL (必需)")
	configFlag     = flag.String("config", "", "配置文件路径")
	threadsFlag    = flag.Int("threads", 10, "并发线程数")
	timeoutFlag    = flag.Int("timeout", 30, "请求超时时间(秒)")
	outputDirFlag  = flag.String("output", "reports", "报告输出目录")
	formatFlag     = flag.String("format", "html,markdown,json", "报告格式: html,markdown,json,csv")

	// 扫描类型开关
	allFlag    = flag.Bool("all", false, "执行所有扫描类型")
	sqlFlag    = flag.Bool("sql", false, "启用 SQL 注入扫描")
	xssFlag    = flag.Bool("xss", false, "启用 XSS 扫描")
	authzFlag  = flag.Bool("authz", false, "启用越权访问扫描")
	apiFlag    = flag.Bool("api", false, "启用 API 安全扫描")
	nucleiFlag = flag.Bool("nuclei", false, "启用 Nuclei 扫描")

	// 新增的扫描类型开关
	csrfFlag       = flag.Bool("csrf", false, "启用 CSRF 保护扫描")
	ssrfFlag       = flag.Bool("ssrf", false, "启用 SSRF 漏洞扫描")
	cmdinjFlag     = flag.Bool("cmd", false, "启用命令注入扫描")
	uploadFlag     = flag.Bool("upload", false, "启用文件上传安全扫描")
	jwtScanFlag    = flag.Bool("jwt-scan", false, "启用 JWT 安全扫描")
	ratelimitFlag  = flag.Bool("rate-limit", false, "启用速率限制测试")

	// 认证信息
	jwtFlag            = flag.String("jwt", "", "JWT Token")
	apiKeyFlag         = flag.String("api-key", "", "API Key")
	cookieFlag         = flag.String("cookie", "", "Cookie (格式: name=value;name2=value2)")
	headerFlag         = flag.String("header", "", "自定义请求头 (格式: Key:Value;Key2:Value2)")

	// API 目录相关
	listEndpointsFlag = flag.Bool("list-endpoints", false, "列出所有 API 端点")
	discoverFlag      = flag.Bool("discover", false, "发现并测试所有可用端点")
	categoryFlag      = flag.String("category", "", "扫描特定类别: public, jwt, admin, all")
)

func main() {
	flag.Parse()

	// 打印 Banner
	fmt.Printf(color.CyanString(banner), version)
	fmt.Println()

	// 如果请求列出端点
	if *listEndpointsFlag {
		listAllEndpoints()
		return
	}

	// 验证必需参数
	if *targetFlag == "" {
		color.Red("[✗] 错误: 必须指定目标 URL (-target)")
		flag.Usage()
		os.Exit(1)
	}

	// 加载配置
	cfg := config.GetConfig()
	if *configFlag != "" {
		if err := cfg.LoadFromFile(*configFlag); err != nil {
			color.Yellow("[!] 警告: 加载配置文件失败: %v", err)
		}
	}

	// 设置目标
	cfg.SetTargetURL(*targetFlag)

	// 解析扫描类型
	scanOptions := buildScanOptions()

	color.Green("[✓] 目标: %s", *targetFlag)
	color.Green("[✓] 线程数: %d", *threadsFlag)
	color.Green("[✓] 超时: %d秒", *timeoutFlag)
	fmt.Println()

	// 如果请求发现端点
	if *discoverFlag {
		discoverAndScan(*targetFlag, scanOptions)
		return
	}

	// 执行扫描
	result := executeScan(*targetFlag, scanOptions)

	// 生成报告
	if err := generateReports(result); err != nil {
		color.Red("[✗] 生成报告失败: %v", err)
		os.Exit(1)
	}

	// 打印扫描结果摘要
	printSummary(result)
}

// buildScanOptions 构建扫描选项
func buildScanOptions() *scanner.ScanOptions {
	opts := &scanner.ScanOptions{
		TargetURL:          *targetFlag,
		OutputDir:          *outputDirFlag,
		Threads:            *threadsFlag,
		Timeout:            time.Duration(*timeoutFlag) * time.Second,
		Headers:            make(map[string]string),
		Cookies:            make(map[string]string),
		AuthToken:          *jwtFlag,
		APIToken:           *apiKeyFlag,
		EnableSQL:          *allFlag || *sqlFlag,
		EnableXSS:          *allFlag || *xssFlag,
		EnableAuthz:        *allFlag || *authzFlag,
		EnableAPI:          *allFlag || *apiFlag,
		EnableNuclei:       *allFlag || *nucleiFlag,
		EnableCSRF:         *allFlag || *csrfFlag,
		EnableSSRF:         *allFlag || *ssrfFlag,
		EnableCmdInjection: *allFlag || *cmdinjFlag,
		EnableFileUpload:   *allFlag || *uploadFlag,
		EnableJWT:          *allFlag || *jwtScanFlag,
		EnableRateLimit:    *allFlag || *ratelimitFlag,
	}

	// 解析 Cookie
	if *cookieFlag != "" {
		cookies := strings.Split(*cookieFlag, ";")
		for _, c := range cookies {
			parts := strings.SplitN(strings.TrimSpace(c), "=", 2)
			if len(parts) == 2 {
				opts.Cookies[parts[0]] = parts[1]
			}
		}
	}

	// 解析 Header
	if *headerFlag != "" {
		headers := strings.Split(*headerFlag, ";")
		for _, h := range headers {
			parts := strings.SplitN(strings.TrimSpace(h), ":", 2)
			if len(parts) == 2 {
				opts.Headers[parts[0]] = strings.TrimSpace(parts[1])
			}
		}
	}

	// 如果没有指定任何扫描类型，默认启用所有基础扫描器
	if !opts.EnableSQL && !opts.EnableXSS && !opts.EnableAuthz && !opts.EnableAPI &&
		!opts.EnableNuclei && !opts.EnableCSRF && !opts.EnableSSRF && !opts.EnableCmdInjection &&
		!opts.EnableFileUpload && !opts.EnableJWT && !opts.EnableRateLimit {
		opts.EnableSQL = true
		opts.EnableXSS = true
		opts.EnableAuthz = true
		opts.EnableAPI = true
	}

	return opts
}

// executeScan 执行扫描
func executeScan(target string, options *scanner.ScanOptions) *scanner.ScanResult {
	result := scanner.NewScanResult(target)

	// 确定要运行的扫描器
	scanners := []struct {
		name    string
		enabled bool
		scanner scanner.Scanner
	}{
		{"SQL 注入", options.EnableSQL, detector.NewSQLInjectionScanner()},
		{"XSS", options.EnableXSS, detector.NewXSSScanner()},
		{"越权访问", options.EnableAuthz, detector.NewAuthzScanner()},
		{"API 安全", options.EnableAPI, detector.NewAPIScanner()},
		{"CSRF 保护", options.EnableCSRF, detector.NewCSRFScanner()},
		{"SSRF 漏洞", options.EnableSSRF, detector.NewSSRFScanner()},
		{"命令注入", options.EnableCmdInjection, detector.NewCommandInjectionScanner()},
		{"文件上传", options.EnableFileUpload, detector.NewFileUploadScanner()},
		{"JWT 安全", options.EnableJWT, detector.NewJWTSecurityScanner()},
		{"速率限制", options.EnableRateLimit, detector.NewRateLimitScanner()},
	}

	for _, s := range scanners {
		if !s.enabled {
			continue
		}

		fmt.Printf(color.CyanString("[*] 正在执行 %s 扫描...\n"), s.name)

		// 创建进度条
		bar := progressbar.NewOptions(100,
			progressbar.OptionSetDescription(fmt.Sprintf("  %s", s.name)),
			progressbar.OptionSetWidth(30),
			progressbar.OptionShowCount(),
			progressbar.OptionSetTheme(progressbar.Theme{
				Saucer:        "█",
				SaucerHead:    "█",
				SaucerPadding: "░",
				BarStart:      "|",
				BarEnd:        "|",
			}),
		)

		// 模拟进度
		go func() {
			for i := 0; i < 100; i++ {
				bar.Add(1)
				time.Sleep(20 * time.Millisecond)
			}
		}()

		// 执行扫描
		start := time.Now()
		vulns, err := s.scanner.Scan(target, options)
	duration := time.Since(start)

		bar.Finish()

		if err != nil {
			color.Red("  [✗] %s 扫描失败: %v", s.name, err)
			result.AddError(fmt.Sprintf("%s: %v", s.name, err))
			continue
		}

		for _, vuln := range vulns {
			result.AddVulnerability(vuln)
		}

		// 更新统计
		stat := scanner.ScannerStat{
			Requests:   100,
			VulnsFound: len(vulns),
			Duration:   duration,
		}
		result.Statistics.ScannerStats[s.scanner.Name()] = stat

		if len(vulns) > 0 {
			color.Red("  [!] 发现 %d 个漏洞", len(vulns))
		} else {
			color.Green("  [✓] 未发现漏洞")
		}
		fmt.Println()
	}

	// Nuclei 扫描（单独处理，因为是外部工具）
	if options.EnableNuclei {
		fmt.Println(color.CyanString("[*] 正在执行 Nuclei 扫描..."))
		nucleiScanner := detector.NewNucleiScanner()
		vulns, err := nucleiScanner.Scan(target, options)
		if err != nil {
			color.Yellow("  [!] Nuclei 扫描警告: %v", err)
			result.AddError(fmt.Sprintf("Nuclei: %v", err))
		} else {
			for _, vuln := range vulns {
				result.AddVulnerability(vuln)
			}
			if len(vulns) > 0 {
				color.Red("  [!] Nuclei 发现 %d 个漏洞", len(vulns))
			} else {
				color.Green("  [✓] Nuclei 未发现漏洞")
			}
		}
		fmt.Println()
	}

	result.Complete()
	return result
}

// generateReports 生成报告
func generateReports(result *scanner.ScanResult) error {
	formats := strings.Split(*formatFlag, ",")
	reporter := report.NewReporter(*outputDirFlag, formats)

	color.Cyan("[*] 正在生成报告...")
	if err := reporter.Generate(result); err != nil {
		return err
	}

	// 列出生成的文件
	files, _ := os.ReadDir(*outputDirFlag)
	for _, file := range files {
		if !file.IsDir() && strings.HasPrefix(file.Name(), "security-report") {
			color.Green("  [✓] %s/%s", *outputDirFlag, file.Name())
		}
	}

	return nil
}

// printSummary 打印扫描摘要
func printSummary(result *scanner.ScanResult) {
	fmt.Println()
	fmt.Println(color.CyanString("╔════════════════════════════════════════════════════════╗"))
	fmt.Println(color.CyanString("║                    扫描结果摘要                         ║"))
	fmt.Println(color.CyanString("╚════════════════════════════════════════════════════════╝"))
	fmt.Println()

	// 漏洞统计
	critical := result.GetVulnerabilityCount(scanner.SeverityCritical)
	high := result.GetVulnerabilityCount(scanner.SeverityHigh)
	medium := result.GetVulnerabilityCount(scanner.SeverityMedium)
	low := result.GetVulnerabilityCount(scanner.SeverityLow)
	total := result.GetTotalVulnerabilityCount()

	if critical > 0 {
		color.Red("  🔴 严重漏洞: %d", critical)
	}
	if high > 0 {
		color.Red("  🟠 高危漏洞: %d", high)
	}
	if medium > 0 {
		color.Yellow("  🟡 中危漏洞: %d", medium)
	}
	if low > 0 {
		color.Green("  🟢 低危漏洞: %d", low)
	}
	if total == 0 {
		color.Green("  ✓ 未发现漏洞")
	}

	fmt.Println()
	fmt.Printf("  📊 总计: %d 个漏洞\n", total)
	fmt.Printf("  ⏱️ 扫描耗时: %s\n", result.Duration)
	fmt.Printf("  🎯 风险评分: %d/100 (%s)\n", result.GetRiskScore(), result.GetRiskLevel())
	fmt.Println()

	if total > 0 {
		color.Yellow("  [!] 请查看生成的报告了解详细信息")
	} else {
		color.Green("  [✓] 安全扫描完成，未发现明显漏洞")
	}
	fmt.Println()
}
// listAllEndpoints 列出所有 API 端点
func listAllEndpoints() {
	catalog := config.GetDefaultAPICatalog()

	fmt.Println(color.CyanString("╔══════════════════════════════════════════════════════════╗"))
	fmt.Println(color.CyanString("║              GoodNewsRing API 端点列表                    ║"))
	fmt.Println(color.CyanString("╚══════════════════════════════════════════════════════════╝"))
	fmt.Println()

	for _, category := range catalog.Categories {
		fmt.Printf(color.YellowString("\n【%s】\n"), category.Name)
		fmt.Println(strings.Repeat("-", 50))

		if len(category.Endpoints) > 0 {
			for _, endpoint := range category.Endpoints {
				fmt.Printf("  %-6s %s\n", endpoint.Method, endpoint.Path)
				fmt.Printf("         %s\n", endpoint.Description)
			}
		}

		for _, subcategory := range category.Subcategories {
			fmt.Printf("\n  > %s:\n", subcategory.Name)
			for _, endpoint := range subcategory.Endpoints {
				fmt.Printf("    %-6s %s\n", endpoint.Method, endpoint.Path)
			}
		}
	}

	fmt.Printf("\n总计: %d 个端点\n", len(catalog.GetAllEndpoints()))
}

// discoverAndScan 发现并扫描端点
func discoverAndScan(target string, options *scanner.ScanOptions) {
	fmt.Println(color.CyanString("[*] 正在发现 API 端点..."))

	discovery := scanner.NewAPIDiscovery(target)
	if options.AuthToken != "" {
		discovery.SetAuthToken(options.AuthToken)
	}

	result, err := discovery.DiscoverAllEndpoints()
	if err != nil {
		color.Red("[✗] 端点发现失败: %v", err)
		return
	}

	result.PrintSummary()

	// 继续执行扫描
	scanResult := executeScan(target, options)

	// 生成报告
	if err := generateReports(scanResult); err != nil {
		color.Red("[✗] 生成报告失败: %v", err)
		os.Exit(1)
	}

	// 打印扫描结果摘要
	printSummary(scanResult)
}
