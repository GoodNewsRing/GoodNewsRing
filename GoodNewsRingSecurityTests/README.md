# GoodNewsRing Security Tests

基于 Golang 的完整安全测试框架，用于对 GoodNewsRing 项目进行全面的安全扫描。

## 功能特性

- **SQL 注入检测** - 自动检测基于时间、错误、布尔盲注的 SQL 注入漏洞
- **XSS 跨站脚本检测** - 检测反射型、存储型、DOM 型 XSS 漏洞
- **越权访问检测** - 检测水平越权和垂直越权漏洞
- **API 安全扫描** - 自动发现所有 API 端点并进行安全测试
- **外部工具集成** - 集成 Nuclei、SQLMap 等外部工具
- **详细报告生成** - 生成 HTML/Markdown/JSON 格式的安全报告

## 目录结构

```
GoodNewsRingSecurityTests/
├── cmd/scanner/          # 扫描器主程序入口
├── pkg/
│   ├── scanner/          # 扫描引擎核心
│   ├── detector/         # 漏洞检测器
│   ├── exploit/          # 漏洞利用模块
│   ├── report/           # 报告生成器
│   ├── config/           # 配置管理
│   └── utils/            # 工具函数
├── testcases/            # 测试用例
│   ├── sqlinjection/     # SQL 注入测试用例
│   ├── xss/              # XSS 测试用例
│   ├── authz/            # 越权测试用例
│   └── api/              # API 安全测试
├── third_party/          # 第三方工具
│   ├── nuclei/           # Nuclei 配置
│   └── templates/        # 自定义 Nuclei 模板
├── scripts/              # 辅助脚本
└── docs/                 # 文档
```

## 快速开始

### 1. 安装依赖

```bash
cd GoodNewsRingSecurityTests
go mod init github.com/GoodNewsRing/GoodNewsRingSecurityTests
go mod tidy
```

### 2. 配置扫描目标

编辑 `config/target.yaml`:

```yaml
target:
  base_url: "http://localhost:58306"
  frontend_url: "http://localhost:58307"
auth:
  github_client_id: "your-client-id"
  github_client_secret: "your-client-secret"
```

### 3. 运行扫描

```bash
go run cmd/scanner/main.go -target http://localhost:58306 -all
```

## 扫描类型

| 扫描类型 | 说明 | 命令行参数 |
|---------|------|-----------|
| SQL 注入 | 检测 SQL 注入漏洞 | `-sql` |
| XSS | 检测跨站脚本漏洞 | `-xss` |
| 越权访问 | 检测越权漏洞 | `-authz` |
| API 安全 | API 端点安全测试 | `-api` |
| 全量扫描 | 执行所有扫描类型 | `-all` |

## 报告输出

扫描完成后，报告将生成在 `reports/` 目录下：

- `report.html` - HTML 格式可视化报告
- `report.md` - Markdown 格式报告
- `report.json` - JSON 格式（便于集成）

## 许可证

MIT License
