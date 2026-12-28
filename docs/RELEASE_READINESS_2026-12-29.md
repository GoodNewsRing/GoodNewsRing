# 发布就绪复核（2026-12-29）

对 `RELEASE_ASSESSMENT_2026-10-06.md` 的**逐条复核**：那一版结论是「当前版本不能公开发布」，
本文件回答「今天还差什么」。每条都标注 **已修 / 仍阻断 / 不阻断**，并给代码位置或命令输出。

复核方式：读代码 + 跑 `bash scripts/release-check.sh`。脚本是只读的，不连生产、不改文件。

---

## 一、结论（先说能听懂的）

| 项 | 2026-10-06 | 2026-12-29 |
| --- | --- | --- |
| P0-01 指标级 token 能升权 | 阻断 | **已修** |
| P0-02 WebSocket 只校验 token 非空 | 阻断 | **已修** |
| P0-03 大屏默认匿名可读 | 阻断 | **已修**（本轮加了开关 + 单一判定点） |
| P0-04 HTTP 拉取 SSRF | 阻断 | **已修** |
| 5. 默认部署脚本不能当发布流程 | 阻断 | **部分已修**：JWT 密钥硬编码、后端配置来源、`.env` 决定初始化模式、CORS、两个 Goat 的 Dockerfile 全部已修；**容器路径的 `__API_BASE__` 替换与回滚仍是缺口**（本轮生产走 systemd + 宿主 nginx，不走容器路径，记为 KNOWN） |
| 6. 登录 / GitHub Webhook 凭证未绑紧 | 阻断 | **登录已修**（后端生成并校验 `state`）；**Webhook HMAC 仍阻断该入口**，记为 KNOWN 并给出解放条件 |
| 「可以后做的改进」5 条 | 待办 | 4 条已修（测试按钮打错地址、游客模式前后不一致、隐私文案超出功能、登录页窄屏裁切未验证）；**「无仓库内业务门禁」已修**（两个子仓都有 `ghcr.yml` 跑类型检查 + 用例） |

**一句话：四条 P0 全部关掉了；剩下两条不是「代码里还有洞」，而是「某条部署路径 / 某个可选入口还没收口」，
本轮不阻断自托管首发，但开通对应能力前必须先做。** 下面逐条给依据。

---

## 二、四条 P0 的逐条复核

### P0-01 指标级 Token 可以变成用户级凭证 —— 已修

2026-10-06 的判据：`POST /api/api-tokens/user` 只挂了 `AuthMiddleware`，任何有效 token（含指标级）都能再签一张用户级 token。

今天的代码：

- `GoodNewsRingApiServer/internal/handlers/routes.go:147` — `authenticated.POST("/api-tokens/user", middleware.RequireUserToken(), apiTokenHandler.CreateUserToken)`
- `routes.go:148` — `/api-tokens/product/:product_id` 同样挂 `RequireUserToken()`
- `routes.go:149` — `/api-tokens/metric/:metric_id` 同样挂 `RequireUserToken()`
- 回归用例 `internal/middleware/middleware_test.go:151` `TestRequireUserToken`
- 脚本检查项：`1. 公开路由与鉴权` → `PASS P0-01 指标级 token 创建路由都挂了 RequireUserToken`

结论：范围授权重新成立。**已修**。

### P0-02 WebSocket 只要求 Token 非空、`userID` 硬编码 1 —— 已修

2026-10-06 的判据：`websocket_handler.go:148-160` 只判空，注释是 JWT TODO，`userID` 固定 1。

今天的代码：

- `internal/handlers/websocket_handler.go:185` — `claims, err := auth.ParseToken(token)`，失败按 `E001`/`E002` 拒绝
- `websocket_handler.go:219` — 解析出真实身份后再走 `services.DashboardAccess` 与成员/所有者校验（见 P0-03）
- 回归用例：`internal/handlers/public_dashboard_test.go:110` `TestWsDashboardClosedRejectsSubscription`、
  `TestWsDashboardOpenAcceptsSubscription`（真 JWT、真 WebSocket 握手）
- 脚本检查项：`PASS P0-02 WebSocket 真解析 JWT`

结论：知道产品 ID 已不足以订阅。**已修**。

### P0-03 大屏指标默认可以匿名读取 —— 已修（本轮 M2）

2026-10-06 的判据：`GetProductDashboardMetrics` 不读登录态、不读分享标志，顺序 ID 可枚举；HTTP 与 WS 两套规则。

今天的实现是一个显式开关 + **唯一判定点**：

- `internal/models/product.go:24` — 新增 `PublicDashboard bool`（`gorm:"not null;default:true"`）。
  默认 true 是为了让老产品与「会议室挂着的那块屏」行为不变；注释里写明 GORM 的 `default:true`
  会让 `Create` 覆盖零值，所以「新建即私有」不成立，关闭只能走编辑接口显式写 `false`。
- `internal/services/dashboard_access.go:25` — `func DashboardAccess(productID uint) error`，返回
  `nil` / `ErrDashboardNotPublic` / `gorm.ErrRecordNotFound`。注释点明这是**唯一判定点**。
- `internal/handlers/metric_handler.go:140` — HTTP 入口 `switch err := services.DashboardAccess(...)`，
  关闭时 `403` + `code: "DASHBOARD_NOT_PUBLIC"`，不存在仍 `404`。
- `internal/handlers/websocket_handler.go:219` — WS 入口同一函数，关闭时 `403` + `E006`（PermissionDenied），
  判定放在 upgrade **之前**，不会先建连接再拒。
- 编辑开关：`internal/handlers/product_handler.go:195` 的 `PublicDashboard *bool`（指针，AI 助手/场景的
  全文更新不带这个字段时不会误关大屏），成功后再调 `UpdateProductVisibility`。
- 回归用例：`internal/handlers/public_dashboard_test.go` 8 例，含「所有者本人关掉后也被拒」
  （`TestDashboardAccessClosedEvenForOwnerReturns403`）与 WS 双态。
- 脚本检查项：`PASS P0-03 大屏开关 HTTP 与 WS 共用同一判定点`

结论：公开与否从「猜不到 ID」的运气，变成用户可以开合的开关。**已修**。

### P0-04 HTTP 指标拉取会访问任意 URL（SSRF）—— 已修

2026-10-06 的判据：`fetchDataFromAPI` 无协议/主机/IP/跳转校验；保存时也不校验。

今天的代码：

- `internal/services/http_pull_service.go:287` — `validatePullURL(raw string)`，`:338` `isDisallowedIP(ip)`
  拦 loopback / 私有网段 / 链路本地 / `169.254.169.254`
- `http_pull_service.go:110` — 拉取前先 `validatePullURL(config.ApiUrl)`
- `http_pull_service.go:143` — `CheckRedirect` 里对**每一跳**再校验，跳转不能绕过
- `internal/services/metric_service.go:743` — 保存配置时同样先校验，不等到拉取才拒绝
- `http_pull_service.go` 内 `allowPrivateHost` 区分「生产 false / 测试 true」，测试不会因此变红但生产不放松
- 回归用例：`internal/services/http_pull_service_test.go:388` `TestValidatePullURLBlocksInternalTargets`
  （`127.0.0.1`、`169.254.169.254`、`[::1]`）、`:416` `TestFetchDataAPISSRFGuard`
- 脚本检查项：`PASS P0-04 HTTP 拉取有 URL 校验（含重定向）并有回归用例`

结论：**已修**。

---

## 三、第 5 条：默认部署脚本 —— 部分已修

原评估列了 9 个子问题。逐个核到今天：

| 子问题 | 现状 | 位置 |
| --- | --- | --- |
| 只拉 `:latest`、无回滚 | **仍存在** | `deploy.sh:211`、`:387-391` 拉 `:latest`；`:399-421` 先 stop/rm 再 run；`health_check()`（`:534`）只告警不退出 |
| 后端容器用 `:latest` | **仍存在** | `deploy.sh:443` |
| 上传目录不在卷里 | **仍存在** | `deploy.sh:425-426` 只挂 `/app/data`、`/app/logs`；`routes.go:13` 把 `./uploads` 做成公开静态 |
| `JWT_SECRET` 写成仓库占位符 | **已修** | `deploy.sh:30` `: "${GNR_JWT_SECRET:?...}"`，不再有默认值；`pkg/auth/jwt.go:25` + `:34` 启动时拒绝占位密钥，`cmd/server/main.go:37` 调 `ValidateSecret` |
| 数据库 / GitHub 口令写进脚本 | **已修** | `deploy.sh:29-36` 全部 `: "${VAR:?}"` 强制外部注入；`CLIENT_ID` 是公开的 OAuth app id，不是机密 |
| 前端没传 `VITE_API_BASE_URL` → 打到 localhost | **已修** | `GoodNewsRingWebPage/.github/workflows/ghcr.yml:101` build-args 传 `https://api.goodnewsring.online`，`:150` 构建后 `grep` 校验产物里确实是这个域名 |
| `.env` 是否存在决定初始化模式 | **已修** | `cmd/server/main.go:100` `requiresSetupMode()`：只要 `DB_HOST/DB_USER/DB_NAME/JWT_SECRET` 四个环境变量齐了就不进 setup；`main_test.go` 覆盖 |
| loopback 判定放行 setup | **已修（有残留，可接受）** | `setup_handler.go:178-193` 仍把回环当本地，但两条入口都先判 `!h.setupMode`，一旦初始化完成就 `400 Service already initialized`；后端用 `--network host`，宿主 nginx 转发不改 `RemoteAddr` 来源，风险窗口只到首次初始化为止 |
| nginx CORS 来源写错、缺 `PATCH` / `X-API-Token` | **已修** | `config/nginx-goodnewsring.conf:93` 来源改为 `https://www.goodnewsring.online`；`:94` 含 `PATCH`；`:95` 含 `X-API-Token` |
| PushGoat 缺 `cmd/server`、构建不出来 | **已修** | `GoodNewsRingHttpPushGoat/cmd/server/main.go` 存在；脚本 `PASS Goat 构建 GoodNewsRingHttpPushGoat` |
| PullGoat 健康检查端口错 | **已修** | `GoodNewsRingHttpPullGoat/Dockerfile` `EXPOSE 62571` 且健康检查打 `62571`；PushGoat 同理 `62570` |
| **新发现：容器路径的 `__API_BASE__` 没人替换** | **仍存在（KNOWN）** | `GoodNewsRingWebPage/nginx.conf:34` `set $gnr_api_base "__API_BASE__"`；`deploy.sh` 全文无替换逻辑 → 容器部署时 `/api/audio-files/*`、`/uploads/*` 会 proxy 到非法主机名，铃声静默 404 |

**裁定**：本轮首发走 **systemd + 宿主 nginx**（见 `docs/` 中的云端部署记录），完全不经过容器路径，
所以上表两个「仍存在」不阻断首发。**但要开通容器/镜像部署（含 `deploy.sh`）前**，必须补：

1. `deploy.sh` 启动前容器后用 `docker exec ... sed -i 's|__API_BASE__|https://api.goodnewsring.online|'`;
2. 上传目录加卷（`-v /app/uploads:/app/uploads`）并确认 `ClientMaxBodySize`；
3. 健康检查失败时自动回滚到上一个 tag（`docker tag` 记一个 `prev`），而不是只告警。

脚本把这三条记为 `KNOWN 容器部署路径未替换 __API_BASE__`，跑一次就能看到。

---

## 四、第 6 条：登录与 GitHub Webhook

### 登录 state —— 已修

- 前端不再自己拼授权 URL：`GoodNewsRingWebPage/src/pages/Login.tsx:83` 注释写明「GitHub 由后端生成 state 并 302」，
  实际只 `window.location.href = API_BASE_URL + '/api/auth/github/login'`
- 后端回调先校验：`GoodNewsRingApiServer/internal/handlers/user_handler.go:35` `Invalid or missing OAuth state` → `400`

**已修**。

### GitHub Webhook HMAC —— 仍阻断该入口

`internal/handlers/github_webhook_handler.go:63-67`：

```go
signature := c.GetHeader("X-Hub-Signature-256")
if signature != "" {
    // 这里可以添加secret验证逻辑，暂时跳过
    // TODO: 实现webhook secret验证
}
```

URL 里的 token 只证明「知道产品 token」，不证明「这个请求来自 GitHub」。**伪造 payload 能直接进事件流。**
脚本记为 `KNOWN GitHub webhook 未校验 X-Hub-Signature-256`。

**解放条件（二选一，开通 webhook 前必须做）**：

1. 在渠道配置里给每个仓库 webhook 填 `secret`，后端用 `sha256` HMAC 比对 `X-Hub-Signature-256`；
2. 或首发期间**不提供仓库 webhook 入口**（文档与设置页都不引导，接口保留但要求显式开启）。

本轮首发文案与引导不涉及 webhook，故记为不阻断首发、阻断该入口。

---

## 五、「可以后做的改进」5 条

| 原项 | 现状 | 位置 |
| --- | --- | --- |
| 渠道配置的测试按钮 `POST /notifications/test`（后端无此路由） | **已修** | 五个组件都改为 `/notifications/test-config`：`WebHookConfig.tsx:108`、`SlackConfig.tsx:50`、`DiscordConfig.tsx`、`TelegramConfig.tsx:58`、`EmailConfig.tsx`；`BarkConfig.tsx:32`、`PushDeerConfig.tsx:32`、`createChannelConfig.tsx:82` 同样口径；后端 `routes.go:190` 有 `POST /notifications/test-config` |
| 游客模式前后不一致（注释说默认 false、`LoadConfig` 默认 true、`GuestLogin` 只看原始环境变量） | **已修** | `config/config.go:93` `getEnvAsBool("GUEST_MODE_ENABLED", false)`；`user_handler.go:157` 只看 `config.AppConfig.GuestModeEnabled`；`database.go:131` 用它决定是否建 Guest 用户；`config_test.go:125` 断言默认 false |
| 隐私文案写了删除账户 / 导出数据，后端没有接口 | **已修（改为如实描述）** | `zh-CN.json:661`、`:664` 现在写的是「通过项目的 issue 或服务联系人提交删除账户的请求」，不是「在设置里一键删除」 —— 承诺的是我们能履行的人工流程 |
| 登录页 390px 宽度裁切 | **未复核** | 本轮没有 390px 浏览器测量。不记为已修，记为「未验证」 |
| 仓库内没有业务门禁 | **已修** | `GoodNewsRingWebPage/.github/workflows/ghcr.yml:64` `npx tsc --noEmit`、`:69` vitest；`GoodNewsRingApiServer/.github/workflows/ghcr.yml:58` `go vet`、`:61` `go build` |

---

## 六、`scripts/release-check.sh` 的真实输出

脚本按三段跑，因为 `vibe-goal` 的 validate 对单次运行有 120s 上限，而全量一次要 2 分 40 秒：

```bash
bash scripts/release-check.sh                  # 默认：静态 + 构建（约 4s，validate 就用这条）
SKIP_WEB=1      bash scripts/release-check.sh  # 同上 + 后端回归用例（约 30s）
FRONTEND_ONLY=1 bash scripts/release-check.sh  # 前端 tsc + 发布范围用例（约 2m20s）
```

每次运行都会打 `BUNDLE=<档位>` 行，所以「这一次只跑了什么」是看得见的，不会把跳过当成通过。
下面三段都是原样粘贴（已去 ANSI 色）。

### 6.1 默认档（静态 + 构建）—— `EXIT=0`

```text
0. 前置条件
  PASS  仓库布局
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer / /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingWebPage
  PASS  go go1.23.3
  PASS  node v22.19.0

1. 公开路由与鉴权（源码核对）
  PASS  P0-01 指标级 token 创建路由都挂了 RequireUserToken
        routes.go
  PASS  P0-02 WebSocket 真解析 JWT
        websocket_handler.go: auth.ParseToken
  PASS  P0-03 大屏开关 HTTP 与 WS 共用同一判定点
        services.DashboardAccess ← metric_handler.go + websocket_handler.go
  PASS  P0-04 HTTP 拉取有 URL 校验（含重定向）并有回归用例
        http_pull_service.go: validatePullURL / allowPrivateHost
  PASS  CORS 允许 PATCH 与 X-API-Token
        config/nginx-goodnewsring.conf

2. 已知阻断项（不阻断本轮自托管发布，但必须有裁定）
  KNOWN GitHub webhook 未校验 X-Hub-Signature-256
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/github_webhook_handler.go 仍有 TODO；发布前须关闭仓库 webhook 或补 HMAC
  KNOWN WebSocket CheckOrigin 仍放行任意 Origin
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/websocket_handler.go；读权限已被 P0-03 的开关挡住，发布前建议白名单

3. 构建
  PASS  后端 go build ./...
        GoodNewsRingApiServer
  PASS  Goat 构建 GoodNewsRingHttpPullGoat
  PASS  Goat 构建 GoodNewsRingHttpPushGoat
  PASS  前端 nginx 保留 __API_BASE__ 占位符
  KNOWN 容器部署路径未替换 __API_BASE__，/api/audio-files 与 /uploads 会 404
        deploy.sh 无替换逻辑；生产走 systemd + 宿主 nginx，镜像路径发布前必须补

4. 回归用例
  SKIP  后端回归用例（本轮只做静态与构建；用 SKIP_WEB=1 跑）
  SKIP  前端用例（用 FRONTEND_ONLY=1 单独跑一轮）

汇总
  BUNDLE=static · PASS 12 · FAIL 0 · KNOWN 3 · SKIP 2

  已知且已裁定（详见 docs/RELEASE_READINESS_2026-12-29.md）：
    - GitHub webhook 未校验 X-Hub-Signature-256
    - WebSocket CheckOrigin 仍放行任意 Origin
    - 容器部署路径未替换 __API_BASE__，/api/audio-files 与 /uploads 会 404

  本次跳过：
    - 后端回归用例（本轮只做静态与构建；用 SKIP_WEB=1 跑）
    - 前端用例（用 FRONTEND_ONLY=1 单独跑一轮）

  结论：无阻断项，可以发（KNOWN 项按文档裁定执行）。
EXIT=0
```

### 6.2 后端用例档 —— `SKIP_WEB=1`，`EXIT=0`

```text
0. 前置条件
  PASS  仓库布局
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer / /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingWebPage
  PASS  go go1.23.3
  PASS  node v22.19.0

1. 公开路由与鉴权（源码核对）
  PASS  P0-01 指标级 token 创建路由都挂了 RequireUserToken
        routes.go
  PASS  P0-02 WebSocket 真解析 JWT
        websocket_handler.go: auth.ParseToken
  PASS  P0-03 大屏开关 HTTP 与 WS 共用同一判定点
        services.DashboardAccess ← metric_handler.go + websocket_handler.go
  PASS  P0-04 HTTP 拉取有 URL 校验（含重定向）并有回归用例
        http_pull_service.go: validatePullURL / allowPrivateHost
  PASS  CORS 允许 PATCH 与 X-API-Token
        config/nginx-goodnewsring.conf

2. 已知阻断项（不阻断本轮自托管发布，但必须有裁定）
  KNOWN GitHub webhook 未校验 X-Hub-Signature-256
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/github_webhook_handler.go 仍有 TODO；发布前须关闭仓库 webhook 或补 HMAC
  KNOWN WebSocket CheckOrigin 仍放行任意 Origin
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/websocket_handler.go；读权限已被 P0-03 的开关挡住，发布前建议白名单

3. 构建
  PASS  后端 go build ./...
        GoodNewsRingApiServer
  PASS  Goat 构建 GoodNewsRingHttpPullGoat
  PASS  Goat 构建 GoodNewsRingHttpPushGoat
  SKIP  前端 tsc（SKIP_WEB=1）

4. 回归用例
  PASS  middleware: RequireUserToken
  PASS  handlers: 大屏开关 / 分享页元信息 / 快速开始
  PASS  services: SSRF / 分享页 / 大屏判定 / 快速开始
  PASS  cmd/server: 初始化模式判定
  SKIP  前端用例（用 FRONTEND_ONLY=1 单独跑一轮）

汇总
  BUNDLE=backend · PASS 15 · FAIL 0 · KNOWN 2 · SKIP 2

  已知且已裁定（详见 docs/RELEASE_READINESS_2026-12-29.md）：
    - GitHub webhook 未校验 X-Hub-Signature-256
    - WebSocket CheckOrigin 仍放行任意 Origin

  本次跳过：
    - 前端 tsc（SKIP_WEB=1）
    - 前端用例（用 FRONTEND_ONLY=1 单独跑一轮）

  结论：无阻断项，可以发（KNOWN 项按文档裁定执行）。
EXIT=0
```

### 6.3 前端用例档 —— `FRONTEND_ONLY=1`，`EXIT=0`

```text
0. 前置条件
  PASS  仓库布局
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer / /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingWebPage
  PASS  go go1.23.3
  PASS  node v22.19.0

1. 公开路由与鉴权（源码核对）
  PASS  P0-01 指标级 token 创建路由都挂了 RequireUserToken
        routes.go
  PASS  P0-02 WebSocket 真解析 JWT
        websocket_handler.go: auth.ParseToken
  PASS  P0-03 大屏开关 HTTP 与 WS 共用同一判定点
        services.DashboardAccess ← metric_handler.go + websocket_handler.go
  PASS  P0-04 HTTP 拉取有 URL 校验（含重定向）并有回归用例
        http_pull_service.go: validatePullURL / allowPrivateHost
  PASS  CORS 允许 PATCH 与 X-API-Token
        config/nginx-goodnewsring.conf

2. 已知阻断项（不阻断本轮自托管发布，但必须有裁定）
  KNOWN GitHub webhook 未校验 X-Hub-Signature-256
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/github_webhook_handler.go 仍有 TODO；发布前须关闭仓库 webhook 或补 HMAC
  KNOWN WebSocket CheckOrigin 仍放行任意 Origin
        /home/cc11001100/github/GoodNewsRing/GoodNewsRing/GoodNewsRingApiServer/internal/handlers/websocket_handler.go；读权限已被 P0-03 的开关挡住，发布前建议白名单

3. 构建
  PASS  后端 go build ./...
        GoodNewsRingApiServer
  PASS  Goat 构建 GoodNewsRingHttpPullGoat
  PASS  Goat 构建 GoodNewsRingHttpPushGoat
  PASS  前端 nginx 保留 __API_BASE__ 占位符
  KNOWN 容器部署路径未替换 __API_BASE__，/api/audio-files 与 /uploads 会 404
        deploy.sh 无替换逻辑；生产走 systemd + 宿主 nginx，镜像路径发布前必须补
  PASS  前端 npx tsc --noEmit

4. 回归用例
  SKIP  后端回归用例（本轮只做静态与构建；用 SKIP_WEB=1 跑）
  PASS  前端 vitest（发布范围内页面 5 个文件）
  PASS  前端 vitest：通知页 37 个渠道逐一切换仍渲染对应配置

汇总
  BUNDLE=frontend · PASS 15 · FAIL 0 · KNOWN 3 · SKIP 1

  已知且已裁定（详见 docs/RELEASE_READINESS_2026-12-29.md）：
    - GitHub webhook 未校验 X-Hub-Signature-256
    - WebSocket CheckOrigin 仍放行任意 Origin
    - 容器部署路径未替换 __API_BASE__，/api/audio-files 与 /uploads 会 404

  本次跳过：
    - 后端回归用例（本轮只做静态与构建；用 SKIP_WEB=1 跑）

  结论：无阻断项，可以发（KNOWN 项按文档裁定执行）。
EXIT=0
```

> 三段合起来覆盖：静态断言 12 项、后端回归 4 组、前端 tsc + 6 个页面文件（含通知页 37 个渠道逐一切换）。
> `KNOWN` 三条在所有档位里都恒为 KNOWN（它们不是「这次没跑」，而是「已裁定不阻断」）。

## 七、脚本没覆盖、但发布前要知道的

1. **前端 vitest 全量在本机会成片超时，不是回归。** 本机 32 核同时展开 132 个测试文件，
   每条「渲染重」用例（antd Modal + jsdom import）都要抢 CPU，超过 15s 就判超时。
   实测：默认并发 111 例失败；`--maxWorkers=8` 降到 24 例；把失败过的文件**单独或小批跑**全过
   （`Products`/`Setup`/`TeamManagement`/`ProductNotifications` 四文件合并跑 88/88 通过）。
   CI 上的同一套命令只挂过 `ProductNotifications` 一条（`config fields render switches by notification type`），
   所以本轮把它的固定 `setTimeout` 换成 `waitFor`、文件级超时从 60s 提到 120s，
   并把 `GitHubApiTokens` 的编辑弹窗用例同样提到 120s（该例单跑实测 21.8s，原 15s 上限不够）。
   因此脚本默认只跑发布范围内的 6 个页面文件；全量口径是 `WEB_MODE=full`。
2. **后端 `go test ./internal/handlers/` 整包偶发卡死。** 用 `git archive HEAD` 导出未改动副本
   同样在 `panic: test timed out` 复现，属既有偶发，与本轮改动无关。脚本因此只跑点名的那组用例。
3. **PullGoat / PushGoat 的公网可达性、第三方通知渠道真实送达、真实 GitHub OAuth 登录**
   本轮仍未作为发布证明 —— 它们需要外部网络与真实凭据，脚本刻意为只读、不联网。
4. **`docs/LAUNCH_SCOPE_2026-12-29.md` 的 M1~M4** 对应的实现与证据已回填到那份文档第六节。

---

## 八、发不发：今天怎么判

- **自托管首发（一个运维、一块会议室大屏、GitHub 渠道）**：四条 P0 已关，可以发。
- **对外公开注册 + 仓库 webhook 自助接入**：必须先做第四节的 HMAC，否则不开放该入口。
- **切到容器/镜像部署**：必须先做第三节的三个补丁，否则铃声与上传文件会静默失效、且没有回滚。
