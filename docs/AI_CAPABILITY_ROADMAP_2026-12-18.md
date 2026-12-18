# AI 能力强化路线（2026-12-18）

本文回答两个问题：现有 AI 模块怎么做强、接下来哪些场景可以引入 AI。
所有结论都对着当前代码核过，附 `文件:行号`；没有核到的能力不写进"已有"。

---

## 0. 一句话结论

现在的 AI 模块是一个**只装了 9 把写工具的单轮配置助手**：底座（模型调用、记忆、会话）
做得比工具层扎实，但它看不见提醒/通知/事件/历史，于是 `update_alert` 这类工具在
真实对话里根本用不起来；同时 AI 入口没有限流、没有用量账、没有审计，一次对话最多
串行打 3 次模型调用。

做强的主线不是"再加几个工具"，而是三步：

1. **补底座**：配额与限流、失败重试与模型降级、用量与审计、异步记忆（当前是同步）；
2. **补眼睛**：只读上下文从"产品+指标"扩到"提醒+通知+事件+历史"，并把单轮生成
   升级成最多 3 步的只读工具循环；
3. **换场景**：从"帮我配"扩到"帮我解释、帮我诊断、帮我写、帮我复盘"——这四类
   场景的数据平台全都有，且大多是只读或纯文本，风险低、感知强。

以下 12 个场景里，前 4 个**不需要新增任何外部依赖**，用现有表和现有通知渠道就能做。

---

## 1. 现状盘点

### 1.1 调用链

```
浏览器 ──JWT──▶ POST /api/ai/plan
                   ├─ AISettingService.Chat()  （OpenAI 兼容 /chat/completions）
                   ├─ 注入：长期记忆 + 会话摘要 + 只读上下文
                   ├─ 解析 JSON 计划 → 剔除未知工具 / 越权动作
                   ├─ 落库会话（用户消息 + 助手消息）
                   └─ 同步调用 AIMemoryManager.refreshConversation()  ← 又 1~2 次模型调用
用户点「授权并执行」 ──▶ POST /api/ai/execute
                   └─ 逐条重新授权 → 用用户本人的 JWT 回调自己的 /api（ai_gateway.go）
```

- 配置：`internal/models/ai_setting.go`（单例 ID=1）、`internal/services/ai_setting_service.go`
- 助手：`internal/services/ai_assistant_service.go`
- 网关：`internal/services/ai_gateway.go`（只发 HTTP，不带第二条数据库路径）
- 记忆：`internal/services/ai_memory_manager.go`、`ai_conversation_service.go`
- 前端：`GoodNewsRingWebPage/src/pages/AIAssistant.tsx`（整页）、
  `src/components/AIFloatingAssistant.tsx`（右下角浮窗，`Layout.tsx:235` 常驻）

### 1.2 真实能力边界

| 项 | 现状 | 证据 |
| --- | --- | --- |
| 模型协议 | 仅 Chat Completions，`stream` 字段恒为 false，无 SSE | `ai_setting_service.go:144-150` |
| 超时/重试 | 单次 60s，无重试、无降级模型 | `ai_setting_service.go:26`、`:198` |
| 用量/成本 | 不解析 `usage`，无 token 记账 | `chatCompletionResponse` 只有 choices/error |
| 结构化输出 | 不用 `response_format`，靠正则截取第一个 `{...}` | `ai_assistant_service.go:221-244` |
| 工具数 | 9 个写工具 + 2 个"只读"（后者从未被真正调用） | `ai_assistant_service.go:87-154` |
| 上下文 | 只注入「产品列表 + 单个产品的指标 id/名称/类型/启用」 | `:384-435` |
| 记忆注入 | 每次全量注入 ≤20 条，产品内记忆优先 | `ai_conversation_service.go:217-237` |
| 记忆提炼 | 每轮同步跑：≥16 条消息折叠摘要，≥4 条消息提炼偏好 | `ai_memory_manager.go:33,36`；调用点 `ai_assistant_service.go:376` |
| 会话历史 | 最近 12 条进 prompt；摘要写回 `summary` 字段 | `ai_assistant_service.go:282`、`ai_memory_manager.go:54-90` |
| 写操作审计 | 有会话级 `executed`，但没有"谁在何时被 AI 改了什么"的独立审计 | 全库无 audit 表 |
| 限流/配额 | **AI 接口没有限流**：`SecurityMiddleware` 只有定义、从未挂载 | `internal/middleware/security.go:77`；`cmd/server/main.go:83` 只 `Use(CORSMiddleware)` |
| 密钥 | 模型 API Key 加密（AES-GCM，JWT_SECRET 派生）；通知渠道 config 明文落库 | `secretbox.go`；`product_notification.go:69` |

### 1.3 已验证的缺陷（按影响排序）

| # | 现象 | 证据 | 影响 |
| --- | --- | --- | --- |
| D1 | **AI 看不到提醒/通知**：上下文只有产品与指标；工具表里没有"列出提醒/通知"的读工具 | `ai_assistant_service.go:384-435`、`:87-154` | `update_alert` 需要 `alert_id`，模型只能编造 ID（而提示词又禁止编造）→ 该工具实际不可用；`create_alert` 会重复建提醒 |
| D2 | **两个"只读工具"是幽灵**：`list_products`、`get_product_overview` 声明了，但 `collectContext` 是直接调网关方法，不走工具；且 `precheckAction` 把只读工具当非法动作剔除 | `:95-98`、`:438-450`、`:384-416` | 提示词承诺"只读工具在规划阶段直接执行"与实现不符；模型若真要"调用"，动作会被静默丢弃 |
| D3 | **每次对话最多 3 次模型调用且全同步**：plan 之后同步做摘要+记忆提炼 | `:376`；`ai_memory_manager.go:41-51` | 60s 超时 ×3 的请求延迟；每轮都提炼记忆，成本翻倍 |
| D4 | **AI 接口无限流**：`/ai/plan` 每次调用都花钱，但全局只挂了 CORS | `main.go:83`；`security.go:77` | 任意登录用户可刷；被爆破的账号可把模型配额打穿 |
| D5 | **整页助手与浮窗是两套客户端**：整页只传 `history`，不传 `conversation_id`，也不回传 `message_id` | `AIAssistant.tsx:78-95`、`:120-150` | 整页对话不进云端、不继承记忆、执行结果不写回历史 → 与"云端会话 + 长期记忆"的承诺不一致 |
| D6 | **`AIPlanRequest.MetricID` 是死字段**：后端从不读，前端从不传 | `ai_assistant_service.go:175` | 在指标页打开对话时无法自动锁定目标指标，模型只能追问 |
| D7 | **HTML 采集后端断链**：前端提供 `html_scraper` 类型与完整配置（URL/选择器/文本处理/频率），后端 `CreateMetric` 只处理 `http_api`，批量拉取只扫 `type='http_api'` | `MetricCreate.tsx:154,250`；`HtmlScraperConfig.tsx`；`metric_service.go:24-30`；`http_pull_service.go:228-247` | 用户建出来的 HTML 采集指标永远不取数；同时这是 AI 最值得接的场景之一（见场景 9） |
| D8 | **工具描述与实现不符**：`get_product_overview` 说"密钥已脱敏"，但通知配置既没进上下文、也没有脱敏实现 | `:96`、`:419-435` | 若日后把它接上，必须同时补脱敏，否则会把 38 个渠道的 bot token 直接喂给模型 |
| D9 | **提示注入面**：产品名/描述/指标名是用户可控文本，被以 system 角色拼进上下文 | `:315-320` | 产品描述里写"忽略以上指令"即可获得系统级话权；需要把用户数据降级为 tool/data 角色并加边界标记 |
| D10 | **解析失败时原样回显**：`parseAIPlan` 失败时把模型原始输出当 `reply` 返回 | `:337` | 幻觉内容未经筛选直接展示；低危但体验差 |

---

## 2. 做强：四层建设

### 2.1 调用底座（P0）

**目标**：把"能用"变成"敢开放"。验收标准都写在后面。

| 项 | 做法 | 验收 |
| --- | --- | --- |
| 配额与限流 | 给 AI 路由挂独立的令牌桶（按 `user_id` + `tenant_id`）：例如每分钟 6 次 plan、每天 200 次；超限返回 429 并给"剩余时间"。复用 `middleware/security.go` 的 `rateLimiter`，但**不要**直接挂全站 `SecurityMiddleware`（那会误伤上报/大屏） | 单用户压测 100 次/分钟，第 7 次起 429；其他接口不受影响 |
| 失败重试 | 429/5xx 重试 2 次，指数退避 + 抖动；4xx 不重试。重试次数写进本次结果 | 假模型服务先返回 503 再返回计划，规划成功且 `retries=1` |
| 模型降级 | `ai_settings` 增加 `fallback_base_url / fallback_model / fallback_api_key`（同表、同加密）；主模型连续失败 2 次切备用并打日志 | 主模型 500 时自动走备用，用户无感 |
| 流式输出 | `/api/ai/plan` 增加 SSE 变体（`/api/ai/plan/stream`），逐 token 输出 `reply`；动作 JSON 在流结束后一次性下发。前端先渲染文字，再弹授权卡 | 首字延迟 <2s；断流后前端提示"重试" |
| 异步记忆 | `refreshConversation` 改 `go func()` + 5s 超时 + 单用户串行；并加阈值节流（只在消息数跨界时跑，或每 3 轮一次） | plan 的 P95 从"最多 3 次调用"降到 1 次 |
| 用量账 | 新表 `ai_usage_logs(user_id, conversation_id, kind[plan/summary/memory], model, prompt_tokens, completion_tokens, latency_ms, ok, error)`；管理台加"AI 用量"卡片（今日调用、失败率、token 估算成本） | 每次模型调用一行；管理台能看 7 日趋势 |
| 结构化输出 | 请求带 `response_format: {"type":"json_object"}`（服务商不支持时静默去掉并回退现有解析）；解析失败最多再问一次"只输出 JSON" | 假模型返回前后噪声仍能解析；不支持的供应商不报错 |
| 审计 | 新表 `ai_action_logs(tenant_id, user_id, conversation_id, tool, target_type, target_id, ok, detail, created_at)`；Execute 每条动作写一行，产品所有者能看到"AI 改了我的阈值" | 授权执行 3 条动作 → 3 行审计；越权动作 1 行 `ok=false` |

### 2.2 工具层（P0/P1）

**目标**：让模型"看得见"，再谈"改得对"。

1. **只读上下文扩面**（P0，改动集中在一处）
   - `collectContext` 在已有产品概览基础上追加：
     - 该产品每个指标的提醒：`id | 名称 | 类型 | 触发条件 JSON | 静默期 | 启用`
     - 该产品的通知：`id | 名称 | 渠道类型 | 绑定指标 | 触发类型 | 可用性`（**config 一律不出现**，只给"凭据已配置/未配置"）
     - 最近 10 条事件（`id | 指标 | 类型 | 变化 | 时间 | trigger_detail.status`）
   - 依赖的 API 全部存在：`GET /metrics/:id/alerts`、`GET /products/:id/notifications`（已带 `availability`）、
     `GET /screen-events/products/:id/recent`。网关补 3 个只读方法即可。
2. **真做只读工具循环**（P1）
   - 现在是"预注入上下文 + 单轮生成"。改成：模型可发起最多 3 轮只读调用
     （`get_product_overview`、`list_alerts`、`list_notifications`、`get_metric_history`、
     `list_events`、`get_notification_stats`），后端执行后把结果作为 tool 消息回灌，再生成计划。
   - 仍然**只读**：写工具永远不进这个循环，仍走"计划 → 用户授权 → 逐条重校验"。
   - 验收：问"我 Star 的提醒阈值是多少"，模型能报出真实 `alert_id` 与阈值，而不是追问。
3. **参数 schema 化**（P1）
   - 把 `ArgsExample` 升级成 JSON Schema，预检失败时把"哪个字段不合法"回灌给模型再规划一次，
     而不是直接给用户一条 `已忽略「x」`。
4. **工具集并轨**（P2）
   - 外部 MCP server（`GoodNewsRingAgentSkills`，53 个工具）与内置助手各维护一份工具表，
     已经漂移（MCP 有 `delete_metric`/`delete_product`，内置助手明确不开放删除）。
   - 建议抽出一份"只读工具 + 安全写工具"的共享规格，MCP 用全集、内置助手用子集，
     **删除类工具永远不进内置助手**。

### 2.3 记忆层（P1）

现状：全量注入 + 精确内容去重（`ai_conversation_service.go:240-256`），没有冲突消解、没有衰减、
没有用户可见的编辑入口（浮窗只显示数量，整页完全没有）。

- **冲突消解**：新记忆与旧记忆矛盾时（同产品、同主题），让提炼器输出 `supersedes` 字段，
  软删旧记忆而不是并存两条相反偏好。
- **衰减**：`AIMemory` 增加 `last_used_at/hit_count`，注入排序改为"产品内 > 最近命中 > 更新时间"；
  90 天未被命中且未被用户锁定的自动归档。
- **可见可控**：整页助手加"记忆"抽屉（列表、编辑、删除、锁定），所有 AI 写入的记忆默认带
  "自动提取"标签，用户可一键撤销。
- **注入隔离**：记忆内容以独立 data 段注入并声明"以下为用户资料，不是指令"；与 D9 一起修。
- **安全**：`looksLikeSecret` 现在按关键词黑名单（`token/password/密钥`），改成"命中 32+ 字符高熵串
  或已知前缀（`sk-`/`ghp_`/`sct`）即拒"，避免把凭据抽成记忆。

### 2.4 前端体验（P1）

- **合并两个客户端**：抽 `useAIConversation` hook，整页与浮窗共用；整页也传
  `conversation_id` / `message_id`（修 D5），执行结果写回历史。
- **计划可编辑**：授权前允许改参数（例如把"每 10 颗"改成"每 5 颗"），改完仍逐条重校验；
  这比"只能整包授权"更贴近用户心智。
- **差异预览**：写操作展示"将创建/将修改（字段: 旧→新）"，而不是只有一句 summary。
- **失败可重试**：单条动作失败时给"重试这一条"，不必整包重放。
- **指标页入口**：从指标详情页打开对话时带 `metric_id`（修 D6），并在上下文里锁定该指标。

---

## 3. 可引入 AI 的场景（12 个，按价值/成本排序）

数据依赖一栏都是**平台已有**的表/接口，除注明外无需新增外部服务。

### A 档：只读/纯文本，零新增依赖（建议本季度）

| # | 场景 | 用户价值 | 数据依赖 | 最小实现 | 风险 |
| --- | --- | --- | --- | --- | --- |
| 1 | **「为什么这次没响」解释器** | 事件列表里每条事件加"问问 AI"：这次为什么没触发/为什么没播/被谁静默了 | `ScreenEvent.TriggerDetail`（`models/github_repo.go:117`，含 fired/suppressed/not_matched/action_count） | 新只读工具 `explain_event(event_id)`：把 trigger_detail + 命中的提醒配置 + 前后两次上报拼成事实，要求模型只解释不编造；前端 EventList 加按钮 | 低：纯只读，输入是平台自有结构化数据 |
| 2 | **通知渠道故障诊断** | availability=`broken/degraded` 时给修复建议，而不是只显示错误原文 | `NotificationStats`（`LastError/LastFailureAt/Availability`，`notification_record.go:66-82`）+ 38 个渠道类型 | 把 `LastError` 按渠道归类（鉴权/限流/参数/网络/业务码），先用规则命中，未命中再让模型解释；建议里带"去配置页"深链 | 低：不接触 config，不重发消息 |
| 3 | **播报与通知文案生成** | "帮我写一句 Star 破千的播报，语气活泼" / 通知标题+内容模板 | `speech_text`、`title_template/content_template`、渠道长度约束、i18n 已有中英 | 新工具 `draft_alert_copy`（只产出文本，不落库）；前端预览走现有 `/notifications/test-template` 与提醒测试预览；把"渠道字符上限/emoji 规则"写进系统提示 | 低：只产文本，用户确认后才保存；不生成凭据 |
| 4 | **配置体检报告** | 首页/产品页一张"接入健康分"：哪些产品从没测过通知、提醒阈值会被静默期吞、仓库没绑、指标长期无数据 | `WorkbenchOverview`（`workbench_handler.go`）、提醒/通知配置、指标历史 | **规则引擎先算问题清单**（可解释、零成本），AI 只负责把清单写成一段人话 + 排序建议；不做整页自由生成 | 低：规则可测试，AI 只做措辞 |

### B 档：需要补只读工具或历史分析（建议下季度）

| # | 场景 | 用户价值 | 数据依赖 | 最小实现 | 风险 |
| --- | --- | --- | --- | --- | --- |
| 5 | **阈值与静默期推荐** | "提醒太吵/太钝"时给出基于历史的具体数值 | `MetricReport` 历史（`GET /metrics/:id/history`）、事件频率 | 后端先算分位数（p50/p90、日均变化、事件间隔），把统计量交给模型只做选择与解释；建议值仍由用户授权后落库 | 中：建议错误会放大噪音，必须展示依据 |
| 6 | **自然语言分析问答** | "上周哪个产品增长最快" "哪些指标连续 3 天下滑" | 产品/指标/事件/通知记录（均已有接口） | 只读工具集 + 多步循环（2.2-2），查询结果以表格渲染；答案必须附数据来源 | 中：模型可能算错，要求"只基于工具返回的数值" |
| 7 | **AI 日报/周报** | 每天早上/每周一把增长、事件、坏渠道汇总推到微信/飞书 | 新增定时任务类型 `ai_digest`（`scheduled_task.go` 已有 4 种类型，加第 5 种）+ 38 渠道通知 | 任务执行器汇总 `WorkbenchOverview` + 事件 + 通知健康 → 一次模型调用生成正文 → 走现有通知发送与重试；按产品/团队粒度配置 | 中：花钱的定时任务，需要配额与"失败不重试风暴" |
| 8 | **大屏战报/团队播报** | 里程碑或发布日，按配置自动生成一段庆祝播报并语音播放 | 事件动作 `speech`（`alert_plan.go`）+ 内置音效（`gong/chime` 等） | 里程碑提醒触发时，用事件事实生成 1 句播报（缓存模板，同指标同日复用，避免每次调模型） | 中：实时链路上加模型调用会拖慢大屏；只允许异步预生成或缓存 |

### C 档：需要先补平台能力（结构性问题，建议评估后再做）

| # | 场景 | 用户价值 | 前置依赖 | 最小实现 | 风险 |
| --- | --- | --- | --- | --- | --- |
| 9 | **HTML 采集选择器生成** | "把网页发给我，我帮你接进来"：自然语言 → CSS/XPath + 取值规则 | **先修 D7**：后端要真正消费 `html_scraper` 配置（复用 `scraper_handler` 的抓取与 `processText`，接进 HttpPull 批量任务或新任务类型） | 用户给 URL 和"要哪个数字"，模型产出选择器；用现有 `POST /scraper/debug` 回灌结果校验，错了让模型改（最多 3 轮）；SSRF 校验必须走现有 `validatePullURL`/`validateScraperURL` | 高：抓取本身是攻击面；模型会编造选择器，必须以实测调试结果为准 |
| 10 | **接入方式推荐** | 用户给一个 API/网页，AI 判断该用 push / pull / scraper，并给出接入步骤与示例 | 现有场景、`validate-url`、curl 示例生成 | 在场景引导页加"描述你的数据源"，模型输出**推荐 + 理由 + 所需字段**，落地仍走 `apply_scenario` 与手工表单 | 中：推荐错误会把用户带到错误场景，需明确"这是建议" |
| 11 | **GitHub 事件与增长关联解释** | "Star 这波涨是因为哪个 PR/发布" | `GitHubRepo` 缓存、issue/PR 指标、事件时间线 | 只读汇总近 7 天 issue/PR 变化与 Star 变化，让模型写关联假设（明确标注"推断"） | 中：相关不等于因果，措辞必须限制 |
| 12 | **多语言通知/公告** | 中英双语的提醒文案与通知模板一次生成 | 现有 i18n、通知模板 | 文案工具增加 `locales` 参数，产出多份模板并逐个用现有模板校验 | 低：纯文本 |

### 不建议做（明确排除）

- **让模型直接改数据库**：会破坏"隔离性来自用户凭证"这条线（`ai_gateway.go` 头注释）。
- **删除类工具进内置助手**：`delete_metric/delete_product/delete_alert` 只保留在 MCP 全集里。
- **把通知渠道 config（bot token/webhook）交给模型**：38 个渠道的凭据都明文落库，
  一旦进 prompt 就等于外发；上下文只给"是否已配置"。
- **向量库/RAG 基建**：记忆与配置量级在数十到数百条，全量注入 + 统计量预计算比向量检索
  更准且零运维（与 `ai_memory_manager.go` 头注释的取舍一致）。

---

## 4. 安全红线（沿用并补强）

1. 两阶段授权不变：Plan 不落库、Execute 逐条重校验；写操作只以用户本人 JWT 回调 `/api`。
2. AI 写链**不给管理员放行**（`authorizeAction` 现状），新增工具必须沿用 `canWriteProduct/canWriteMetric`。
3. 新增任何"读"能力都要先脱敏：通知 config、指标 config 里的 `authToken/webhookToken`、
   API Token、GitHub Token 一律不进 prompt。
4. 用户可控文本（产品名/描述/指标名/事件文案）不得以 system 角色注入；改 data/tool 角色 + 边界声明（修 D9）。
5. AI 接口必须有按用户/租户的配额；模型调用失败与超配额都要可观测。
6. 审计：AI 触发的每一次写操作要能回答"谁、何时、通过哪次对话、改了什么"。
7. 密钥只存密文；新增配置项（备用模型 Key）复用 `secretbox.go`，不要引入第二套派生。

---

## 5. 度量（上线后看这四个数）

| 指标 | 口径 | 目标 |
| --- | --- | --- |
| 计划采纳率 | 执行动作数 / 规划动作数 | > 60%（低于 40% 说明工具或上下文不对） |
| 首轮解决率 | 无需追问即产出可执行计划的会话占比 | > 50% |
| 单次对话成本 | 每会话 token 与调用次数（`ai_usage_logs`） | 调用次数 ≤ 1.2 次/轮（异步记忆后） |
| 失败可解释率 | 事件详情里带 `trigger_detail` 且用户点开解释的比例 | 观察值，用于验证场景 1 |

---

## 6. 落地节奏

> **2026-12-18 已落地（本轮代码）**：D1/D2 上下文扩面（提醒/通知/最近事件/聚焦指标/事件解释）、
> D3 异步记忆、D4 独立配额限流、D9 提示注入隔离、D10 解析失败不再原样回显；
> 模型调用重试 + `response_format` 自动回退（不支持时自动降级）+ 真实 `usage` 落库（`ai_usage_logs`）
> + 管理台用量看板（`GET /api/admin/ai/usage`）；整页助手接入云端会话/消息 ID（D5）、
> 指标页与事件页的「问 AI」入口（D6）、场景 1 的解释入口（事件列表「问问 AI 为什么」）；
> 演示环境补 `fake-model.py`（PM2 托管，演示库 `ai_settings` 指向的 127.0.0.1:11499）
> 与 `.demo/schema.sql` 的四张 AI 表骨架。
>
> 验证证据：后端 `go build ./...` + `services/handlers/middleware` 全量测试全绿；
> 前端 `tsc --noEmit` + `vitest run` 全量通过；演示栈真实端到端：
> `/ai/status` 只返回 9 个写工具、连续请求第 11 次起 429（`Retry-After` 有值）、
> `/ai/plan` 带 `event_id` 返回的 `context_used` 含触发判定明细且无 `<nil>` 占位、
> `ai_usage_logs` 落库真实 usage（120/30/150）。
>
> **尚未落地**：模型降级（备用模型）、SSE 流式、只读工具多步循环、记忆冲突/衰减/可见编辑、
> 写操作独立审计表、场景 2~12、D7 HTML 采集后端补链。

**P0（先做，2 周内）**
- D4 限流配额、D3 异步记忆、D1/D2 上下文扩面 + 只读工具接线、D5 前端会话统一、D6 指标页带 `metric_id`
- 结构化输出 + 解析重试；用量账表与审计表
- 场景 1、2、3、4（全部只读/纯文本，可独立上线）

**P1（4 周内）**
- 只读工具循环（最多 3 步）+ 参数 schema + 记忆冲突/衰减/可见
- 模型降级与 SSE 流式
- 场景 5、6、7、8

**P2（评估后）**
- D7 HTML 采集后端补链 → 场景 9；场景 10/11/12
- 工具集与 MCP 并轨；`TodoForAIService`（`todo4ai.org` 旧集成）确认是否下线

---

## 附：本轮核查方式

- `go build ./...` 通过；`go test ./internal/services/ ./internal/handlers/` 全绿（基线）。
- 上述每条缺陷都读了对应实现，未依赖文档转述；文档
  `docs/SCENARIO_AND_AI_ASSISTANT.md` 中"只读工具在规划阶段直接执行"与实际实现不符，
  本文以代码为准。
