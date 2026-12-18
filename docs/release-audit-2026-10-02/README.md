# 2026-10-02 发布评估证据

主报告：[发布就绪评估](../RELEASE_READINESS_2026-10-02.md)。版本、命令结果和范围见 [audit-summary.json](audit-summary.json)。

| 文件 | 内容 |
| --- | --- |
| [api-tests.log](api-tests.log) | 修改任何临时测试文件之前执行的 API 完整测试输出 |
| [frontend-tests-excerpt.log](frontend-tests-excerpt.log) | 前端完整测试的失败详情与汇总；省略前面的通过项及重复输出 |
| [alertedit-retest-excerpt.log](alertedit-retest-excerpt.log) | 单独重跑 AlertEdit 的失败详情与汇总 |
| [frontend-lint.log](frontend-lint.log) | 缺少 ESLint 配置的错误 |
| [frontend-build.log](frontend-build.log) | 使用 Docker 默认 API 参数的构建输出 |
| [npm-audit-all.json](npm-audit-all.json) / [npm-audit-production.json](npm-audit-production.json) | 当次 npm audit 完整 JSON；数量是受影响包数，不是已验证可利用问题数 |
| [setup-runtime-results.json](setup-runtime-results.json) | 无 `.env`、仅环境变量配置时的隔离启动 HTTP 响应 |
| [security-probes.log](security-probes.log) | 内存数据库和本机模拟服务复现的安全/契约行为 |
| [github-key-probe.log](github-key-probe.log) | GitHub Token 加密解密成功、构造函数使用源码固定密钥的验证 |
| [browser-results.json](browser-results.json) | 桌面与窄视口的 DOM 测量；`stubbedAPI=true` |
| [login-desktop.png](login-desktop.png) / [login-mobile.png](login-mobile.png) | 实际构建产物在 1280×900 / 390×844 视口的截图 |
| [handlers-probe.go.txt](handlers-probe.go.txt) / [services-probe.go.txt](services-probe.go.txt) | 临时复现用例归档；未加入应用测试套件 |

安全日志中的 `PASS` 代表用例成功复现当前行为；它们不是以安全预期为断言的回归测试。修复后应改为断言危险行为被拒绝。

需要复查时，可在上述锁定提交的独立工作副本中，将两个 `.go.txt` 分别复制为 ApiServer 的 `internal/handlers/release_audit_probe_test.go` 和 `internal/services/release_audit_probe_test.go`，在 ApiServer 目录运行：

```sh
go test ./internal/handlers ./internal/services -run TestReleaseAudit -v -count=1
```

handlers 用例复用已有的 `setupTestDB` 内存 SQLite helper；services 用例仅请求它自己启动的本机测试服务。所有用户、Token 和产品均为虚构测试值，不含真实账户凭证。复查结束删除临时用例；不要把这些“观察到漏洞就通过”的断言直接当作修复后的安全门禁。

浏览器截图的 API 请求全部被替换为本地响应，访客模式关闭；未完成真实 GitHub 登录。截图能证明布局裁切，不能证明真实登录、接口或移动设备兼容性正常。
