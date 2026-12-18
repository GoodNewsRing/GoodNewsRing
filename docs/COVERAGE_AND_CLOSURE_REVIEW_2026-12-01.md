# 单测覆盖与「不闭环」审查（2026-12-01）

本文记录本轮对 GoodNewsRing 全栈单元测试的补齐结果，以及对整个产品「哪些地方没闭环」的审查。
只陈述本次实际核对/复现过的内容；未动态验证的项标为「静态核对」。

## 一、单元测试覆盖

### 后端 GoodNewsRingApiServer

`go test ./... -coverprofile` 全绿。

- 默认（不含 MySQL 集成用例）：**语句覆盖 94.3%**
- 提供可达 MySQL（`GNR_TEST_MYSQL_*`）时：**94.8%**（多覆盖 `database.InitDB` 成功路径）

分模块（语句）：

| 包 | 覆盖率 | 说明 |
| --- | --- | --- |
| config / models / utils / pkg/github | 100% | |
| internal/middleware | 99.7% | 仅 `net.ParseCIDR` 硬编码合法 CIDR 的不可达分支未覆盖 |
| internal/websocket | 99.5% | gzip 写失败等不可注入分支 |
| internal/handlers | 97.5% | |
| internal/services | 93.2% | 事务 `Commit/Rollback` 失败等防御分支 |
| pkg/auth | 90.9% | 类型断言恒成功分支 |
| internal/database | 66.1%（带 MySQL）/ 27.4%（无 MySQL，InitDB 集成用例自动跳过） | `InitDB` 的 `log.Fatal` 连接失败分支需进程级验证 |
| cmd/* | 33%–67% | 只有 `main()`（进程入口、`os.Exit`/`ListenAndServe`）为 0% |

达不到 100% 的都是**结构上不可在进程内单测**的代码：

- `cmd/*` 的 `func main()`：进程入口，调用 `os.Exit` / 阻塞式 `r.Run`。
- `log.Fatal(...)` 分支：直接 `os.Exit`，同进程测试会杀掉测试二进制；成功路径已用真实 MySQL 覆盖。
- `io.ReadFull`/`rand.Read`/gzip writer 写失败、`tx.Commit` 失败等无法注入的失败分支。
- `recover()` 之后的 `after panic` 代码块、纯类型断言恒成功分支。

已达成的实质结论：**业务逻辑（handlers/services/websocket/models/middleware/utils/pkg）均已高覆盖，且无 0% 的导出函数**。

### 前端 GoodNewsRingWebPage

`npx vitest --run` 全量通过（116 个测试文件、1779 个用例）。覆盖率按 `vite.config.ts` 中 `coverage.include: src/**/{ts,tsx}` 统计（无并发进程时 `EXIT=0`）：

- 整体：**语句 98.31%、分支 91.92%、函数 98.21%、行 98.65%**
- 组件（FE-A，45 文件）：语句 98.9%、分支 96.0%、函数 98.7%、行 99.3%
- notifications / Theme* / hooks / contexts / services（FE-B，43 文件）：行 99.4%、分支 94.3%、函数 99.7%
- pages（FE-C，40 文件）：语句 97.2%、分支 86.5%、函数 96.7%、行 97.7%；全部页面语句覆盖 ≥90%（最低 TeamManagement/ProductDetail 94.4%）

未达 100% 的前端点主要是：jsdom 下走不到的防御分支（`typeof window === undefined`、ref 为空、antd 关闭回调不触发）、i18n fallback 的 else 臂、echarts 在 jsdom 的渲染差异。这些分支继续补齐需要改生产代码，未做。

### 覆盖率配置修正

原 `vite.config.ts` 未设 `coverage.include`，v8 只统计「被测试触达」的文件，导致未测文件被漏掉、覆盖率虚高（表面上 73%，实际仅 24%）。已改为显式 `include: src/**/*.{ts,tsx}`，排除测试/样式/入口装配（`main.tsx`/`App.tsx`）。

## 二、测试暴露并修复的真实缺陷

测试过程中发现、并已最小修复的生产缺陷（均带回归测试）：

| 位置 | 缺陷 | 修复 |
| --- | --- | --- |
| `middleware/scope.go` | **P0 越权**：`RequireMetricAccess` 对 `product` 级 Token 直接放行，可读写任意产品下任意指标 | 查库校验指标归属产品 |
| `handlers/routes.go` | **P0 升权**：`POST /api-tokens/{user,product,metric}` 只挂 `AuthMiddleware`，指标级 Token 可自签用户级 Token | 加 `RequireUserToken()` |
| `models/user.go` | `GET /api/user` 序列化 User 时把旧 `api_token` 一并返回 | 字段改 `json:"-"` |
| `handlers/websocket_handler.go` | **P0**：WS 只判 token 非空、`userID` 固定 1，任意非空串可订阅任意产品 | 解析 JWT 取真实 userID + 校验产品成员/owner |
| `handlers/webhook_handler.go` | 找不到 token 时返回 `nil, nil`，调用方解引用 nil panic | 返回 `errMetricNotFound`；token 用安全类型断言 |
| `handlers/admin_handler.go` | `BanUser` 对上下文做无保护 `.(models.User)`，缺失时 panic | 安全断言 + 401 |
| `services/http_pull_service.go` | **P0 SSRF**：拉取用户可控 URL，无协议/IP/跳转校验 | 加 `validatePullURL`（拒回环/私有/链路本地/云元数据，校验重定向） |
| `services/github_service.go` | `convertStatsToRepo` 只接受 `float64`，GitHub 的 issues/PR 是 `int`，恒为 0 | `statsInt` 兼容多整数类型 |
| `services/todo_for_ai_service.go` | 把数据库里**加密存储**的 Token 密文直接当 Bearer 发出去 | 调用前 `GetDecryptedToken` |
| `services/task_executor_service.go` | 游客数据重置按不存在的 `reporter_id` 删 MetricReport，静默失败 | 改 `user_id` |
| `services/scheduled_task_service.go` | `time.Now().Truncate(24h)` 按 UTC 切「今日」，东八区 8:00 前算昨天 | `startOfLocalDay` |
| `services/product_service.go` | `Order("created_at DESC")` 在 JOIN 后歧义，MySQL 报 1052 → 「我的产品」500 | `products.created_at` |
| `services/task_executor_service.go` | `config.AppConfig` 未 LoadConfig 时 nil 解引用 | 判空回退 |
| `handlers/{user,config}_handler.go` | 游客模式三处判定不一致（建库默认 true、登录/状态读原始 env 默认 false） | 统一以 `config.AppConfig` 为准 |
| `pages/Login.tsx` | 换 token effect 依赖每次新建的 searchParams，重复 navigate | 一次性 ref 守卫 |
| `hooks/useWebSocket.ts` | token 刷新会把用户手动断开的连接重新拉起；重连闭包用旧 token | 依赖修正 + `tokenRef` + force 重连 |
| `components/CurlImporter.tsx` | 解析 `curl -X POST 'https://…'` 把 `POST` 当 URL | 按 shell token 解析 |
| `components/ThemeEditor` | 自定义主题草稿缺 `id/name`，UI 无输入框，永远保存失败 | 默认合法 `id/name` |
| `components/notifications/WebHookConfig.tsx` | 校验规则挂在无 `name` 的表单项上从不执行，内网/非 HTTPS URL 直发后端 | 提交前显式校验 |
| 五个通知组件 | 测试发送打 `POST /notifications/test`（后端无此路由，实为 `/test-config`） | 改端点 |
| `pages/ProductMetrics.tsx` | 表格行 `onClick` 跳到详情，但状态列开关与操作列(编辑/提醒/删除)未 `stopPropagation`，点击后先被行跳转劫持 | 状态列、操作列加 `onCell` 阻止冒泡 |
| `pages/admin/ScheduledTaskManagement.tsx` | 行 `onClick` 未对操作列 `stopPropagation`，行内「日志/删除」按钮点击会先触发整行跳转 | 操作列加 `onCell` 阻止冒泡 |
| `pages/ApiTokens.tsx` | 权限开关嵌在「无 name 的外层 Form.Item + Switch 后跟文本」里，`valuePropName="checked"` 不生效，提交的 permissions 恒为 false | 拆成三个带 `name`+`label` 的独立 Form.Item |
| `pages/MetricAlerts.tsx` | 渲染里直接 `JSON.parse(trigger_condition)` 无 try/catch，一条脏数据使整个列表崩溃 | `safeTriggerDescription` 容错 |
| 两个 Goat（Pull/Push） | PushGoat 无 `main`→Dockerfile 构建失败；PullGoat `GetAllMetrics` 双写 body、`/web/metrics` 泄漏 `auth_token`、健康检查端口不一致、默认 `HOST=localhost` 容器内不可达；PushGoat `UpdateMetricRequest.Interval` 非指针导致局部更新 400 | 均已修复并可 `docker build` + 运行 |

## 三、仍未闭环（需要产品或运维决策，本次未改）

以下是静态核对确认仍存在、但改动影响面/需要真实环境验证，留作后续：

1. **GitHub OAuth 没有 `state`（CSRF）**。登录仍把 JWT 放在 `/login?token=...` 查询串里，浏览器历史/Referer/访问日志可能带走令牌。修复需前后端配合（下发+校验 state、改为短期一次性 code 换取），涉及登录主路径，建议单独一轮并端到端验证。
2. **`.env` 文件触发 setup 模式的设计**：`cmd/server` 以「是否存在 `.env`」决定初始化模式；deploy 用 `-e` 注入配置却不挂 `.env`，会误入 setup 模式；`setup_handler` 把回环 `RemoteAddr` 当本地请求放行，反代/容器下会暴露初始化入口。属部署安全，需运维改法（如改用显式 `SETUP_MODE` 环境变量）。
3. **deploy.sh 仍带占位密钥**（`JWT_SECRET=your-secret-key-here-change-in-production`）与硬编码 DB 口令/GitHub secret；先 `docker stop/rm` 再起、无健康检查回滚。属发布流程，未改。
4. **大屏接口 `GET /api/products/:id/dashboard-metrics` 默认匿名可读**（顺序 ID 可枚举产品名/仓库/指标值），前端大屏页也未登录包裹。若产品就是要「公开分享」，需要一个可开可关的分享开关；否则应移入认证组。属产品决策。
5. **Webhook HMAC 仍跳过**：`github_webhook_handler.go` 读到 `X-Hub-Signature-256` 但注释暂不校验。URL token 是另一层，不等于内容完整性。
6. **游客模式默认值**：`config.go` 未设置时默认 `true`（注释却写「默认 false」）。已统一三处判定口径，但「默认开还是关」仍是产品/安全取舍，未擅自翻转。
7. **隐私/条款已修正为如实描述**（删除账户/导出走 issue 或联系人，而非应用内自助）——后端仍没有应用内删除/导出接口；若要提供，需要新增接口。
8. 无仓库内 CI 门禁（无 `.github/workflows`），也未做登录→通知送达的端到端回归、真实 MySQL 迁移/备份/容量、第三方通知真实送达、完整 Docker TLS 部署。

## 四、验证方式

- 后端：`cd GoodNewsRingApiServer && go test ./... -count=1 -coverprofile=cover.out`（默认 94.3%）。
  带 MySQL：`GNR_TEST_MYSQL_HOST=127.0.0.1 GNR_TEST_MYSQL_PORT=<port> GNR_TEST_MYSQL_USER=root GNR_TEST_MYSQL_DB=gnr_it go test ./... -cover`（94.8%，额外覆盖 `database.InitDB`）。
- 前端：`cd GoodNewsRingWebPage && npx vitest --run --coverage`。
- Goat：`cd GoodNewsRingHttpPullGoat && go test ./...`、`cd GoodNewsRingHttpPushGoat && go test ./...`，二者均可 `docker build`。
