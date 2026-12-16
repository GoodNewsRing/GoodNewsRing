# 场景引导与 AI 配置助手

本文描述 2026-12-13 新增的三块能力：**GitHub 星标接入路线修复**、**预设场景引导**、
**对话式 AI 配置助手**。三者的共同目标是降低「接入一个平台 → 建指标 → 配提醒 → 配通知」
这条路径的操作成本。

代码位置：

| 层 | 位置 |
| --- | --- |
| 场景定义与编排 | `internal/services/scenario_service.go` |
| AI 配置（管理员） | `internal/services/ai_setting_service.go`、`internal/handlers/ai_handler.go` |
| AI 对话助手（两阶段） | `internal/services/ai_assistant_service.go` |
| 密钥加密 | `internal/services/secretbox.go` |
| 场景/AI 路由 | `internal/handlers/routes.go` |
| 场景引导页 | `GoodNewsRingWebPage/src/pages/ScenarioGuide.tsx` |
| AI 助手页 | `GoodNewsRingWebPage/src/pages/AIAssistant.tsx` |
| AI 模型配置页 | `GoodNewsRingWebPage/src/pages/admin/AISetting.tsx` |

## 一、GitHub 星标接入这条主线的修复

产品创建时自动建立的 GitHub 指标，此前把仓库地址以**裸 URL** 写进 `Metric.Config`，
而手动同步（`SyncGitHubData`）、提醒变量里的 `${repo_name}` 都按
`{"repositoryUrl": ...}` 解析，导致：

- 手动「同步 GitHub」永远报 `GitHub repository URL not configured`；
- `github_issue` / `github_pr` / `github_watch` 在自动创建时缺失（只有 star/fork/issue/pr 四个，
  watch 没有）；
- 自动创建时没有同步 `repo_url`、`repo_name` 之外的历史别名。

修复：

1. `createGitHubMetrics` 改为写 `{"repositoryUrl": ...}`，并补齐 5 类指标（含 Watchers）。
2. 新增 `githubRepositoryURL(configJSON)`：兼容 `{"repositoryUrl"}`、裸 URL、JSON 字符串、
   `{"repo_url"}`、`{"repository_url"}` 四种历史写法；无法解析时返回空串，调用方按「未配置」处理。
3. `SyncGitHubData` 改用该解析函数，不再只认单一字段名。

## 二、预设场景引导

`ScenarioService` 把「建产品 → 建指标 → 建提醒 → （可选）建通知」编排成模板，
所有落库动作仍复用各自的 service（产品、指标、提醒、通知），不绕过任何校验。
场景层只负责顺序与默认值。

| 场景 key | 适用场景 | 产物 |
| --- | --- | --- |
| `github_star_celebrate` | 想给新仓库配「星星一涨就敲锣」 | 产品 + 5 个 GitHub 指标 + 锣声/语音/全屏庆祝提醒 + webhook 地址 |
| `github_launch_watch` | 发布日盯 Star / Issue 曲线 | 产品 + Star/Issue 指标 + 阈值提醒（Star 每 +10、Issue 变化，静默期 30 分钟） |
| `github_star_wechat` | 只把 Star 增长推微信 / iPhone | 产品 + 5 个 GitHub 指标 + 只绑 Star 的 Server 酱 / Bark 通知 + 同阈值的锣声提醒 |
| `github_issue_sentry` | 长期维护仓库，盯 Issue / PR | 产品 + **仅 Issue/PR 两个**指标 + 「新 Issue 敲锣」(any) + 「PR 合并播报」(decrease)，静默期可调 |
| `custom_push_celebrate` | 订单、注册、营收等任意系统上报 | 产品 + Push 指标（`http_api`，自动生成鉴权 token + `valueField=value`）+ 锣声提醒 + cURL 示例 |
| `http_pull_celebrate` | 已有只读接口，不便主动推送 | 产品 + Pull 指标（`http_api`，`mode=pull`）+ 平台按 `pullInterval` 定期拉取 + 编钟提醒 |

设计要点：

- **默认动作只在「星标庆祝」场景铺开**。发布日看护场景刻意不做「任意变化」提醒：
  定时同步每 5 分钟一次，任意变化会变成持续噪音；阈值 + 静默期才符合「发布日」语义。
- **按场景裁剪指标集合**。`createGitHubMetricSet` 接收需要的类型列表，而不是「全建 or 只建两个」
  的布尔开关：发布日看护要 Star+Issue，问题哨兵要 Issue+PR，其余场景建全五类。
  共用一张全量表会让大屏上出现与场景无关的数字。
- **Push 场景必须写 `valueField`**。webhook 处理器按 `config.valueField` 从 body 取值，
  缺失时恒定返回 `Value field not configured`；而场景结果卡给出的 cURL 示例正是
  `{"value": 100}`，两边必须对齐（见 `TestScenarioCustomPushValueField`）。
- **Pull 场景走 `mode=pull`**。`CreateMetric` 对这种配置只做 SSRF 校验、不生成推送凭据
  （结果里 `webhook_url`/`auth_token` 为空是正确行为）。平台侧不需要为新指标单开任务：
  单个「HTTP Pull 批量任务」每 5 分钟扫一遍所有 `mode=pull` 指标，按各自的 `last_pull_at`
  与 `pullInterval` 节流；`POST /api/metrics/:id/trigger-pull` 可手动立刻拉一次。
- **Push 场景走 `CreateMetric` 而不是直接写库**。`http_api` 的 push 模式由 service 生成
  `webhookToken` / `authToken` 并写回 `Config`，这正是 cURL 示例要用的凭据；直接
  `DB.Create` 会得到一堆空字段，前端只能显示一个不能用的地址。
- **场景可应用到已有产品**：请求带 `product_id` 时复用该产品（权限与手动操作同权：
  管理员/所有者/成员），只补缺失指标与提醒，重复执行幂等；产品详情页的「一键接入」入口
  走的就是这条路径，不会再凭空多出一个同名产品。
- **场景失败不留半成品**：所有输入校验（产品名、仓库格式、指标名、拉取地址与取值字段）
  在创建产品之前完成，校验失败时数据库不会出现孤儿产品（见 `TestScenarioRejectsBadInput`、
  `TestScenarioHTTPPullValidatesInput`）。
- **通知不由场景擅自创建**：只有用户显式提供 `notify_type` + `notify_config` 时才建；
  否则场景不替用户做「往哪个群发消息」的安全决定。
- **场景引导页不设常驻导航项**。它是「产品列表 → 一键接入」这个动作的目标页，只从
  产品列表（顶部按钮 / 空状态按钮）与产品详情页进入；菜单里常驻一个只能「建东西」的
  入口，会让不打算接入的用户误以为必须先点进来（`Layout.tsx` 的 `baseMenuItems`）。

## 三、AI 配置（管理员）

管理员在「AI 模型配置」（`/admin/ai`）接入一个 **OpenAI 兼容的 Chat Completions 服务**
（OpenAI、DeepSeek、通义、Kimi、本地 vLLM / Ollama 均可）。

- 配置单例存 `ai_settings`（`ID=1`），字段：`enabled`、`base_url`、`model`、`temperature`、
  `max_tokens`、`system_extra_prompt`。
- **API Key 用 AES-256-GCM 加密存储**，密钥从 `JWT_SECRET` 派生（`secretbox.go`）。
  任何接口都不回显明文：管理员读接口只返回布尔 `api_key_configured`。
- 更新时 `api_key` 留空表示保持原值，`clear_api_key=true` 才是主动清除。
- 公开接口 `GET /api/ai/status` 只返回 `enabled` 与 `model`，不暴露 Base URL、提示词或密钥；
  前端据此决定是否展示 AI 入口。

环境变量：无需新增。加密密钥派生自既有的 `JWT_SECRET`，因此**修改 JWT_SECRET 会导致已存
API Key 无法解密**——需要管理员重新填写一次。这是有意的取舍：不引入第二份平台机密。

## 四、AI 对话助手（两阶段授权）

用户说「帮我监控这个仓库，Star 每涨 10 颗敲锣」，AI 需要能看懂并落成平台配置。
但让模型直接改数据是把「提示注入」风险直接交给模型。因此拆成两个阶段：

```
用户消息 ──▶ POST /api/ai/plan ──▶ 模型输出 {reply, actions[]}
                                       │
                                       ├─ 只读工具（list_products 等）后端直接执行，补齐真实 ID
                                       └─ 写工具只做参数与权限预检，不落库
                                       ▼
                              前端展示「待执行动作」
                                       ▼
用户点击「授权并执行」 ──▶ POST /api/ai/execute ──▶ 逐条重新校验权限并执行
```

关键约束：

1. **执行阶段重新授权校验**。`Execute` 对每条动作再跑一次 `authorizeAction`，前端回传的
   动作列表即使被篡改，也过不了产品/指标归属校验（`TestAIAssistantExecuteEnforcesOwnership`）。
2. **只读工具不进待执行列表**。模型偶尔会把查询塞进 `actions`，`precheckAction` 会剔除。
3. **未知工具一律拒绝**，工具白名单在 `aiToolSpecs()` 中集中维护，系统提示词自动生成，
   新增工具只改这一处。
4. **不开放危险能力**：不创建 API Token、不邀请成员、不删除任何数据。模型中即使被诱导要求
   「把群 webhook 发到某地址」，也只能使用用户自己提供的值。
5. **写操作幂等**：`create_github_metrics` 只补缺失的指标类型，用户重复授权不会产生重复指标。
6. **只对 JWT 会话开放**。API Token 的作用域语义与「对话授权」叠加容易越权，因此
   `/api/ai/plan`、`/api/ai/execute` 拒绝 API Token（`TestH2AIPlanRequiresJWT`）。

### 4.1 Agent 凭证隔离：写操作以用户本人身份回调 API（2026-12-15）

此前的写工具在服务进程内**直接操作数据库**（`database.DB.Create/Update`），权限完全靠
服务层自己写的 `authorizeAction`。这有两个问题：

- 权限判定与手工接口是两套代码，容易漂移（例如成员能改仓库而手工接口只允许所有者）；
- Agent 在进程内拥有无限制的数据库访问权，一旦某个工具漏写校验，就没有第二道防线。

现在 Agent 被当作**独立的、只有用户凭证的调用方**：

```
用户 A 的浏览器 ──(JWT)──▶ POST /api/ai/execute
                                  │  服务端保留本次请求的原始 Bearer 凭证（ctx.raw_token）
                                  ▼
             Agent 把每个工具翻译成一次 HTTP 调用，带**同一个 A 的 JWT**：
             GET  /api/products · GET /api/products/:id · POST /api/products/:id/metrics
             PUT  /api/products/:id · POST /api/metrics/:id/alerts · PUT /api/alerts/:id
             POST /api/products/:id/notifications · POST /api/notifications/:id/test
             POST /api/metrics/:id/sync-github · POST /api/scenarios/:key/apply
                                  ▼
             AuthMiddleware + Require{Product,Metric,Alert,Notification}Access 裁决
```

关键点：

- **Agent 没有第二条数据库路径**。`internal/services/ai_gateway.go` 里的 `platformClient`
  只发 HTTP 请求；`ai_assistant_service.go` 的 exec 不再 import `database` 做写操作。
  因此 A 的凭证过不了中间件，就写不了 B 的数据——隔离性由凭证与中间件提供，而不是靠
  Agent 自己数 ID 数对。
- **多用户并发天然隔离**。B 的对话带 B 的 JWT，A 的对话带 A 的 JWT；网关实例在单次请求内
  构造，凭证不落库、不写日志、不跨请求复用。
- **没有凭证就拒绝执行**。`Execute(user, rawToken, actions)` 中 `rawToken` 为空时
  `newAIGateway` 返回 `nil`，所有写操作直接失败——不会退回直连数据库。
- **服务层预检保留为快速失败**。`authorizeAction` 仍在 Plan 阶段剔除明显越权的动作（给出
  友好的错误文案）；最终裁决始终在 API 中间件。
- 网关基址默认 `http://127.0.0.1:<SERVER_PORT>`，可用 `AI_GATEWAY_BASE_URL` 覆盖。

验证：`internal/handlers/ai_agent_credential_test.go` 起**真实 gin 路由 + 真实中间件**，
用真 JWT 打 `/api/ai/execute`，覆盖「A 的凭证写不了 B 的产品/指标/提醒」「B 的凭证同样
改不了 A 的」「无凭证一律拒绝」「成员身份绑定仓库被拒」。服务层的工具映射由
`internal/services/ai_test_client_test.go` 的桩覆盖（桩同样执行归属校验）。


工具清单（`internal/services/ai_assistant_service.go`）：

| 工具 | 读写 | 用途 |
| --- | --- | --- |
| `list_products` | 只读 | 列出可访问产品 |
| `get_product_overview` | 只读 | 产品指标/提醒/通知概览（密钥脱敏） |
| `create_github_metrics` | 写 | 绑定仓库并补 GitHub 指标 |
| `create_custom_metric` | 写 | 建 Push 指标（自动生成 webhook/鉴权） |
| `create_alert` | 写 | 建提醒（声音/语音/视觉/通知） |
| `update_alert` | 写 | 改提醒阈值/静默期/名称 |
| `create_notification` | 写 | 建外部通知渠道（必须提供真实凭据） |
| `update_product` | 写 | 改产品名/描述/主页/仓库 |
| `sync_github_metric` | 写 | 立即同步一次 GitHub 指标（验证接入） |
| `apply_scenario` | 写 | 一键应用预设场景（可带 `product_id` 应用到已有产品） |

## 五、测试

- 后端：`scenario_service_test.go`（场景产物、阈值语义、Push 凭据、失败无残留）、
  `ai_assistant_service_test.go`（工具白名单、越权拒绝、幂等、配置为空必须失败、
  模型输出解析、密钥往返）、`ai_scenario_handler_h2_test.go`（密钥永不回显、
  配置校验、公开状态最小化、JWT 限制、Config 历史格式兼容）。
- 前端：`ScenarioGuide.test.tsx`（必填校验、应用结果含 webhook）、
  `AIAssistant.test.tsx`（未授权不执行、授权后调用 `/ai/execute`、忽略不执行）。

## 六、星标 → 微信提醒（2026-12-13 续）

### Server 酱可用性结论（实测）

用无效 Key 对真实接口逐个实测，结论与直觉不同：

| 渠道 | 错误 Key 时的 HTTP 状态码 | 错误位置 |
| --- | --- | --- |
| 企业微信 | **200** | `{"errcode":93000,...}` |
| 钉钉 | **200** | `{"errcode":300005,...}` |
| 飞书 | **200** | `{"code":19001,...}` |
| Server 酱（旧版 `sctapi.ftqq.com`） | **400** | body 里也有 `code:40001` |

所以：

- **Server 酱旧版本身没有问题**：400 状态码会被原有的状态码检查拦住，SendKey 配错
  会如实记为失败。
- **真正会静默失败的是企微 / 钉钉 / 飞书**：200 + 业务错误码，只查状态码会记成发送成功。
- **真正会让新版 SendKey 发不出去的是端点写死**：Server 酱³ 用 `sctp` 开头的 SendKey，
  必须走 `https://push.ft07.com/send/<key>.send`；此前代码硬编码旧端点，新版 Key 永远发不到。
- 另外 Server 酱要求 `title` **必填且不能含换行**（超长会截断），影响自动生成的标题。

### 修复

1. `businessErrorChecker`：状态码 2xx 之后再检查响应体。企微/钉钉 `errcode`、飞书 `code`、
   Server 酱 `code` 非 0 即按**不可重试**失败处理，错误码与原文写进通知记录。
   非 JSON / 无错误码字段时交回状态码判断（网关返回 HTML 的情形不受影响）。
2. `serverChanSendURL`：按 SendKey 前缀路由——`sctp` 开头走 `push.ft07.com/send/`，
   其余走旧版 `sctapi.ftqq.com/`（大小写不敏感、自动去空白）。
3. `serverChanTitle`：去掉换行并压成单行，超长截到 32 个字符，空标题给默认值。
4. 通知新增 `MetricID`（可空）：非空时只对该指标生效，空表示全部指标。
   写接口校验指标存在且属于同一产品；更新时用 URL 上的通知 ID 补产品 ID。
   通知表单与列表新增「生效指标」选择与标签。

### 新场景 `github_star_wechat`

填产品名 + 仓库地址 + SendKey，以及可选的「每涨多少颗」「静默期」：

| 产物 | 说明 |
| --- | --- |
| 产品 + 5 个 GitHub 指标 | 与 `github_star_celebrate` 相同 |
| Star 提醒 | 阈值 = 用户填的步长（默认 10），静默期与微信一致 |
| Server 酱通知 | `metric_id` 绑定 Stars，`cooldown_minutes` 与提醒一致 |

关键取舍：

- **大屏与微信共用阈值与静默期**，保证「大屏响」与「微信推」指向同一次增长。
- 该场景**不创建语音/全屏庆祝**：微信已覆盖通知，再叠加大屏动作会重复打扰。
- SendKey 只做长度形态校验，**绝不在 AI 侧编造**；AI 工具说明与系统提示词都要求
  「用户没给 SendKey 就让他去表单填写」。
- 结果页提供「发送一条测试微信」按钮，用户在第一次 Star 之前就能验证可达性。

已知边界：`push.ft07.com` 在部分网络环境下不可达（实测本机返回 Cloudflare 522），
这属于网络/服务侧问题，代码侧已修好端点选择；建议用户在配置后先用「测试微信」按钮
确认可达。

## 七、渠道全量支持与「配置时手动测试」（2026-12-14）

### 支持的渠道

| 渠道 | 送达目标 | 必填 | 错误形态（实测） |
| --- | --- | --- | --- |
| 企业微信 | 群机器人 | Webhook URL | 200 + `errcode` |
| 钉钉 | 群机器人 | Webhook URL（+可选加签） | 200 + `errcode` |
| 飞书 | 群机器人 | Webhook URL（+可选签名） | 200 + `code` |
| Server 酱 | 微信（旧版/Server酱³） | SendKey（`SCT…`/`sctp…` 自动选端点） | 旧版 400；³ 版 200 + `code` |
| **Bark** | **iOS 手机** | Device Key（可选自建 server/group） | 400 |
| **PushPlus** | **微信** | Token（可选 topic） | 200 + `code`（限流可重试） |
| **PushDeer** | **微信 / 自建** | PushKey（可选 endpoint） | 200 + `code` |
| WebHook | 任意 HTTP | URL（+method/headers/body） | 状态码 |
| 邮件 | 邮箱 | 收件人（SMTP 需服务端环境变量） | SMTP 错误 |
| Telegram | Telegram | Bot Token + Chat ID | `ok=false` |
| Slack | Slack | Webhook URL | 状态码 |
| Discord | Discord | Webhook URL | 状态码 |
| 浏览器推送 | 当前浏览器 | 浏览器通知权限 | 仅前端本地 |
| **ntfy** | Android/iOS/Web（官方/自建） | Topic（可选 Basic Auth） | 200 + `code`（鉴权失败 401） |
| **Pushover** | Android/iOS | App Token + User Key | 400 / body `status:0` |
| **Gotify** | Android（自建） | Server + App Token | 401 |
| **WxPusher** | 微信 | AppToken + UID/主题 | 200 + `code:1001` |
| **企业微信应用消息** | 企业微信成员/部门 | CorpID + Secret + AgentID | 200 + `errcode` |
| **Google Chat** | Google Workspace | Webhook URL | 400 |
| **Microsoft Teams** | Teams | Webhook URL | 状态码 |
| **Mattermost** | 自建 | Webhook URL | 状态码 |
| **Rocket.Chat** | 自建 | Webhook URL | 状态码 |
| **Pushbullet** | Android/iOS/浏览器 | Access Token（可选 device/channel） | 401 + `error_code` |
| **Simplepush** | Android | Key（可选 event） | 该服务对无效 Key 也返回 `200 {"status":"OK"}`（静默丢弃），无法从响应判定送达，UI 已提示「请以手机实际收到为准」 |
| **Zulip** | 团队 IM | Server + 机器人邮箱/API Key + 频道 | 401 + `{"result":"error"}` |
| **Matrix** | 开放协议房间 | Homeserver + Access Token + Room ID | 状态码 |
| **Mastodon** | 社交时间线 | 实例 + 访问令牌 | 401 |
| **Twilio SMS** | 手机短信 | Account SID + Auth Token + 号码 | 401 + `code:20003` |
| **Qmsg酱** | QQ | Key | 400 + `{"success":false}` |
| **PushMe** | 微信/QQ 手机 | PushKey | 200 + 纯文本错误 |
| **Webex** | Cisco Webex | Bot Token + Room ID | 401 + `errors` |
| **PagerDuty** | 值班告警 | Routing Key | 400 + 纯文本 |
| **Opsgenie** | 值班告警 | API Key（us/eu） | 401 + `result:"error"` |
| **Slack Bot API** | Slack 任意频道 | Bot Token + 频道 | 200 + `{"ok":false}` |
| **Pushsafer** | iOS/Android/Windows | 私钥 | 400 + `{"status":0}` |
| **飞书应用消息** | 飞书成员/群 | AppID + AppSecret + 接收者 | 200 + `code:10003` |
| **钉钉应用消息** | 钉钉成员 | AppKey + AppSecret + AgentID + 成员 | 400 + `code:"invalidClientIdOrSecret"` |
| **Discord Bot** | Discord 任意频道 | Bot Token + 频道 ID | 401 |

第二批（2026-12-14）覆盖「自建推送 + 跨平台 IM + 企业微信按成员推送」，第三批补充
Zulip / Matrix / Mastodon / Twilio 短信。第五批补充 Pushsafer / 飞书应用消息 /
钉钉应用消息 / Discord Bot。所有批次前端都用 `createChannelConfig` 工厂
统一生成表单与测试按钮，只在 `channelSpecs.tsx` 声明字段。第四批补充
Qmsg（QQ）/ PushMe / Webex / PagerDuty / Opsgenie / Slack Bot API，覆盖 QQ、值班告警、
Slack 私有频道等场景。

三个新增渠道的理由：它们都是「填一个 Key 就能推到手机/微信」的轻量渠道，
与「有 Star 就推微信」的目标最契合；Bark 覆盖 iOS，PushPlus/PushDeer 覆盖微信。

场景 `github_star_wechat` 的 `notify_channel` 可选 `serverchan`（默认）或 `bark`，
同一个 `SendKey` 字段在 Bark 下即 Device Key。

AI 助手新增 `test_notification` 工具：对已创建的通知真实发送一条测试消息
（浏览器推送除外，只能前端本地测试）；它同样需要用户逐条授权。

### 「配置时手动测试」的修复

之前每个渠道组件自带「发送测试」按钮，但**页面弹窗里那个统一测试按钮有问题**：

1. 它只校验 `type + webhook_url`，邮件/Telegram/Slack 等填一半就点测试时，
   后端拿到空配置才报错（或直接 500）。
2. **浏览器推送调用后端，后端是 no-op 并返回成功**——用户看到「发送成功」，
   实际什么都没收到。这是假成功。
3. 列表页的「测试」按钮对已保存的浏览器推送也是同样的问题。

修复：

- 弹窗测试按钮按渠道校验必填项；浏览器推送**不再请求后端**，直接在前端
  `new Notification(...)` 本地弹窗，并提示需要授权。
- 列表页「测试」按钮：`browser_push` 同样走本地弹窗，其余渠道走
  `/notifications/:id/test`。
- 后端 `SendNotification(browser_push)` 改为返回明确的不可重试错误
  （`BROWSER_PUSH_LOCAL`），任何「真送达类」调用都不会再把它记成 success。
- 业务错误现在能区分限流：PushPlus `code=900`（频率限制）等按可重试处理，
  鉴权/参数错误仍然不可重试。

### 测试

- 后端 `notification_test_config_test.go`：10 个渠道逐一走
  `SendTestNotification → SendNotification`，断言成功路径真的打到假服务，
  空配置全部失败，测试消息体带「测试」标识。
- 后端 `push_channels_test.go`：Bark/PushPlus/PushDeer 的成功、鉴权失败
  （200 + 业务码）、空 Key 本地拒绝、限流可重试分类。
- 前端 `ProductNotifications.test.tsx`：渠道切换渲染（含三个新渠道）、
  弹窗测试的必填校验与各渠道 config 组装。

## 八、渠道可用性怎么判断（2026-12-14）

38 个渠道都只是「代码支持了」，但用户的真问题是：**这个渠道现在到底能不能用**。
此前 `/notifications/:id/test` 只返回一次性结果、不落库，列表里也看不到，
所以「测过一次成功」下次打开就没了。

现在的闭环：

1. **手动测试结果落库**。新建独立表 `notification_test_results`
   （`notification_config_id / success / error_message / created_at`）。
   测试走 `RecordManualTest`，成功记 success、失败记原因。
   不复用 `notification_records`：后者有 `fk_notification_records_metric` 外键，
   手动测试没有指标，写 0 会插入失败且被静默吞掉。
   注意：迁移已改为**逐个模型 AutoMigrate**——旧的整批迁移遇到历史索引问题会中止，
   排在后面的新表永远建不出来（这次就是这么暴露的）。
2. **可用性判定** `NotificationStats.DetermineAvailability()`，依据「最晚一次证据」：
   - `verified`：最近一次手动测试成功（直接验证了这个渠道）
   - `ok`：最近一次真实发送成功，且之后没有失败
   - `degraded`：最近一次是失败，但历史上成功过（曾可用、现在有问题）
   - `broken`：只有失败记录
   - `unknown`：从未测试也从未真实发送
3. **列表接口直接附带可用性**：`GET /products/:id/notifications` 返回
   `availability: {[id]: NotificationStats}`，前端一次渲染，不用 N+1。
4. **测试接口返回判定**：成功回 `availability=verified`，失败回 `broken` + 错误原文。
5. **前端「可用性」列**：标签 + 最近一次测试/失败时间，悬浮显示最近错误或成功率。

需要说明的边界：**没有任何自动探测能替代一次真实发送**。`verified` 来自用户点过
「测试」或真实事件送达；`ok` 只说明「最近真实送达过」（渠道可能之后又坏了）。
对 Pushsafer 这类成功返回非标准状态码的，统一按 2xx + 业务错误体判定，不会误报。
