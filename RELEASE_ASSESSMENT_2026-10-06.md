# GoodNewsRing 发布评估（2026-10-06）

结论：**当前版本不能公开发布。**

产品主路径在源码里是有的：GitHub 登录、产品与成员、指标、大屏、音频告警、通知渠道、GitHub 同步、API Token，以及 PullGoat 模拟器，都有对应实现。PushGoat 只有库代码，按仓库里的 Dockerfile 构建不起来。权限边界和默认部署配置仍然会把指标数据、账户凭证和内网请求暴露出去。2026-10-02 报告里的四项 P0 在今天的代码树上都还在。本次只做了源码核对，没有重复当时的动态复现。编译、单元测试或健康检查即使通过，也不能把这个版本说成可以上线。

本文件是新的评估，不替换 `docs/RELEASE_READINESS_2026-10-02.md`，也不改 `docs/release-audit-2026-10-02/` 里的证据。

## 用户能用到的功能

对照 `README.md` 的核心功能说明和当前路由、页面。下表说的是源码里有没有这条路径，不是线上域名已经可用。

| 能力 | 今天的源码 | 和 README 的关系 |
| --- | --- | --- |
| GitHub 登录 | 已实现。前端 `GoodNewsRingWebPage/src/pages/Login.tsx` 第 47–51 行跳到 GitHub 授权页；后端 `GoodNewsRingApiServer/internal/handlers/user_handler.go` 的 `GitHubCallback`（第 25–80 行）用 `code` 换用户并签发 JWT。路由在 `routes.go` 第 74 行，位于认证组外。另外有游客登录 `POST /api/auth/guest/login`（`routes.go` 第 80 行）。 | README 的登录说明对应真实代码。授权请求没有 `state`。成功后 JWT 放在 `/login?token=` 查询串里（`user_handler.go` 第 79 行）。真实 GitHub OAuth 本次没跑。 |
| 产品与成员 | 已实现。前端有 `/products`、创建、详情、编辑、`/products/:id/team`（`GoodNewsRingWebPage/src/App.tsx` 第 126–132 行）。后端有产品 CRUD，以及 `GET/POST /products/:id/members`、`DELETE /products/:id/members/:member_id`（`routes.go` 第 122–124 行），这三条带 `RequireProductAccess`。创建产品要求用户级凭证（`routes.go` 第 117 行）。 | README 的团队协作对应真实代码。成员邀请的邮件或第三方送达本次没测。 |
| 增长指标 | 已实现。指标创建、编辑、详情、上报和 GitHub 指标同步都有路由（`routes.go` 里 metrics 一段，同步在第 187 行 `POST /metrics/:metric_id/sync-github`）。HTTP 拉取在 `internal/services/http_pull_service.go` 的 `fetchDataFromAPI`。 | README 的指标管理对应真实代码。拉取目标没有地址限制，见下面的阻断项。 |
| 大屏 | 已实现，而且默认对匿名开放。页面路由 `/products/:id/dashboard` 没有包在 `ProtectedRoute` 里（`App.tsx` 第 130 行）。数据接口 `GET /api/products/:id/dashboard-metrics` 在公开组（`routes.go` 第 86 行），处理函数 `GetProductDashboardMetrics`（`metric_handler.go` 第 125–186 行）只检查产品是否存在，然后返回名称、描述、`github_repo` 和指标值。 | README 的实时监控有页面和接口。公开读取没有单独的分享开关。 |
| 音频告警 | 已实现。告警的创建、查询、更新、删除、开关和测试在 `routes.go` 第 193–199 行。内置音频 `GET /builtin-audios`，上传 `POST /upload-audio`（第 200、203 行）。上传目录是 `metric_alert_handler.go` 第 488 行的 `uploads/audios`。 | README 的音频提醒对应这些接口。浏览器里实际播放本次没测。 |
| 通知渠道 | 模型已实现。`internal/models/product_notification.go` 第 12–22 行定义企业微信、钉钉、飞书、Server酱、WebHook、邮件、Telegram、Slack、Discord、浏览器推送。产品通知页面在 `/products/:id/notifications`。后端有 `POST /notifications/test-config` 和 `POST /notifications/test-template`（`routes.go` 第 142–143 行）。 | README 把通知当作产品能力。五个渠道配置组件的测试按钮仍然请求不存在的 `POST /notifications/test`（见后文，可后修）。第三方是否真的送达，本次没测。 |
| GitHub 同步 | 已实现。手动同步见上。调度任务类型包含 `github_sync`（`internal/models/scheduled_task.go`）。GitHub Webhook 入口是公开的 `POST /api/webhooks/github/:token`（`routes.go` 第 89 行）。 | README 的自动同步对应这些代码。签名校验被跳过，见阻断项。 |
| API Token | 已实现。前端 `/api-tokens`。后端可创建用户级、产品级、指标级 Token（`routes.go` 第 105–111 行）。鉴权中间件接受 JWT、多级 Token，并回退到用户表上的旧 `api_token`（`internal/middleware/auth.go` 第 42–88 行）。 | README 的 API 接入对应这些代码。指标级 Token 仍能走到用户级操作，见 P0-01。 |
| PullGoat | 已实现一个可启动的服务。`GoodNewsRingHttpPullGoat/main.go` 有 `main`，`handlers/api.go` 提供 `GET /api/metrics/:id`、`GET /api/metrics`、`GET /api/health`。进程默认端口是 `62571`（`config/config.go`）。`deploy.sh` 第 741–743 行把容器端口映射到 `62571` 并设置 `PORT=62571`。 | README 写的是本机 `58308` 和 `https://pullgoat.goodnewsring.online`。公网地址本次没探测。镜像健康检查打的是 `8080`，和运行端口不一致，见阻断项。 |
| PushGoat | 推送逻辑在 `GoodNewsRingHttpPushGoat/internal/services/pusher.go` 和 `internal/handlers/`，`routes.go` 里有 `/api/health`。整个目录没有 `main`，Dockerfile 第 25 行却编译 `cmd/server/main.go`。 | README 把 PushGoat 写成可访问的靶场（本机 `58309`、线上域名）。按当前 Dockerfile，这个镜像构建不出来。线上域名本次没探测。 |

## 为什么不能公开发布

下面每一项都在今天的文件里核对过。前四项是 2026-10-02 报告的 P0，结论是**再次确认仍存在**。当时的动态复现（201 / 101 / 200）这次没有重放，所以这里的证据是当前源码路径，不是一份新的 HTTP 记录。

### 1. 指标级 Token 可以变成用户级凭证（P0-01，再次确认）

`AuthMiddleware` 在 Token 有效时把**持有者**放进上下文：`user_id` 来自 `token.User.ID`（`auth.go` 第 70–75 行）。它不看 `can_read` / `can_write` / `can_report`。

`POST /api/api-tokens/user`（`routes.go` 第 106 行）只挂了 `AuthMiddleware`，没有 `RequireUserToken`。`CreateUserToken`（`api_token_handler.go` 第 24–48 行）只要上下文里有 `user_id` 就创建用户级 Token 并返回 201。同组的 `GET /user`（`routes.go` 第 101 行）会序列化 `User`，而 `ApiToken` 字段带 `json:"api_token"`（`user.go` 第 15 行），旧的长期 Token 会跟着用户信息出去。

`scope.go` 的 `RequireUserToken` 只区分 JWT / `token_type == "user"`，同样不读权限位。创建用户 Token 的路由根本没调用它。

这会阻断公开发布：交给上报端的指标凭证可以给同一账户再签一张用户级凭证。范围授权不再成立。

### 2. WebSocket 只要求 Token 非空（P0-02，再次确认）

`websocket_handler.go` 第 17–20 行 `CheckOrigin` 固定返回 `true`。`HandleProductWebSocket` 第 148–160 行只拒绝空的 `token` 查询参数，下一行注释仍是 JWT 校验 TODO，`userID` 固定为 `1`。产品存在只用来决定 404（第 162–168 行）。路由 `GET /ws/products/:id` 在认证组外面（`routes.go` 第 237 行）。

这会阻断公开发布：知道产品数字 ID 的人可以用任意非空字符串订阅该产品的实时连接。产品存在检查不能代替读权限。

### 3. 大屏指标默认可以匿名读取（P0-03，再次确认）

公开路由见 `routes.go` 第 86 行。`GetProductDashboardMetrics` 不读登录态，也不读分享标志，直接返回产品和指标当前值（`metric_handler.go` 第 125–186 行）。前端大屏页同样没有登录包装（`App.tsx` 第 130 行）。

这会阻断公开发布：顺序 ID 就能枚举产品名称、描述、仓库和指标值。若要公开分享，需要用户显式打开、并能立刻关掉的开关。HTTP 和 WebSocket 要用同一套规则。

### 4. HTTP 指标拉取会访问调用方给出的任意 URL（P0-04，再次确认）

`fetchDataFromAPI`（`http_pull_service.go` 第 88–132 行）用 `http.NewRequest("GET", config.ApiUrl, nil)` 直接请求。客户端是默认的 `http.Client`，超时 30 秒，会跟随跳转。成功和失败路径都是不限制大小的 `io.ReadAll`。函数里没有协议、主机、解析后 IP 或跳转目标检查。

保存配置时，`processHttpApiMetricConfig`（`metric_service.go` 第 506–521 行）在模式不是 `push` 时直接 `return nil`，拉取地址不会在这里被拒绝。另有一个独立的 URL 检查接口，它没有包住这条实际请求。

这会阻断公开发布：能配置 HTTP 指标的人可以让服务端去请求回环地址、内网地址，或先跳进这些地址。本次没有对回环地址再打一次请求。

### 5. 默认部署脚本不能当作公开发布流程

`deploy.sh` 的 `deploy_remote`（约第 646–756 行）先 `docker pull` 前端的版本标签和 `:latest`，后端、PullGoat、PushGoat 只拉 `:latest`（第 659–669 行）。然后先 `docker stop` / `docker rm` 旧容器（第 671–694 行），再启动新容器。读到的这段没有健康检查失败后的回滚。

后端容器（第 700–721 行）使用 `:latest`，卷只有 `/app/data` 和 `/app/logs`。音频上传目录 `uploads/audios` 和大屏背景 `uploads/dashboard-backgrounds`（`product_dashboard_user_settings_handler.go` 第 250 行）不在这两个卷里。`routes.go` 第 19 行又把 `./uploads` 做成公开静态目录。换容器会丢掉已上传文件，留下的文件还可以被直接 URL 访问。

同一段 `docker run` 把 `JWT_SECRET` 写成仓库里的固定占位符（`deploy.sh` 第 711 行）。`config/config.go` 第 43 行在环境变量缺失时还会退回 `your-secret-key-here`。脚本同一处还写入了数据库口令和 GitHub 客户端机密（第 709、714 行附近）。这里不抄这些值。任何能读到仓库或部署脚本的人都能看到它们。

前端镜像构建（`deploy.sh` 第 191 行）没有传入 `VITE_API_BASE_URL`。`GoodNewsRingWebPage/Dockerfile` 第 17 行的默认值是 `http://localhost:58306`，并在 `npm run build` 时写进静态文件。远程启动前端时的 `-e VITE_API_BASE_URL=...`（`deploy.sh` 第 732 行）作用在已经构建完的 nginx 镜像上，改不了打包结果。按这套脚本发出去的页面会让浏览器去访问用户自己的 `localhost:58306`。

`cmd/server/main.go` 第 113–117 行用 `.env` 文件是否存在决定初始化模式。`deploy.sh` 这段只用 `-e` 注入配置，没有挂载 `.env`。缺这个文件就会进初始化，即使环境变量已经给了数据库和密钥。`setup_handler.go` 第 178–194 行把 `RemoteAddr` 是回环地址的请求当成本地请求，`canAccessSetup` 因此直接放行，不再看 `ALLOW_REMOTE_SETUP`。容器或反向代理若把对端显示成回环地址，初始化接口会开着。

`config/nginx-goodnewsring.conf` 第 71 行 `server_name` 是 `api.goodnewsring.online`，第 92–94 行却允许来源 `https://www.goodnewsring.com`，方法没有 `PATCH`，请求头没有 `X-API-Token`。这是配置审查，本次没有对线上 Nginx 发预检。

PushGoat：`GoodNewsRingHttpPushGoat/Dockerfile` 第 25 行编译 `cmd/server/main.go`，目录里没有 `cmd/`，也没有 `func main`。`deploy.sh` 第 47 行默认仍构建并部署它。PullGoat 镜像 `EXPOSE` 和健康检查是 `8080`（`GoodNewsRingHttpPullGoat/Dockerfile` 第 62–66 行），进程和部署映射是 `62571`。健康检查会打到没有服务的端口。

这些会阻断公开发布：用仓库里的默认发布路径，会带上已知占位密钥、先删掉旧容器、前端打到 localhost、声明要交付的 PushGoat 构建失败，并且初始化入口的判断和文件是否存在绑在一起。

### 6. 登录和 GitHub Webhook 还没有把凭证绑紧

`Login.tsx` 第 51 行的授权 URL 没有 `state`。回调 `GitHubCallback` 只要求 `code`（`user_handler.go` 第 26–30 行），成功后把 JWT 放进前端 URL（第 79 行）。浏览器历史、Referer 和访问日志都能带走这张令牌。

`github_webhook_handler.go` 第 60–65 行读了 `X-Hub-Signature-256`。头不为空时注释写明暂时跳过，并留着 `TODO: 实现webhook secret验证`。URL 里的 token 是另一层检查，它不能代替 HMAC。

这会阻断公开发布：登录回调可以被没有 `state` 的流程利用，Webhook 在有签名头时也不校验内容。

## 可以后做的改进

这些是真实缺口。它们单独还不构成上面那种“凭证升权或默认把数据公开”的问题，所以排在安全边界和默认可部署配置之后。首发文案如果承诺了这些能力，就要在承诺前补上，或者改掉文案。

- 渠道配置里的测试发送打错地址。`EmailConfig.tsx` 第 88 行、`SlackConfig.tsx` 第 50 行、`DiscordConfig.tsx` 第 58 行、`TelegramConfig.tsx` 第 58 行、`WebHookConfig.tsx` 第 101 行都 `POST /notifications/test`。后端没有这条路由，只有带 ID 的测试，以及 `test-config` / `test-template`。产品通知页已经在用后两个接口。这会让渠道表单上的测试按钮失败，不扩大 Token 权限。
- 游客模式前后不一致。`config.Config` 的字段注释写默认 false（`config.go` 第 26 行），`LoadConfig` 在环境变量缺失时默认 true（第 52 行），`database.go` 第 111 行会因此创建 Guest 用户。`GuestLogin`（`user_handler.go` 第 167–169 行）只看原始环境变量是不是 `true` 或 `1`。未设置环境变量时，库里会有 Guest 用户，登录接口仍返回禁止。需要收成一个开关。本次没有把它当成已经打开的匿名登录。
- 隐私文案超过现有功能。`zh-CN.json` 第 402、405 行写了删除账户和导出数据。后端用户处理里没有对应的删除账户或用户数据导出接口。条款页可以先改成目前真正提供的联系方式，或补上流程。
- 登录页仍是左右两列，品牌区 `padding: 48`（`Login.tsx` 第 76–88 行）。2026-10-02 在 390px 宽度量过裁切。这次没有再打开浏览器量按钮位置，所以不把当时的像素结论写成今天的新测量。
- 没有仓库内的 `.github/workflows` 业务门禁，也没有这次跑过的登录到通知送达的端到端记录。真实 MySQL 迁移、备份恢复、容量和第三方通知送达都还没作为发布证明。

## 2026-10-02 的四项 P0

| 标题 | 今天的结论 | 依据 |
| --- | --- | --- |
| P0-01 指标级 Token 可以取得用户级权限 | 再次确认，未修复 | `auth.go` 第 70–75 行、`routes.go` 第 106 行、`api_token_handler.go` 第 24–48 行、`user.go` 第 15 行。动态 201 本次没重放。 |
| P0-02 WebSocket 接受任意非空 Token | 再次确认，未修复 | `websocket_handler.go` 第 18 行和第 148–160 行，`routes.go` 第 237 行。动态 101 本次没重放。 |
| P0-03 产品大屏指标默认可匿名枚举读取 | 再次确认，未修复 | `routes.go` 第 86 行，`metric_handler.go` 第 125–186 行。动态 200 本次没重放。 |
| P0-04 HTTP 指标拉取允许访问本机地址及其跳转 | 再次确认，未修复 | `http_pull_service.go` 第 88–132 行，`metric_service.go` 第 518–521 行。回环请求本次没重放。 |

没有一项被标成已修复。也没有一项因为行号变化被标成过时：危险行为还在上述文件里。

## 这次实际做了什么

做了静态核对：阅读 `README.md`、`docs/RELEASE_READINESS_2026-10-02.md` 的 P0 一节、`App.tsx` 路由、`routes.go`、上面列出的处理函数、中间件、配置、两个 Goat 的目录和 Dockerfile、`deploy.sh` 的构建与 `deploy_remote`、`config/nginx-goodnewsring.conf` 的 CORS 段，以及五个通知组件里的测试请求。

没有运行，因此也不能记成通过：

- `go test`、`npm test`、前端或后端构建
- 启动 API 或 Vite（缺 MySQL、`.env` 或 OAuth 时起不来，只说明环境没备好，不单独构成产品缺陷，也不算发布通过）
- 真实 MySQL 迁移
- 真实 GitHub OAuth
- 任一第三方通知渠道的真实送达
- 完整 Docker 构建和 TLS 部署
- 对四个 P0 的动态重放
- 浏览器里的窄屏布局测量
- PullGoat / PushGoat 公网健康检查

在这些检查补上、并且 P0-01 到 P0-04 和默认部署问题关掉之前，版本保持为不能公开发布。
