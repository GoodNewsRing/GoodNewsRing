# GoodNewsRing 发布就绪评估

评估日期：2026-10-02（Asia/Shanghai）。结论：**当前版本不满足公开发布标准，建议继续在隔离环境中内测。**

产品已有登录、产品与成员、指标采集、大屏、告警、通知及管理功能的实现。当前最主要的缺口是权限边界、可重复部署、关键流程验证和运维交付。本次已复现 4 类安全阻塞问题，并发现会导致业务不可用的默认部署配置；不能依据“能编译”“健康检查成功”或现有测试通过率判断可以上线。

本报告是发布评估，不是修复完成声明。业务代码未修改，临时验证用例已从子模块移除，只保留报告和证据。

## 1. 范围与证据边界

按主仓库锁定的版本检查，未使用各子模块远端最新版本代替待发布版本。

| 仓库 | 检查的提交 |
| --- | --- |
| GoodNewsRing | `81b7512eec1a6e2f86a26eae54953e5ef01bce91` |
| GoodNewsRingApiServer | `0584f9bac93e43c4ad275076dd1e41da85b96f5a` |
| GoodNewsRingWebPage | `c5cf76266c1d372ebd4cdc6a403a076d85436ecd` |
| GoodNewsRingHttpPullGoat | `5d3fb05946db7aa8b42ed9e7976a93f6fcc0d1bc` |
| GoodNewsRingHttpPushGoat | `319a658e99ed930b491cc69c4472e4a66e7b7075` |
| GoodNewsRingAgentSkills | `165b7426a9c6579214414d059597f29f6b7bc3ce` |

执行了代码和配置审查、Go 测试与构建、前端安装/测试/lint/构建、npm 依赖审计、隔离接口复现及 Chromium 页面检查。环境为 Go 1.26.5、Node 22.19.0、npm 10.9.3。

接口复现使用内存 SQLite、虚构用户和本机 HTTP 服务；未访问真实用户数据或向真实通知渠道发送消息。浏览器检查使用构建后的前端，并拦截替换所有远端 API 请求；因此能证明布局问题，不能证明真实登录和业务联调成功。

未验证：真实 MySQL 首次迁移及升级、真实 GitHub OAuth/Webhook 往返、第三方通知送达、完整 Docker 镜像部署、线上域名/TLS/CORS、容量、备份恢复和回滚。下文明确区分“动态复现”“静态确认”和“缺少验收证据”，不把本地问题直接等同于当前线上实例状态。

## 2. 实际检查结果

| 检查 | 结果 | 含义 |
| --- | --- | --- |
| ApiServer `go test ./...` | 通过 | 4 个包有测试；鉴权中间件和 `pkg/auth` 没有测试文件 |
| ApiServer `go build ./cmd/server`（输出到临时目录） | 通过 | 可生成服务程序，不代表配置和业务可运行 |
| PullGoat 测试及构建 | 通过 | 包中无测试文件，业务正确性未由测试证明 |
| PushGoat `go test ./...` | 通过 | 无测试文件；不验证 Docker 入口是否存在 |
| PushGoat `go build ./cmd/server` | **失败** | 缺少 `cmd/server`；Dockerfile 引用同一路径 |
| AgentSkills 测试及构建 | 通过 | 无测试文件，未做实际客户端联调 |
| GoodNewsRingSecurityTests `go test ./...` | **失败** | `TestVerifySignature_HS256` 报 `expected signature to be valid`，是扫描器自身测试失败 |
| 前端 `npm ci --ignore-scripts --offline` | 通过 | 按锁文件离线安装成功 |
| 前端 `npm test` | **401 通过 / 3 失败，共 404 项** | 2 项 i18n namespace 校验失败，1 项 AlertEdit 翻译属性测试超时 |
| 单独重跑 AlertEdit 测试文件 | **5 通过 / 1 失败** | 同一用例仍在 20 秒超时，不能简单归因为全套测试并发 |
| 前端 `npm run lint` | **失败** | ESLint 8.57.1 找不到配置文件 |
| 使用 Docker 默认 API 参数构建前端 | 构建通过，产物配置错误 | `VITE_API_BASE_URL=http://localhost:58306 npm run build`，产物包含本机 API 地址 |
| 浏览器登录页 | 桌面可显示；窄屏明显裁切 | 390×844 视口下登录按钮部分、语言按钮全部落在视口外 |
| 隔离安全复现 | 见下文 | 复现日志中的 `PASS` 表示成功观察到问题，**不表示安全检查通过** |

前端两项 namespace 失败都涉及 `eventList` 未被测试允许列表接受；应核对测试与现有 namespace 约定。AlertEdit 的超时还需定位测试等待或性能问题，不能由该结果直接断言生产告警功能失效。

依赖审计在本次评估中实际执行：全部依赖报告 32 个受影响包（2 critical、22 high、7 moderate、1 low）；`--omit=dev` 后为 9 个（6 high、3 moderate）。critical 属于 `vitest` 和 `@vitest/ui` 开发工具。生产依赖中的 high 包括 `axios`、`react-router-dom`、`react-router`、`@remix-run/router`、`lodash`、`form-data`。这不是“32 个可利用的线上漏洞”：需结合浏览器/Node 运行方式、实际调用和打包结果判断可达性，升级后回归，不建议直接强制跨主版本修复。

测试、构建及审计原始结果见 [证据目录](release-audit-2026-10-02/README.md)。

## 3. P0：对外开放前必须修复的安全边界

### P0-01：指标级 Token 可以取得用户级权限【动态复现】

**现象：**创建一个仅允许上报的指标 Token，权限为 `can_read=false / can_write=false / can_report=true`。用它请求 `POST /api/api-tokens/user`，返回 **201**，成功为持有者创建用户级 Token；请求 `GET /api/user` 返回 **200**，响应中还包含账户旧版 API Token。

**影响：**为了上报单个指标而交给客户端的凭证，可以被扩展为账户级凭证，失去按指标授权的意义。

**位置：**[鉴权中间件](../GoodNewsRingApiServer/internal/middleware/auth.go#L54)、[Token 管理路由](../GoodNewsRingApiServer/internal/handlers/routes.go#L104)、[CreateUserToken](../GoodNewsRingApiServer/internal/handlers/api_token_handler.go#L24)、[用户模型 ApiToken 字段](../GoodNewsRingApiServer/internal/models/user.go#L15)。中间件把 Token 所有者放入用户上下文，而相关管理接口没有继续约束凭证类型、权限和授权范围。

**修复与验收：**建立统一的操作权限与资源范围校验；限制账户管理、凭证创建/续期/读取；不允许子级凭证扩大权限；用户信息响应不包含长期凭证。覆盖只读、只上报、已撤销、已过期、跨产品、跨账户凭证的拒绝用例，同时保持合法上报可用。

### P0-02：WebSocket 接受任意非空 Token【动态复现】

**现象：**向存在的测试产品连接 `/ws/products/420?token=audit-invalid-jwt`，使用未受信任的 Origin，得到 **101**、`connection_ack` 和产品 `subscription_ack`。

**位置：**[WebSocket handler](../GoodNewsRingApiServer/internal/handlers/websocket_handler.go#L148) 只检查 token 非空，JWT 校验仍为 TODO，用户 ID 固定为 1；同文件第 18 行 `CheckOrigin` 无条件放行；[连接路由](../GoodNewsRingApiServer/internal/handlers/routes.go#L237) 位于认证组外。

**影响：**无需有效账户凭证即可建立产品订阅，产品存在性检查不能代替读取权限。

**修复与验收：**在升级连接前验证身份、封禁状态和产品权限；订阅消息也必须校验目标权限，限制允许的 Origin。错误/过期/撤销凭证及无权产品不能建立订阅；合法连接、断线重连和受控公开分享仍正常。

### P0-03：产品大屏指标默认可匿名枚举读取【动态复现】

**现象：**不携带任何凭证请求 `GET /api/products/420/dashboard-metrics`，返回 **200**，包含产品名称和测试指标值 `123`。

**位置：**[公开路由](../GoodNewsRingApiServer/internal/handlers/routes.go#L86)、[GetProductDashboardMetrics](../GoodNewsRingApiServer/internal/handlers/metric_handler.go#L125)。只检查产品存在，返回名称、描述、GitHub 仓库及指标数据，没有显式分享授权。

**影响：**如果产品存放营收、客户量或内部运营数据，顺序数字 ID 可被用来读取这些数据。大屏可以支持公开分享，但需要明确的用户选择和访问范围。

**修复与验收：**默认私有，公开访问通过显式启用、可撤销且限定范围的分享机制；HTTP 和 WebSocket 使用一致策略。未分享产品匿名不可读，撤销分享立即生效。

### P0-04：HTTP 指标拉取允许访问本机地址及其跳转【动态复现】

**现象：**使用两个本机测试 HTTP 服务，调用实际 `fetchDataFromAPI`，直接访问回环地址和经 302 跳转访问回环地址均读到测试值 `42`。未探测任何真实内部服务。

**位置：**[HTTP pull 请求实现](../GoodNewsRingApiServer/internal/services/http_pull_service.go#L88) 没有目的地址/解析后 IP/重定向检查，响应使用无大小上限的 `io.ReadAll`；[指标配置保存处理](../GoodNewsRingApiServer/internal/services/metric_service.go#L507) 对 pull 模式直接返回，没有强制安全 URL 校验。存在独立 URL 检测接口并不能保障实际请求路径。

**影响：**有权配置 HTTP 指标的用户可让服务端请求内部地址，构成 SSRF 风险；可访问的具体服务和数据取决于部署网络。

**修复与验收：**在实际发起连接的位置统一限制协议、端口和解析后的 IPv4/IPv6 地址；检查每次重定向并防止 DNS 重绑定；限制响应大小、超时和并发。公有目标正常工作，回环、私网、链路本地和跳转进入这些范围的请求被拒绝；确需内网采集时改为受控部署策略或专用采集器。

## 4. P1：公开发布前必须补齐的交付与功能问题

| 编号 | 问题与依据 | 完成标准 |
| --- | --- | --- |
| D-01 | **仅注入环境变量时 API 进入初始化模式。**[main.go:113](../GoodNewsRingApiServer/cmd/server/main.go#L113) 仅判断 `.env` 文件存在。Docker 运行层未复制它，[deploy.sh:700](../deploy.sh#L700) 通过 `-e` 配置且未挂载该文件。隔离启动复现 `/health=200`、setup mode=true、`/api/user=404`。 | 按有效配置判断能否启动；缺配置明确失败或进入显式初始化流程。就绪检查反映数据库、迁移和业务路由状态；纯环境变量部署通过验证。 |
| D-02 | **前端默认镜像写入 localhost API。**[Dockerfile:17](../GoodNewsRingWebPage/Dockerfile#L17) 的构建参数为 localhost，[deploy.sh:191](../deploy.sh#L191) 没有覆盖；复现构建的 JS 中该地址出现 21 次，外部用户会访问自己的电脑。 | 生产构建注入正确地址或采用同源代理；检查最终产物，在另一台机器上验证请求和登录回调。 |
| D-03 | **仓库 Nginx CORS 配置不匹配站点。**[配置第 92 行](../config/nginx-goodnewsring.conf#L92) 允许 `.com`，server_name 使用 `.online`；预检直接返回 204，允许列表还缺少 PATCH / X-API-Token。此项为配置审查，未测线上实例。 | 明确实际域名并统一代理与应用 CORS；通过真实浏览器验证预检、带凭证请求及使用中的方法/请求头。 |
| D-04 | **PushGoat 镜像构建入口缺失，Goat 健康检查端口错误。**[PushGoat Dockerfile:25](../GoodNewsRingHttpPushGoat/Dockerfile#L25) 引用不存在的 `cmd/server/main.go`；PullGoat 实际端口 62571、探针 8080，PushGoat 配置端口 62570、探针 8081。 | 修复入口或从本次版本和默认部署中明确移除该组件；统一端口并实际构建、启动所有声明交付的镜像，健康检查成功。 |
| D-05 | **用户上传文件没有对应持久卷。**[音频上传](../GoodNewsRingApiServer/internal/handlers/metric_alert_handler.go#L488) 写入 `uploads/audios`，[背景图上传](../GoodNewsRingApiServer/internal/handlers/product_dashboard_user_settings_handler.go#L250) 写入 `uploads/dashboard-backgrounds`；[部署挂载](../deploy.sh#L703) 仅覆盖 `/app/data`、`/app/logs`。 | 持久化实际上传目录或改为对象存储；上传后重建容器，文件仍能访问，且进入备份范围。 |
| D-06 | **指定发布版本最终仍运行 latest。**[deploy.sh:659](../deploy.sh#L659) 虽拉取前端版本标签，随后所有组件均运行 latest；先删除旧容器，没有健康门禁和自动恢复旧版本流程。 | 一份发布清单固定各组件标签/摘要及子模块提交；部署失败能恢复，数据库迁移兼容性有记录，完成一次回滚演练。 |
| F-01 | **五种通知配置组件的“测试发送”调用不存在的接口。**例如 [EmailConfig:98](../GoodNewsRingWebPage/src/components/notifications/EmailConfig.tsx#L98)，其他四种相同；调用 `/api/notifications/test`，实际后端只有 `/:id/test`、`/test-config`、`/test-template`。隔离路由请求返回 404。 | 统一请求地址和请求体契约，分别验证未保存配置测试、已保存通知测试及失败提示；不以路由存在代替真实送达验收。 |
| F-02 | **登录页窄屏布局裁切。**[Login.tsx:76](../GoodNewsRingWebPage/src/pages/Login.tsx#L76) 始终双列并各有 48px padding。在 390px 视口中，登录按钮右边界约 491px，语言按钮左边界约 423px。 | 至少在 360/390/768/1280px 宽度可看到并操作登录和语言入口；若首发明确只支持大屏，应在产品入口给出可用的移动访问体验。 |

布局证据：[390px 登录页截图](release-audit-2026-10-02/login-mobile.png)、[桌面截图](release-audit-2026-10-02/login-desktop.png)、[浏览器测量结果](release-audit-2026-10-02/browser-results.json)。这里验证的是窄视口布局，不是实机移动浏览器兼容性。

### 其他必须关闭的安全配置项

| 编号 | 静态确认或条件性风险 | 验收要求 |
| --- | --- | --- |
| S-01 | [config.go:43](../GoodNewsRingApiServer/config/config.go#L43) JWT 密钥有公开默认值；[deploy.sh:711](../deploy.sh#L711) 同样设置固定占位密钥。GitHub Token 的 AES 密钥也[固定在源码](../GoodNewsRingApiServer/internal/services/github_api_token_service.go#L27)。 | 生产启动拒绝默认/空密钥，安全注入独立随机密钥并支持轮换。GitHub Token 加密/解密本次已验证成功，问题是密钥管理，不是 AES 长度或功能错误。 |
| S-02 | [Login.tsx:48](../GoodNewsRingWebPage/src/pages/Login.tsx#L48) 发起 OAuth 未带 state，[回调处理](../GoodNewsRingApiServer/internal/handlers/user_handler.go#L25) 也未绑定/验证发起登录的会话；JWT 通过 URL query 跳回前端。 | 加入会话绑定、一次性、有时效的 state 校验，拒绝缺失/错误/重放状态；减少长期凭证暴露在 URL/日志中的机会，并完成真实 OAuth 验收。 |
| S-03 | [GitHub Webhook:61](../GoodNewsRingApiServer/internal/handlers/github_webhook_handler.go#L61) 读取签名后仍跳过验证。URL 中的产品 webhook token 有校验，不能称为完全无凭证接口。 | 验证原始请求体 HMAC，拒绝错误签名，对重复 delivery 做幂等处理；真实事件更新正确指标。 |
| S-04 | [初始化访问门禁](../GoodNewsRingApiServer/internal/handlers/setup_handler.go#L178) 信任 socket 的回环来源。模拟 `RemoteAddr=127.0.0.1`、外部 `X-Forwarded-For`、`ALLOW_REMOTE_SETUP=false` 仍被允许。 | 在 API 与反向代理同机直连、且处于初始化模式时，外部流量可能通过该门禁。Docker 转发下的实际 peer 地址需另验，不能假定等于回环。初始化应依赖显式启用和一次性凭证或运维命令，不能仅依赖代理到后端的来源地址。 |

另需明确生产游客策略：[config.go:52](../GoodNewsRingApiServer/config/config.go#L52) 默认启用游客，和字段“默认 false”的注释不一致。是否开放应由发布配置明确决定，并验收其资源隔离及限额。

## 5. 还缺的发布证明与产品交付

以下表示本次在仓库和已执行检查中没有找到足够证据，**不表示外部系统一定没有配置**。

| 缺口 | 发布前应提交的可检查结果 |
| --- | --- |
| 核心业务端到端验收 | 用真实测试环境完成：登录 → 创建产品/成员 → 创建指标 → Token 上报/HTTP 拉取/GitHub 事件 → 大屏更新 → 告警触发 → 至少一个首发支持的通知渠道送达并有记录。对其余声明支持的渠道分别验收。 |
| 异常与恢复 | Token 过期/撤销、无权限、重复事件、上游超时、通知失败重试、API 重启、WebSocket 重连有明确结果；仓库已有重试/调度实现，但本次未验证其生产故障行为。 |
| 数据库生命周期 | 空库安装成功；从当前用户版本升级成功；迁移失败不留下不可恢复状态。SQLite 单测不能代替 MySQL 验证。 |
| 持续集成门禁 | 本次未找到仓库内 `.github/workflows` 或 Playwright/Cypress 业务 E2E。补齐/提供等效 CI，阻止 lint、测试、构建、鉴权回归失败的提交发布，并修复安全扫描器自测。 |
| 可观测性和容量 | 记录 API 错误、拉取失败、通知积压/失败、WebSocket 异常和数据库状态；设置真实告警接收人；在计划首发负载下记录响应时间、错误率、资源消耗及限额。 |
| 备份、恢复、回滚 | 给出数据库及上传文件备份策略、可接受的数据丢失/恢复时间，并完成一次恢复和版本回滚演练；只说明“有备份”不够。 |
| 安装文档 | [README:170](../README.md#L170) 引用了缺失的 `deploy/host/README.md` 和脚本；API 缺少可直接使用的环境变量示例。按实际部署方式补齐空密钥示例、依赖、域名、初始化、迁移、升级和故障排查，让新环境按文档部署成功。 |
| 数据权利与文案一致性 | 服务条款/隐私页面已经存在，但[文案](../GoodNewsRingWebPage/src/i18n/locales/zh-CN.json#L376) 承诺账户删除、数据导出及敏感数据加密；未发现账户删除/用户数据导出 API 或对应产品流程。主题导出不等于用户数据导出。补齐功能或明确可执行的支持流程及处理范围，并校对实际存储保护措施；这不是法律合规认证。 |
| 首次使用与支持 | 让未参与开发的人从空账户完成第一条指标上报并看到喜报；验证空状态、错误提示、支持入口，以及所有声明支持的浏览器。 |

## 6. P2：首发范围内的体验与维护改进

- 前端主 JS 为 **3,235.52 kB，gzip 1,011.37 kB**，CSS 为 190.44 kB。建议按页面和图表功能拆分、延迟加载，再测首屏；该构建体积不能直接换算成真实页面加载时间。
- 桌面登录页英文协议链接之间缺少空格，法律页面仍显示“2024 年 1 月更新”；校对中英文文案和实际更新时间。
- 把可选采集器、通知渠道及 AgentSkills 的首发支持范围写清楚。尚不能交付的部分可明确移出版本，而不是让默认部署引用不可构建的组件。

## 7. 建议执行顺序与发布门槛

1. **先收紧安全边界。**完成 P0-01～04，关闭默认密钥、OAuth/Webhook、初始化入口问题，并补上对应拒绝用例。
2. **打通一份可重复部署的候选版本。**完成 D-01～06，锁定版本清单，修复 F-01/F-02 和失败的质量检查；在全新测试环境实际部署。
3. **完成核心流程和恢复验收。**保留请求/通知记录、浏览器结果、监控告警、备份恢复及回滚证据；修订安装文档和产品承诺。

受邀测试的最低条件是：已知权限/数据泄露问题关闭、测试数据和网络隔离、主流程可用、版本可恢复。公开发布还需完成以下门槛：

- [ ] P0 问题全部修复，鉴权/范围/撤销/分享回归通过。
- [ ] 首发范围内所有 P1 问题关闭；范围缩减明确体现在 UI、文档和部署清单。
- [ ] 前后端测试、lint、实际交付镜像构建及启动就绪检查通过。
- [ ] 依赖审计中与交付环境相关的问题已修复，剩余条目有可达性分析和处理记录。
- [ ] 全新安装、版本升级、业务核心流程和失败恢复均在接近生产的环境通过。
- [ ] 数据与上传文件备份可恢复，旧版本可回滚，监控告警有人响应。
- [ ] 新用户可按文档完成首用，支持入口和账户数据处理流程可执行。

目前这些门槛尚未满足。现阶段应优先修复和验证现有能力，再扩大公开可用范围。
