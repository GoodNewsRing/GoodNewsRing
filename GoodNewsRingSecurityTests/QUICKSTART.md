# GoodNewsRing Security Tests

基于 Golang 的完整安全测试框架。

## 快速开始

### 1. 安装依赖

```bash
cd GoodNewsRingSecurityTests
go mod tidy
```

### 2. 运行扫描

```bash
# 扫描本地环境
go run cmd/scanner/main.go -target http://localhost:58306 -all

# 扫描特定类型漏洞
go run cmd/scanner/main.go -target http://localhost:58306 -sql -xss

# 带认证信息扫描
go run cmd/scanner/main.go -target http://localhost:58306 -jwt YOUR_JWT_TOKEN -all
```

### 3. 查看报告

扫描完成后，报告生成在 `reports/` 目录下：
- `security-report.html` - HTML 可视化报告
- `security-report.md` - Markdown 报告
- `security-report.json` - JSON 格式数据

## 命令行参数

```
-target     目标 URL (必需)
-config     配置文件路径
-threads    并发线程数 (默认: 10)
-timeout    请求超时时间/秒 (默认: 30)
-output     报告输出目录 (默认: reports)
-format     报告格式 (默认: html,markdown,json)

# 扫描类型
-all        执行所有扫描
-sql        SQL 注入扫描
-xss        XSS 扫描
-authz      越权访问扫描
-api        API 安全扫描
-nuclei     Nuclei 扫描

# 认证
-jwt        JWT Token
-api-key    API Key
-cookie     Cookie (name=value;name2=value2)
-header     自定义请求头 (Key:Value;Key2:Value2)
```

## 支持的漏洞检测

- SQL 注入 (错误型、布尔盲注、时间盲注)
- XSS (反射型、存储型、DOM 型)
- 越权访问 (水平越权、垂直越权、未授权访问)
- API 安全问题 (HTTP 方法、输入验证、CORS、JWT 等)
- 信息泄露
- 配置错误
- 缺少安全响应头
