# 产品迭代规划（2026-12-22 起，未来 30 天）

本文接着 `docs/PRODUCT_REVIEW_PM_2026-12-19.md` 往下走。那份文档的 P0/P1/P2 已全部落地
（试响、摘要、目标、体检、收件箱、导出、大屏链接、渠道告警、手动重发）。这里回答的是
**「下一步还该做什么，才让它更值钱、更被留下、更被传播」**，只列还有真实缺口的方向。

判断口径与前文一致：只写对着代码核过、确实还缺的东西；已经做过的不重复。

---

## 一、当前产品状态（结论先行）

工程完成度继续领先产品完成度，但缺口已经从「功能缺」转为「闭环缺」：

| 链路 | 现状 | 还缺的那一下 |
| --- | --- | --- |
| 配好 → 会响 | 试响闭环已做，能亲眼看到锣声 + 微信 | 缺「试响之后、真实增长之前」的**持续正反馈**（见 P1） |
| 响了 → 知道为什么 | 事件落库带 `TriggerOutcome`（fired/cooldown/not_matched），AI 助手能读 | 用户**入口太深**：要进产品 → 进指标 → 进事件 → 问 AI（见 P2） |
| 坏了 → 知道坏了 | 渠道故障已写站内消息（本轮新做） | 缺**恢复通知**与「一键到渠道」直达（见 P3） |
| 值钱 → 被看见 | 大屏免登录可分享 | 缺**分享卡 / 对外成果页**，增长只能靠人工推广（见 P4） |

一句话：**通知机制已经从「配完就静默」补到「坏了会说话、失败能补救」。**
下一个杠杆点不在通知渠道数量，而在「让已经配好的东西持续被感知、被理解、被传播」。

---

## 二、按投入产出排序的方向

### P1（已于 2026-12-22 落地）增长里程碑提醒——把「任意变化」升级为「值得庆祝的时刻」

**问题**：`any_change` 模式下，Star 从 1234 涨到 1235 会响一次，涨到 2000（破千）也响一次，
两者分量完全不同，但用户收到的是同一句「+1」。次数多了，用户会把提醒**关掉**——
这正是体检里「零静默期刷屏」问题背后的真实动机。

**做法**（复用现有能力，不新建体系）：
- `MetricAlert` 的 `TriggerCondition` 已有 `compare/gt` 边沿触发语义，`Metric.target_value`
  也已存在。新增一个**里程碑**提醒类型：当指标**跨过**整千/整百/目标值时触发，
  文案由模板变量 `${metric_name}` 与新变量 `${milestone_value}`（如「突破 2000 Star」）组成。
- 前端在「提醒创建」页加「里程碑」预设（破百/破千/破万/达目标四个一键选项）。
- 与每日摘要联动：摘要里把「昨天跨过的里程碑」高亮成一行。

**为什么是 P1**：它把「增长事件」从噪音变成**有分量的好消息**，直接提升「响了值得看」
的比例，是留存的前提。成本低——边沿触发逻辑已存在，只是换个预设和一句文案。

**验收**：配好任意变化提醒的产品，跨过 1000/2000 时收到的是「突破 2000 Star」而非「+1」，
且未跨过时不再每条都响。

**落地记录（2026-12-22）**
- 触发条件新增 `milestone`（跨过任意整百/整千档位，可用 `milestone` 指定步长如 10000）
  与 `target`（跨过指标 `TargetValue`，阈值来自指标页，提醒不用跟着改）。
- 求值统一走 `models.MilestoneValue` 的边沿判定：一次跨多档只播报最高那一个
  （950→2100 报「突破 2,000」而非 1000 和 2000 两个）。
- 播报变量新增 `${milestone_value}`（带千分位，如「2,000」）；前端提醒创建/编辑页
  新增「里程碑 / 达成目标」两个选项与步长输入、变量提示。
- 摘要联动：昨日跨过档位的指标行补一句「🎉 突破 N 里程碑！」。
- 验证：演示栈 dry-run 1999→2000 输出「成单量 突破 2,000!」，2000→2050 不命中；
  真实上报 1982→1999 报「突破 1,900」、1999→2000 报「突破 2,000」；
  摘要预览输出「🎉 突破 2,000单 里程碑！」。
- 剩余：前端未做「破百/破千/破万」四个一键预设按钮（当前是手填步长），
  作为后续小增强。

---

### P2：事件解释前置——「为什么响 / 为什么没响」搬到用户面前

**问题**：`TriggerOutcome`（fired / cooldown / not_matched）确实落库了，AI 助手也能读，
但用户路径是「产品 → 指标 → 事件 → 问 AI」，三次跳转才知道答案。收件箱里已有「问 AI」
直达按钮（P1-2 做过），但**默认没展示一句结论**。

**做法**：
- `ScreenEvent` 的 outcome 已经结构化，做一个**规则化的「事件解释」短句**（零模型依赖）：
  - fired：「命中提醒「XX」，已推送到 2 个渠道（微信 / 飞书）」
  - cooldown：「命中提醒但正处于 30 分钟静默期，本次未推送」
  - not_matched：「有 3 条提醒，均未命中本次变化（阈值 +100，实际 +5）」
- 收件箱每一条事件直接显示这句解释，而不是只给「问 AI」按钮。
- AI 助手保留为「深挖为什么」，规则短句负责「一眼看懂」。

**为什么值得做**：这是产品**最不可被 GitHub Actions 替代**的能力（Actions 不会解释
「我为什么没通知你」）。把解释从「要问才给」变成「默认就有」，差异化立刻可见。

**验收**：收件箱里每条事件都带一句人话解释，点「问 AI」才进深挖。

---

### P3：渠道告警闭环——坏的时候报，好的时候也说一声

**问题**：本轮已做「渠道故障 → 站内消息」，但只覆盖**变坏**这一个方向。用户修好渠道后，
系统消息中心里那条「发送失败」永远停在那里，没有「已恢复」的对照；告警消息也没有
一键跳到渠道编辑页的链接。

**做法**：
- 恢复检测：某渠道在「失败告警后」出现真实发送成功，写一条 `channel_recovered` 系统消息
  「「运营群 WebHook」已恢复，最近一次发送成功」，并把旧告警标记为已处理（或直接新消息覆盖语境）。
- 告警消息的 `RelatedType` 已有渠道 ID，前端消息中心对 `channel_failure`/`channel_recovered`
  渲染「去检查渠道」按钮，直达 `/products/:id/notifications`。

**为什么值得做**：告警系统自身也要有「闭环感」，否则用户会积累「未读告警」直到全部忽略。
成本很低——成功发送点已经唯一（`MarkAsSuccess`），在那里加一次「是否有未恢复告警」判断即可。

**验收**：坏渠道修好后，消息中心能同时看到「发送失败」与「已恢复」两条，且都能一键跳转。

---

### P4（次优先）：分享卡 / 对外成果页——让增长被看见

**问题**：大屏免登录可分享（`/products/:id/dashboard`），但没有「分享卡」：
用户想把「这个产品今天涨了 200 Star」发到推特/朋友圈/群里，只能截图，没有带品牌、
带时间戳、带增长曲线的成品。这是**自然增长的最低成本杠杆**，一直没做。

**做法**：
- 后端：`GET /products/:id/share-card` 返回结构化快照（产品名、各指标当前值、近 7 天变化、
  目标进度），供前端渲染成成品图或公开只读页。
- 前端：大屏与产品详情页加「生成分享卡」按钮，落地一个**公开只读页
  `/share/:product_id`**（无需登录，只读快照，不含成员/密钥信息），供转发。
- 不做图片导出依赖（避免引入外部 CDN 渲染库）；先做公开只读页 + 一张用系统字体的
  SVG/Canvas 快照，保持零外部请求。

**为什么放 P4**：它是增长杠杆而非留存杠杆。留存（P1/P2/P3）没打通前，传播来的用户
留不住；但留存打通后，分享卡是放大器。

**验收**：任一产品能生成一个免登录的公开分享页，转发打开即可看到当前值与近 7 天变化。

---

## 三、明确不做

1. **不加通知渠道**：38 个已足够，缺的是「知道哪个坏了」（已做）与「坏了能补救」（已做）。
2. **不做泛化聊天机器人**：AI 的价值在「解释为什么没响 / 诊断渠道 / 写文案」，不构成通用助手。
3. **不做计费体系**：自托管 + 游客演示形态，在留存链路巩固前做计费是顺序错误。

## 四、30 天建议

| 周 | 做什么 | 验收 |
| --- | --- | --- |
| 1 | ✅ P1 里程碑提醒（类型 + 文案 + 摘要联动；预设按钮待补） | 破千时收到「突破 2000」而非「+1」 |
| 2 | P2 事件解释前置（规则短句进收件箱） | 每条事件默认带一句「为什么响/没响」 |
| 3 | P3 渠道恢复通知 + 告警直达链接 | 修好渠道后能看到「已恢复」并一键跳转 |
| 4 | P4 公开分享页（结构化快照 + 只读页） | 转发一个免登录链接即可看到成果 |

这四项都基于现有表结构与接口，不需要新的技术选型。

---

## 五、2026-12-25 迭代：把孤岛连成一句话

上一轮（P1 里程碑、通知补全）解决的是「每个能力各自能用」；这一轮解决的是
**「用户一进来能不能读懂、愿不愿意回来、愿不愿意发给别人」**。三份文档（产品审查、
价值辨析、30 天规划）都反复指向同一句话：工程能力不缺，缺的是把它们串成一句话交给用户。
本轮先补四段断链的第一段；随后 P3 / P4 / P5 也已完成（见下文）。

### P2（已完成，2026-12-25）：事件人话解释前置

**问题**：`trigger_detail` 里 `fired / cooldown / not_matched` 落库了，AI 也能读，
但事件列表与收件箱**只显示这三个英文判定位**；用户要理解「为什么响 / 为什么没响」
得点「问 AI」，路径还深。这是产品最不可被 GitHub Actions 替代的能力，长期却没暴露。

**做法**：
- 新增 `EventExplainer`（`services/event_explanation.go`），**纯规则、零模型依赖**：
  把 `TriggerOutcome` 翻成结构化解释 `{code, status, params}`。
  五种判定位各有 code：`fired / milestone / cooldown / not_matched / no_alerts / config_error`。
- 判定原因升级为**代码 + 原文**（`models.TriggerReason`，`EvaluateDetailed`）：
  原来只返回一句中文，前端无法按它分支、英文界面会看到中文。现在
  `threshold_not_reached` 这类稳定代码由前端本地化，原文留给 AI/日志，判定逻辑仍只有一份。
- 求值方补齐「差在哪」与「几点恢复」：`TriggerOutcome.NotMatchedReasons`
  （未命中提醒的具体原因，如「变化量未达阈值」）与 `SuppressedUntil`（静默期到几点）。
  没有这些，解释只能说「未命中」，用户仍然不知道为什么。
- 解释**不落库**，由事件已有字段派生（`BuildEventViews` / `BuildInboxViews`），
  收件箱、最近事件、事件详情三个接口都带上 `explanation` + `explanation_items`。
- 前端 `utils/eventExplanation.ts` 统一渲染（中英各一套）；收件箱与事件列表
  默认显示一句结论，未命中原因放进 tooltip/展开，AI 降级为「深挖」。
- 收件箱顺手把硬编码中文改成 i18n（新增 `inbox` 段，中英齐全）。

**验证证据**
- 后端：`TestEventExplainer*` 覆盖五种判定位 + 里程碑升级 + 静默期恢复时间 + 未命中原因 +
  空/坏 JSON 不猜测；`TestOutcomeCarriesNotMatchedReason` / `TestOutcomeCarriesSuppressedUntil`
  锁死「真实上报链路能产出原因」。models/services/handlers/middleware 全量回归通过。
- 演示栈真实请求：`GET /api/inbox/events` 返回 `explanation.code=fired`，含命中提醒名与动作数；
  插入一条带 `not_matched_reasons` 的事件后，收件箱与 `GET /screen-events/:id` 都返回
  「高门槛提醒：变化量未达阈值」，中文正确（utf8mb4 校验）。测试事件已清理。
- 前端：`tsc --noEmit` 通过；Inbox 新增 2 例（里程碑人话、未命中有原因），
  EventList / Inbox / Messages 共 26 例通过。
- 顺带修掉：`Messages.test.tsx` 依赖 `@testing-library/user-event` 未声明（lock 里也没有），
  此文件在本机跑不起来；已补进 devDependencies（离线缓存命中）。

**下一步（按价值排序）**
- P3 渠道告警闭环：坏的时候报（已做），好的时候也说一声 + 消息中心一键直达渠道。
- P4 对外分享页：`/share/:product_id` 免登录只读快照，让增长被转发看见。
- 首页「今日战报」：把今天发生了什么叙述成一句话，而不是三个计数。

### P3（已完成，2026-12-25）：渠道告警闭环——坏了要说，好了也要说

**问题**：渠道挂了会往消息中心写 `channel_failure`，但修好之后**永远不会有下文**。
用户看到一条「备用告警通道发送失败」的红警，修完地址后它仍然挂着；攒了几天，
消息中心变成一堆不可信的红色，最后谁也不看。

**做法**：
- `ChannelAlertService.NotifyChannelRecovered(recordID)`：一次发送成功后，
  找出**该渠道当前所有未读** `channel_failure` 消息，按用户聚合并一次性全部闭环
  （不是只标最新一条——历史积压同样让用户困惑）。
- 只给「手上确实还有未读告警」的人各写一条 `channel_recovered` 消息：
  已经清空的人不需要为别人修好的渠道再收一条。
- 同一条记录重复重发成功不重复报喜（幂等）；`MarkAsSuccess` 成功后 best-effort 触发，
  发送记录的成功路径是唯一入口，不另设定时任务。
- 消息卡片上直接给「去修 / 去查看」按钮（失败红、恢复绿），并带产品直达链接。

**验证证据**
- 后端 8 例（`-run 'ChannelAlert|Recover'`）覆盖：恢复闭环、幂等、无失败时不打扰、
  只通知被警告过的人、多条积压一次闭环。services 全量回归通过。
- 演示环境真机：把「备用告警通道」地址改回可达后重发记录 → 3 名成员各收到一条
  `channel_recovered`，旧 3 条 `channel_failure` 全部 `read` 且带 `"resolved":true`；
  渠道 57 的 3 条积压也一次清空；重复重发成功时恢复消息数不再增长。
- 前端：`Messages` 卡片按 `resolved` 区分红/绿两态，新增 4 例页面测试；`tsc` 与 i18n 检查通过。

### P4（已完成，2026-12-25）：对外分享页——让增长被转发看见

**问题**：仪表板、大屏、收件箱都是「给自己人看」的视角。老板、投资人、客户想要的
是**一个链接点开就看到成果**：这几天在涨还是跌、离目标还差多少、今天有没有高光。
现有 `/products/:id/dashboard-metrics` 虽是公开的，但只给数值，且字段是为大屏设计的。

**做法**：
- `GET /api/products/:id/share` 免登录只读，返回**白名单快照**（产品名/简介/仓库/主页 +
  每个指标的当前值、近 7 天百分比、目标进度 + 今日里程碑）。结构体逐字段白名单构造，
  绝不序列化 `models.Product`（它带 Owner/Members/WebhookToken）。
- 近 7 天变化要求窗口内至少 2 条报告才计算，无历史留 `null` 而不是假 0%。
- 前端 `/share/:productId` 在 `ProtectedRoute` 之外注册，四态（加载/404/空/正常）；
  趋势涨跌一律中性灰，避免「退款率上涨」被标成绿色。
- 产品详情页提供「复制分享链接」，演示里直接可点。

**验证证据**
- 后端 6 例 service + 3 例 handler（含 leak check：响应里不得出现 webhook_token、
  成员邮箱、渠道配置）。真机 `GET /api/products/38/share` 无密钥字段。
- Playwright 未登录直开 `/share/38` 正常渲染（「今日高光：成单量 达到 3,000」、
  「近 7 天 +129.5%」），`/share/99999` 显示「这个分享页不存在」。

### P5（已完成，2026-12-25）：首页今日战报——把今天叙述成一句话

**问题**：首页顶部是四个数字（产品数、指标数、成员数、月度增长），下面三张卡是
「今日事件 12 条 / 未读 3 条 / 健康度」。数字回答「多少」，回答不了「然后呢」。
用户早上打开首页想知道的是「我的产品今天有没有值得高兴的事、要不要处理什么」。

**做法**：
- `TodayStoryService` 为当前用户的产品生成一份 `today_story`：`code` + `params` +
  `lines`（最多 5 条代表性事件）+ `highlights`（最多 5 条），**后端不拼中文**，
  句子在前端按 i18n 模板渲染，同一份数据也能被 AI 助手直接引用。
- 高光只认两件事：**创新高且跨过整数档**（口径复用 `models.MilestoneValue`，
  与提醒播报/日报摘要一致）、**首次达成指标目标**；第一次有数据另记为 `first_value`，
  不冒充「新高」。今日刷新同一数值不会重复报喜（比较「今天之前的最大历史值」）。
- 一句话按四种状态：`no_products`（引导接入）、`quiet`（安静的一天，给「看趋势」）、
  `updates_only`（N 个产品有动静、M 次变化）、`highlights`（点名第一件好事 + 另有几个）。
- 事件行标注「已通知 / 未通知」：响了但渠道没送达是另一回事，战报要能区分。
- 任何查询失败都降级成半成品/quiet，不把首页拖进错误态；老后端不返回该字段时
  前端不渲染战报卡，也不白屏。

**验证证据**
- 后端 8 例 service（覆盖空产品/安静/仅更新/创纪录/达标/首值/同日幂等/通知状态）
  + 3 例 handler（新用户 lines 非 null、有数据带 updates 参数）。
- 真机三连：安静 → `quiet`；上报 1900（低于历史高点 2000）→ `updates_only` 且
  「未通知」；上报 3100 → `highlights`（new_record 2000→3100）。
- Playwright 首页句子：「今天有 1 个值得庆祝的时刻：「成单量」达到 3,100单，创下历史新高」，
  两行明细带「已通知/未通知」标记，无 console 错误。截图 `.demo/shots/14-story.png`。

### 本轮之后仍然缺的（按价值排序）

1. **留存锚点没有被主动送到用户手里**：日报摘要有服务与任务，但首页没有任何
   「你昨天/上周怎么样」的对照，用户没有回来的理由。下一步做「上周同日对比」。
2. **AI 助手还不能读战报**：战报已是结构化数据，接进 AI 的工具表只差一个 catalog 项，
   可让「今天怎么样」直接以对话回答。
3. **分享页没有时间维度**：只有「当前值 + 7 天百分比」，没有一条可看的曲线；
   客户会问「这周怎么走的」。

---

## 六、2026-12-26 迭代：把「有数据」变成「有理由回来、有理由转发」

上一轮把五个孤岛各自接上了自己的出口（事件解释、渠道闭环、分享页、今日战报）。
这一轮接着上一节末尾那三条「仍然缺的」往下做，并按它们暴露出的**新用户视角**补一项：
对刚注册的人来说，最要紧的不是「你昨天怎么样」，而是「我还差几步」。

四项全部完成并推送到 `origin/main`，无新表、无迁移、无新的外部依赖。

### T1（已完成）：上周同日对比——给今天的数字一个参照系

**问题**：「今天 3,100 单」是好还是坏，没有参照物就无从判断。用户看完战报不知道该高兴
还是该着急，也就没有每天回来看一眼的理由。

**做法**：
- `WeeklyCompareService.BuildWeekCompare(productIDs, now)`：对每个指标取
  **上周同一天结束时的收盘值**（`created_at < 今天零点往前 7 天的次日零点`），
  与当前值求差值和百分比。
- 三种状态各自诚实：`compared`（有基准）、`no_baseline`（有当前值但上周同日没数据）、
  `no_data`（一次都没上报）。**没有基准绝不出 0%**——0% 会被读成「一点没涨」，那是假结论。
- 基准为 0 时百分比无意义，`percent` 留 null，只给绝对差值。
- 挂在 `GET /api/workbench/overview` 的 `week_compare` 字段（归属过滤由
  `GetUserProducts` 完成，服务层不接触用户身份），前端首页战报卡之后渲染对比卡。
- 占比小于 0.1% 的变化不显示「+0.0%」，显示「基本持平」——99.44%→99.45% 这种数据
  取一位小数会变成 0.0%，那是纯噪声。

**验证证据**
- 后端 7 例 service（含「恰好落在基准边界不算」「早一秒算」「基准为 0 无百分比」）
  + 3 例 handler；真机 `/workbench/overview` 返回 `code=has_data, compared_count=8`，
  指标 90 当前 18,533 / 上周同日 18,463 / +0.379%。
- 前端 5 例页面测试（含「不可能出现 0%」「±0.01% 显示基本持平」「老后端无字段时整卡不渲染」）；
  Playwright 截图 `.demo/shots/15-week-compare.png`，7 行对比、成功率「基本持平」、`ERRORS: []`。

### T2（已完成）：分享页近 30 天走势——让外人看到「在涨还是在跌」

**问题**：分享页只有「当前值 + 近 7 天百分比」，客户拿到链接会问「这周怎么走的」，
一个数字回答不了趋势。

**做法**：
- `ShareMetric` 新增 `points`（每天一格，取当天最后一条上报，窗口 30 天，最多回溯 5000 行）；
  少于 2 个点不画线、给一句占位文案，0 个点整块不出。
- 前端 `TrendLine.tsx`：原生 SVG，**x 轴按真实天数映射**而不是按点序号等距——
  缺档的日子必须留空，否则折线会把「那天没数据」画成「持平」，伪造出根本没发生的平稳。
- 近 7 天变化同样做「基本持平」处理，与首页口径一致。
- 涨跌一律中性灰，不因「退款率上涨」标成绿色。

**验证证据**
- 后端新增 3 例 service（同日取末值且升序、窗口外排除、无数据返回空数组非 null）；
  真机 `/api/products/36/share` 三个指标各 25 个点，末点 `{2026-12-22, 18533}` 与卡片主值一致。
- 前端 7 例页面测试（含「1 个点出占位」「0 个点不出块」「0.01% 显示持平」）；
  Playwright 截图 `.demo/shots/16-share-trend.png`，`SVG_COUNT: 3`、三卡各一条折线、`ERRORS: []`。

### T3（已完成）：AI 可读今日战报——「今天怎么样」直接问出来

**问题**：战报与上周对比都已是结构化数据，但 AI 助手读不到；用户想问「今天怎么样」
只能自己翻卡片。

**做法**：
- `platformClient` 新增只读工具 `getWorkbenchOverview`，`aiToolSpecs` 增加
  `today_status` 与 `week_compare` 两个只读条目，写进 `actions` 会被剔除。
- 上下文按 code 翻成人话（不把 `updates_only` / `no_products` 这类机读码塞给模型）；
  高光与事件各最多 5 条、对比最多 8 条；上周同日无基准时说「无法对比」，基准为 0 时
  说明「不计算百分比」——**不填空值**，避免模型把「老后端缺字段」误判成「今天什么都没发生」。

**验证证据**
- 5 例新测试（工具表登记、只读工具不进 actions、上下文含战报与上周同日对比、
  零产品话术、他人产品不泄漏）；services 全量回归与 handlers `AI|Ai|Agent` 全绿。
- 真机 `/api/ai/status` 仍只列 9 个写工具（只读工具不进用户可驱动列表）；
  演示环境未配模型，端到端对话无法真机跑，已用 services 层桩覆盖。

### T4（已完成）：新手上手检查表——3 分钟跑通第一声锣

**问题**：能力都齐了，但新用户不知道顺序，也不知道自己卡在第几步。**体检回答「你配的东西
哪里会漏响」（修），检查表回答「还差几步才能听到第一声锣」（走）**，两者语义不同。

**做法**：
- 新增只读接口 `GET /api/onboarding/checklist`，5 步：
  建产品 → 加指标 → 配提醒 → 配渠道 → 锣响过。状态全部由既有数据推导，**不落库、不加埋点**。
- **判定跨全部产品**（任一满足即算通过），落点取最新产品。用「最新产品」当唯一依据，
  产品多了会把已经做过的步骤重新标成未完成。
- 未完成步骤的直达路径按当前数据算：没指标时「配提醒」退回建指标页，
  而不是带用户去一个需要 `metric_id` 的 404 表单。
- 第⑤步的「锣响过」用**真实大屏事件**判定。原计划用 dry-run 成功当证据，但 `DryRunService`
  刻意不写 `MetricReport`、不刷静默期、不落任何记录——试响留不下可验证的痕迹，
  不能充当证据；试响仍可作为这一步的引导动作。
- 停用的提醒/渠道不算数：检查表说的是「能响」，不是「填过」。
- 前端首页最上面一张卡，5 行清单 + 进度 + 「下一步」标记；未完成行整行可点、
  键盘 Enter/Space 可触发；全部完成时收起清单、留一行完成态。
- 接口独立请求、单独失败：失败时整卡不渲染，不把首页拖进错误态；零产品返回完整 5 步全未完成。

**验证证据**
- 后端 6 例 service + 3 例 handler（零产品、路径带 product/metric ID、多产品状态不一致、
  停用配置、他人产品、非 JWT 401）。
- 真机：空用户 200 / `total=5` / `done_count=0` / `next_path=/products/create`、5 步全带 path；
  已完成用户 `all_done=true`（3 产品 / 9 指标 / 27 提醒 / 6 渠道 / 13 事件）。
- 前端 6 例页面测试 + 回归 106 例；Playwright：新用户 `STEPS=5`、进度「已完成 0 / 5 步」、
  点第 2 行跳到 `/scenarios`；完成用户清单收起只剩完成态；390px 无横向溢出；
  截图 `.demo/shots/17-onboarding-new.png` / `18-onboarding-done.png`，`ERRORS: []`。

### 本轮之后仍然缺的（按价值排序）

1. **「值得庆祝」还没有变成「每天固定收到」**：里程碑与战报都在站内，日报摘要有服务与
   定时任务，但**默认没有为新用户打开**，也不会在首页提示「每天几点给你发」。
2. **对比只有「上周同日」一个视角**：用户会问「这一个月怎么样」「今年和去年」；
   周/月粒度的趋势卡（而不是逐指标点开）仍缺。
3. **检查表只覆盖「第一次响」**：响过之后没有「让提醒更聪明」的进阶清单
   （静默期、里程碑档位、目标值），长期价值靠这些。
4. **分享页没有「和上周比」**：外人看不到「比上周好多少」，而这是最能证明价值的一句话。

---

## 七、2026-12-28 迭代：把「看数据」升级为「读结论」——动量、异常解释、每日建议

上一轮末尾的三条「仍然缺的」都在问同一件事：数字有了，但**结论还没有**。
用户看到「今天 3,100 单」仍然要自己判断「这算好还是坏」；看到提醒没响仍然不知道
「这次是不是本来就异常」。这一轮把已有的结构化数据（周对比/战报/事件解释/体检/检查表）
再往上推一层，让产品直接回答三个问题：

**这算好还是坏（异常解释）→ 接下来会怎样（动量预测）→ 我今天最该做什么（每日建议），
并且让 AI 助手与每日摘要读到同一份结论。**

四项全部完成，仍遵守既有红线：只读派生视图、不落库、不新增外部依赖、后端只出
`code + params`（AI 与摘要的中文句由服务层统一渲染，前端按机读码本地化）。

### T1（已完成）：动量预测——每个指标是在加速还是失速、照这样多久到目标

**问题**：战报回答「今天发生了什么」，周对比回答「比上周好还是差」，两者都是**回看**。
真正的决策问题是「动能还在不在」「按这个速度离目标还有多久」。

**做法**：
- 新增 `MomentumService.BuildMomentum(productIDs, now)`，挂在 `/api/workbench/overview`
  的 `momentum` 字段上；`GET /api/workbench/overview` 与首页动量卡同一份数据。
- 只看**按天收盘值**（一天多次上报是同一件事的刷新，用条数当样本会虚高），
  前后各 7 天比较**日均增量**；14 天窗口内至少 8 天有数据才给结论，否则 `no_data`。
- 五态各自诚实：`accelerating` / `steady`（±20% 容忍带）/ `decelerating` / `flat`
  （从来没在涨，不叫失速）/ `no_data`（样本不足，不编预测）。
- 没有目标值不算 ETA；速度为 0/负不预测达成日期——编一个日期比不说更糟。
- 首页动量卡 + 指标详情；无数据时整卡不渲染或给引导，不把首页拖进错误态。

**验证证据**
- 后端 6 类 service 用例（加速/平稳/失速/无数据/ETA/目标无进度）+ handler；
- 前端 `Dashboard.momentum.test.tsx` + `tsc --noEmit`；
- 真机：`/api/workbench/overview` 返回 `momentum has_data`，首页动量卡 8 个指标；
  截图 `.demo/shots/19-momentum-card.png`、`19-momentum-page.png`。

### T2（已完成）：异常放大解释——「跌了/没响」时偏离多少倍、通常意味着什么

**问题**：提醒没响时用户第一反应是「坏了」。但大多数情况是**这次变化本来就小**，
或**这次大到异常**。事件页只有「涨了 +3」和「没匹配」，读者要自己算「这算大还是小」。

**做法**：
- 新增 `AnomalyService.BuildAnomaly(event)`：取该指标**过去 30 天同向变化**作基线
  （中位数 + MAD 稳健标准差），算 `ratio` 与 `zscore`。
- 四种结论：`spike`（≥3 倍）、`lower_than_expected`（≤1/3）、`typical`、
  `insufficient_history`（样本 < 8，明确说样本不够）。
  基准为 0 时不给 ratio；`change <= 0` 返回 `not_applicable`。
- 字段名用 `baseline`（不是 `typical`）：前端/文档/AI 必须叫同一个名字。
- 措辞红线：不把「数据源异常」写成确定事实，前端一律「可能是」。
- 收件箱、事件列表、事件详情三处展示；次级灰字，不抢事件本身的注意力。

**验证证据**
- 后端 8 例（含**基准为 0** 用例）；前端 `Inbox.test.tsx` + `EventList.test.tsx` 28 passed；
- 真机：`GET /api/inbox/events` 返回
  `{"code":"spike","change":1200,"baseline":9,"ratio":133.33}`、
  `lower_than_expected`、`insufficient_history` 三种；
  页面文本「平时一次大约 +9，这次 +1,200（约 133.3 倍），比平常异常得多」；
  截图 `.demo/shots/20-anomaly-inbox.png`、`20-anomaly-events.png`，`ERRORS: []`。

**踩过的坑**：`MetricReport.Change` 的列名在演示库（MySQL）叫 `change`，是关键字。
把 `change > 0` 直接写进 `Where` 字符串，SQLite 能过、MySQL 报 1064。
改用 `clause.Gt{Column: clause.Column{Name: "change"}}`。

### T3（已完成）：每日可执行建议——把体检/检查表/动量合成一张待办

**问题**：三份结论各自正确，但用户打开首页面对三张卡、十几条信息，真正的问题是
「我今天该做什么」。

**做法**：
- 新增 `AdviceService.BuildToday(userID, now)` → `GET /api/advice/today` +
  `/api/workbench/overview` 的 `advice_today` 字段。
- 每条建议必须**可追溯**（体检 issue / 检查表未完成步骤 / 动量结论），追溯不到就丢弃。
  体检来源**直接复用体检机读码**（`broken_channel` 等），不自造别名。
- 优先级：能让提醒永远不响/收不到的最前（渠道 1）→ 上手步骤 2 → 动量 3 → 里程碑/目标 4。
- 空态是**正面结论** `all_clear`（「今天该配的都配好了」），不是空数组。
- 最多 5 条 + `more` 计数；每条都有 `path`，没有入口的建议不给。
- 首页建议卡：可点行直达修复页；同渠道类建议带产品名区分。

**验证证据**
- 后端 7 例（渠道故障/未完成检查表/失速/临近里程碑/全绿/零产品/超限）；
  前端 `Dashboard.advice.test.tsx` 5 例；
- 真机：`/api/advice/today` → `has_advice total=2`，两条 `priority=1 broken_channel`；
  Playwright 卡片渲染 2 行、点第一条跳到 `/products/36/notifications`；
  截图 `.demo/shots/21-advice-card.png`、`21-advice-page.png`、`21-advice-jump.png`。

### T4（已完成）：AI 与日报读同一份结论——三处说同一句话

**问题**：动量与建议如果只在首页有，AI 助手和每日摘要仍然各算各的（或根本不提），
用户会发现「首页说失速，日报说平稳」。

**做法**：
- AI 工具表新增两条**只读**工具：`momentum_status`、`advice_today`（不进
  `WritableTools()`，写进 actions 被 `precheckAction` 拒绝）。
- `aiGateway.getWorkbenchOverview` 补解析 `momentum` / `advice_today`，
  老后端缺字段时**不回填 nil**（避免误说「今天没有动量」）。
- 上下文 `todayStatusLines` 追加「动量预测」「今日建议」两段，翻成人话。
- 服务层新增 `MomentumSentence` / `AdviceSentence`（中文句），**AI 上下文与日报共用**；
  前端仍按 `title_code` 本地化。
  `onboardingStepCN` 与前端 `dashboard.adviceStep*` 文案逐字对齐。
- `DigestService` 复用 `NewMomentumService()` / `NewAdviceService()`（**同源**），
  摘要追加「动量：…」「今天建议：…」两段；建议按 `product_id` 过滤，用户级建议
  （上手检查表）不往每个产品日报里各塞一遍。

**验证证据**
- 新增 7 例：工具登记、只读剔除、上下文含动量/建议（并断言机读码不进上下文）、
  摘要与首页**逐字同源**、样本不足写「样本不够」、网关 httptest 解析两例；
- 全量回归 `go test ./internal/services/ ./internal/handlers/ -count=1`
  → `ok 20.038s` / `ok 181.256s`；前端 `tsc --noEmit` 0 错误，相邻页面用例 10 passed；
- 真机：`/api/products/36/digest/preview` 输出
  「动量：「开放平台」的「今日调用量」最近没有增长（日增 0次/天）。」
  「今天建议：「开放平台」的通知渠道最近发送失败，提醒等于没接——先去修渠道。」
  与 `/api/workbench/overview` 的 `advice_today` 一致。
- AI 侧：演示环境未配模型（`POST /api/ai/plan` 返回 `AI 助手未启用`），端到端对话无法
  真机跑；改用 services 层桩 + `httptest` 真实网关解码路径覆盖，「上下文含动量/建议」
  「网关不丢字段」「老后端不回填 nil」均有独立用例。
  截图 `.demo/shots/22-t4-home-full.png`（首页动量卡 + 建议卡同屏渲染，`ERRORS: []`）。

### 本轮之后仍然缺的（按价值排序）

1. **动量只看 14 天窗口**：没有「月度趋势」和「季度对比」，长周期失速会被短期波动掩盖。
2. **建议只覆盖「配置类 + 动量类」**：还没有「内容/运营建议」（比如「今天适合发一条
   战绩推文」），那需要 AI 写文案能力，与只读事实分离。
3. **AI 上下文里的动量只取前 5 条**：产品多时后面的指标不进上下文，AI 可能漏看。
4. **日报建议段只取前 3 条**：超出的建议用户仍要回首页看。

## 八、2026-12-28 迭代（第二轮）：把「有用」变成「每天都会用」——日报默认开、分享有参照、月度有结论、提醒变聪明

上一轮（第七节）解决了「读结论」，但结论还得靠用户自己去翻：日报要手动配、分享页只有绝对值看不出好坏、
月尺度没有结论、提醒响过之后也不会变聪明。这一轮四件事都指向同一个判断标准——**用户不做任何配置动作，
价值也会自己找上门**。四项全部完成，仍只读派生视图、不落库、不新增外部依赖。

### T1（已完成）：日报成为默认体验——建议卡上一个按钮，首页能先看一眼

**问题**：每日摘要是留存锚点，但要用户自己去通知渠道里一个个勾 `digest_enabled`，
等于没接。用户看不到摘要长什么样，也不会主动去开。

**做法**：
- `AdviceService` 新增结论码 `digest_off`（`advice_service.go:57`）：产品**有启用渠道**
  但没有任何渠道开摘要时出这条建议，带 `path=/products/:id/notifications` 与
  `params.channels`（渠道数）。
- 一次性动作 `AdviceActionEnableDigest`（`advice_service.go:69`）→ 新接口
  `POST /api/products/:id/digest/enable`（`digest_handler.go:32`）：给该产品**所有启用渠道**
  打开 `digest_enabled` 并统一默认 `09:00`，返回 `enabled/already_on/digest_time`，
  第二次调用不再重复改（幂等）。
- 首页建议卡：点该行就地开启并刷新为「每天 09:00 发给 N 个渠道」；另给
  「看看昨天的摘要长什么样」入口，先看 `GET /api/products/:id/digest/preview` 的真实摘要，
  不落库、不发送。

**验证证据**（真机，游客 JWT，`127.0.0.1:58306`）
- 先把产品 38 的 `product_notifications.digest_enabled` 置 0：
  `GET /api/advice/today` → `total 2 codes ['digest_off','zero_cooldown']`，
  digest 行 `path=/products/38/notifications params.channels=2`；
- `POST /api/products/38/digest/enable` → `{"digest":{"product_id":38,"enabled":2,"already_on":0,"digest_time":"09:00"}}`；
  再调一次 → `enabled:0, already_on:2`（幂等）；
- 再查 `GET /api/advice/today` → `total 1 codes ['zero_cooldown']`（digest_off 消失）。
- 前端 `Dashboard.advice.test.tsx` 覆盖点击开启、刷新文案、预览入口；
  Playwright 首页 `ERRORS: []`。
- 截图（元素级，避免整页长图）：

[![首页建议卡：digest_off 行 + 昨日摘要预览入口](assets/roadmap-2026-12-28/t1-home-advice.png)](assets/roadmap-2026-12-28/t1-home-advice.png)

### T2（已完成）：分享页加「和上周比」——外人一眼看到在变好

**问题**：分享页给外人看，但只有「今天 3,100 单」这种绝对值。外人不了解业务量级，
看不出这是好还是坏；而内部用户知道「上周同日是 2,800」，差别就在这一句。

**做法**：
- `ShareCard` 新增 `week_compare`（`share_service.go:81`），四字段
  `{has_baseline, last_week, current, percent}`；**无基准时 `has_baseline=false` 且
  `percent=null`，绝不写 0%**（0% 会被读成「没变化」，那是错结论）。
- 上周同日为 0 的情况单独处理：有基准但无法算百分比时只显示数值。
- 整页顶部一句产品级结论（`summary.code`：`better` / `worse` / `flat` / `no_baseline`），
  卡片级补充「比上周同日 +X% / -X% / 上周同日还没有数据」。

**验证证据**
- 后端 `share_service_test.go` 覆盖有基准/无基准/上周同日为 0 三态；
- 真机 `GET /api/products/38/share` → `summary={'code':'no_baseline'}`，
  4 个指标均 `{'has_baseline': False, 'last_week': 0, 'percent': None}`；
- Playwright `/share/38`：页面文本含「上周同日」、`出现 0%: false`、`ERRORS: []`。

[![分享页：上周同日对比 + 整页结论](assets/roadmap-2026-12-28/t2-share-week-compare.png)](assets/roadmap-2026-12-28/t2-share-week-compare.png)

### T3（已完成）：月度趋势——这个月比上个月怎么样

**问题**：战报看日、周对比看周，没有月尺度结论。运营复盘、对外汇报问的都是
「这个月比上个月强吗」，而日尺度噪声大、周尺度太短。

**做法**：
- 新增 `MonthTrendService.BuildMonthTrend(productIDs, now)`（`month_trend_service.go`），
  挂在 `GET /api/workbench/overview` 的 `month_trend` 字段（`workbench_handler.go:255`）。
- 按自然月取「本月至今」与「上月同期」（同上一天数），每个指标给
  `{metric_name, current, last_month, change, percent, direction}`；
  上月同期无数据 → 该行 `direction=no_baseline`，不给百分比。
- 结论码 `has_data` / `no_data`；全无基准时前端整卡不渲染，不把首页拖进空态。
- 一句话结论按 up/down 计数分档（全部更高 / 有升有降 / 基本持平 / 全无基准）。

**验证证据**
- 后端 `month_trend_service_test.go` 覆盖有基准/无基准/下降/持平四类；
- 真机 `GET /api/workbench/overview` → `overview.month_trend.code='has_data'`、
  `compared_count=6`，首条 `{'metric_name':'今日调用量','current':18533,'last_month':13203.56,'percent':40.36,'direction':'up'}`；
- 前端 `Dashboard.month.test.tsx`（含全无基准不渲染）；Playwright 首页
  「本月 vs 上月」「上月同期」均在页面文本中，`ERRORS: []`。

[![首页月趋势卡：6 个指标全部比上月同期更高](assets/roadmap-2026-12-28/t3-month-trend.png)](assets/roadmap-2026-12-28/t3-month-trend.png)

### T4（已完成）：提醒进阶清单——响过之后让提醒更聪明

**问题**：上手检查表只覆盖「第一次响」。响过之后，四条能显著改善体验的进阶项
（静默期、里程碑档位、目标值、多指标对比卡）没有任何地方提示。
更糟的是体检**已经算出了 `zero_cooldown`**（提醒没有静默期），但建议层把它**静默丢弃**——
因为当时「进阶」还没进建议体系。

**做法**：
- 新增 `AdvanceChecklistService.BuildWithReport(userID, now, healthReport)`（
  `advance_checklist_service.go`），四步固定顺序 `quiet_period → milestone_tier →
  target_value → compare_widget`，每步给 `done / path / params`；一次只催**当前那一件**
  （`next_step` 单一），全做完给 `all_configured` 正面结论。
- **静默期这一步的事实来源就是体检的 `zero_cooldown`**，不在进阶服务里另写一套判定
  （避免同一件事两处口径）；为此 `HealthIssue` 补了 `AlertID` / `AlertName`（
  `health_check_service.go`），让建议能直达**那一条**提醒的编辑页
  （`/products/:pid/metrics/:mid/alerts/:aid/edit`）。
- 建议层：`AdviceZeroCooldown = HealthZeroCooldown`（复用机器码）、优先级
  `advicePriorityAdvanced=4`（`advice_service.go:66`、`:88`）；`all_configured`
  只在**完全没有建议**时作为结论行（`out.Code` 仍是 `all_clear`，保持既有契约）。
- 新接口 `GET /api/onboarding/advanced`（`advance_checklist_handler.go`）给
  检查表页/AI 用；建议层只把「非静默期的那一步」转成建议，静默期由体检建议覆盖，不重复催。
- **补上前端落点**：进阶清单第一步把人送到提醒编辑页，但这一页此前**只读不写**
  `cooldown_minutes`（后端 `MetricAlert` 早有该列、`UpdateAlert` 也在写，
  前端表单里根本没有这个字段）。这一步「直达」会落到一个没有静默期输入框的页面，
  等于没说。现在新建/编辑两处都加了「静默期（分钟）」输入（0 = 不静默，
  上限 10080 分钟=7 天），新建提醒默认 30 分钟——高频同步下「任何增长」型提醒
  不至于每 5 分钟响一次。

**验证证据**
- 后端 7 例：`advance_checklist_service_test.go`（零静默期排第一且路径带 alertID、
  下一步是里程碑、全部配好、无产品）+ `advance_checklist_handler_test.go`
  （需 JWT/零静默期/all_configured）+ `advice_service_test.go`
  （`TestAdviceAdvancedCooldown`、`TestAdviceAllConfigured`，`TestAdviceAllClear`
  改为进阶四项全做完后断言 `all_configured`）；
- 前端 `Dashboard.advice.test.tsx` 11 passed（零静默期可点直达、其余三步都可点、
  `all_configured` 正面结论）；`AlertEdit.handlers.test.tsx` 新增 2 例
  （回填 `cooldown_minutes=30` 并 PUT 回去、清空后提交 `0` 而不是 `undefined`）；
  `AlertCreate.handlers.test.tsx` 断言新建默认带 `cooldown_minutes: 30`（34 passed）；
- 真机：
  - `GET /api/advice/today` → `zero_cooldown`，`params={alert_name:'每涨就响', metric_name:'演示仓库 Stars'}`，
    `path=/products/38/metrics/99/alerts/282/edit`；
  - `GET /api/onboarding/advanced` → `next_step=quiet_period 1/4`；把该提醒静默期
    设成 30 后再查 → `next_step=milestone_tier 2/4`（进阶清单确实在往前走）；
  - Playwright 点建议行 → 真实跳到 `/products/38/metrics/99/alerts/282/edit`，
    页面 `label=静默期（分钟）`、`value=0`、提示文案 =
    「两次提醒的最小间隔，避免高频同步下反复响；0 表示不静默」；
    填 30 → 点「更新提醒」→ `GET /api/alerts/282` 回读 `cooldown_minutes=30`；
    再还原为 0 → 建议卡重现该条。

[![提醒编辑页新增静默期字段（0 表示不静默）](assets/roadmap-2026-12-28/t4-cooldown-field.png)](assets/roadmap-2026-12-28/t4-cooldown-field.png)

### T5（已完成）：真机验收、顺手修掉的真 bug、可点击的交付

**做法**：三个页面真实跑一遍 Playwright（首页 / 提醒编辑 / 分享页），
四个接口真实打一遍，把结论与证据落进本文档，再分仓推送。

**顺手修掉的真实 bug**：`AlertEdit.tsx` 里语音列表请求写成了
`await fetch('${API_URL}/voice-types')`——单引号让模板不生效，请求打到前端静态站点
拿回一页 HTML，再由 `response.json()` 抛 `Unexpected token '<'`。这就是上面 T4 截图里
语音下拉为空、控制台报错的来源。改为反引号后加了一条回归用例
（断言请求含 `/api/voice-types`、不含字面量 `${API_URL}`，并验证把该行改坏会让 3 例变红）。

**验证证据**
- Playwright 三页：`[home] 建议卡标题 true / 月趋势 true / 日报预览入口 true / 静默期建议 true`、
  `[alert-edit] 打开 true`、`[share] 上周同日行 true / 出现 0% false`、`ERRORS: []`；
- 后端全量回归 `go test ./internal/services/ ./internal/handlers/ -count=1` 与
  前端 `npx tsc --noEmit`、`npx vitest run` 相关页面用例全绿；
- 上述截图来自演示环境（游客账号，产品 36/37/38），可在
  `http://192.168.1.83:58307` 复现。

### 本轮之后仍然缺的（按价值排序）

1. **日报「发了没发」仍不可见**：开了摘要后，用户看不到昨晚那次发送成功没成功，
   失败也不会回来找他（渠道健康只在通知页）。
2. **月趋势只有「同比上月」，没有长期曲线**：三个月以上的趋势、季度复盘仍要自己算。
3. **进阶清单只覆盖四条**：提醒的「分组/暂停/换渠道」这类更进一步的组织能力没有引导。
4. **静默期只有全局单值**：没有「按小时段静默」（比如夜间不响）。
