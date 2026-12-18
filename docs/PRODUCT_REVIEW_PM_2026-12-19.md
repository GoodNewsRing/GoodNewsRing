# 产品经理视角的产品审查（2026-12-19）

本文不重复功能盘点，只回答一个问题：**这个产品现在提供多大价值，以及怎么做才能提供更大的价值。**
每条判断都对着代码核过，附文件与行号；没有核到的不写。

前置：`docs/PRODUCT_VALUE_VS_GITHUB_ACTIONS_2026-12-18.md` 已论证「只做 GitHub 监控没有价值」，
本文在此基础上做产品层审查，不重复该结论。

---

## 一、一句话结论

**这个产品的工程完成度远高于产品完成度。**

它有 38 个通知渠道、136 个内置音效、12 个接入场景、53 个 MCP 工具、三级 Token、租户隔离、
AI 助手——这些是「能做过的事」，不是「有人愿意持续用的事」。

真正决定价值的三条链路，现在都是断的：

| 链路 | 现状 | 影响 |
| --- | --- | --- |
| **被理解** | 首屏就把自己定义成「指标平台」，与 GitHub Actions、Grafana、各种监控工具同台比价 | 用户看不出差异，转化靠运气 |
| **被留下** | 配好之后**没有任何「明天还要回来」的理由**；没有日报、没有目标、没有未读收件箱 | 一次性配置型产品，配完即流失 |
| **被传播** | 大屏免登录可分享，但**没有导出、没有分享卡、没有对外可见的成果页** | 增长只能靠人工推广 |

结论：**下一步不该再加指标类型或通知渠道，该补「留存」与「被理解的入口」。**

---

## 二、用户旅程审查：五处断点

按真实使用路径走一遍，标出每一处会让用户放弃的地方。

### 2.1 首访 → 首个价值（激活）

**断点 A：没有引导，先给一张空看板。**
新用户登录后进入 `/dashboard`（`App.tsx:128`），看到的是零产品的空态。
产品列表页的空态确实把「一键接入」放在显眼位置（`Products.tsx:300`），这是好的；
但用户必须先**知道要去产品列表页**。而首页仪表盘的空态只有 `Empty` 文案
（`Dashboard.tsx:257/312/373`），没有把用户推向 `/scenarios`。
没有 onboarding、没有 step 指引、没有「3 分钟接入第一个指标」的路径
（全库无 onboarding/guide/tour 相关实现）。

**断点 B：配置完成的那一刻，没有「成功感」的落点。**
场景应用会返回 `webhook_url` / `dashboard_url`（`scenario_service.go:ScenarioResult`），
场景结果卡上也确实有「发一条测试微信」按钮（`ScenarioGuide.tsx:221` → `POST /notifications/:id/test`），
这部分已经做了。但**测的是「渠道能不能发出去」，不是「这条增长会不会触发它」**：

- 已有 `POST /api/screen-events/products/:id/test`（`screen_event_handler.go:259`），
  但它只调用 `CreateScreenEvent` 直接造一条事件，**不经过提醒求值，也不扇出外部通知**
  （不走 `ReportMetric` → `dispatchReport` → `NotificationEvaluator`）；
- 前端全库没有任何地方调用这个接口。

所以用户仍然无法验证完整链路「上报 → 命中提醒 → 大屏响 → 通知发出」。
第一次真实增长可能在几天后——这中间没有任何正反馈。

**断点 C：大屏是「第二屏」，不是「第一屏」。**
大屏在 `/products/:id/dashboard`（公开路由，`App.tsx:133`），入口在产品详情页的按钮
（`ProductDetail.tsx:317`）。这本身没问题，但大屏是**这个产品最不可替代的东西**
（会议室电视、免登录、实时推送），却被藏在二级页面里。

### 2.2 回来（留存）—— 这是最严重的问题

**断点 D：没有任何「每日回来的理由」。**

- 没有日报/周报：全库无 digest/daily summary 实现。
- 没有目标值：指标没有 target 字段，大屏与详情页都只有当前值和变化量，
  **看不到「离目标还有多远」**（`metric.go` 无 target；`ProductDashboard.tsx` 无 progress）。
- 没有统一的「收件箱」：站内消息表只用于邀请（`MessageTypeProductInvitation`），
  系统消息类型 `MessageTypeSystem` 定义了但**没有任何发送方**；
  外部通知不会进站内消息（`notification_evaluator.go` 不写 Message）。
- 事件未读只在产品维度统计（`ScreenEventService.GetEventStats`），没有跨产品的未读入口。

结果：用户配完一次，除非自己想起来打开，否则不会再回来。**这是配置型产品的经典死法。**

### 2.3 团队协作（扩展）

**断点 E：通知是「单指标」模型，团队视角缺失。**
`ProductNotification.MetricID` 是单个指针字段（`product_notification.go:80`），
一个通知只能绑一个指标。团队真实需求是「这个产品所有异常都发到这个群」，
现在要为每个指标各建一条通知。新增指标时也不会自动继承已有通知。

另外，产品之间没有分组/标签能力（`product.go` 无 tag，
`Metric` 也无分组），产品一多（演示环境就建了 14 个），列表页就是一堆平铺卡片。

---

## 三、价值缺口：按「投入产出」排序

下面六条是**我认为最该补的**，按「单位成本带来的价值」排序。
每条都给了现状证据、具体做法、验收标准。

### P0-1：一次性「试响」闭环（成本最低，收益最高）

**问题**：用户配置完，无法验证它真的会响。

**做法**：场景应用完成后、提醒创建完成后，给一个「现在就试一下」按钮，
后端造一次真实上报（`POST /metrics/:id/report`），走完整链路
（事件 → 动作 → 大屏 WebSocket → 通知渠道），前端同时展示：
- 大屏上真的闪一下、响一声（前端 `runActions`）
- 通知渠道真的收到一条（`/notifications/:id/test` 已有）
- 事件列表多一条带 `trigger_detail` 的记录

**为什么这是 P0**：它把「配置」变成「亲眼看见」。这是这一个产品最强的说服点，
也是唯一不需要新产品设计就能做的（所有接口都已存在）。

**验收**：新用户从进入场景页到「听到锣声 + 微信收到消息」不超过 3 分钟。

### P0-2：每日/每周摘要（留存锚点）

**问题**：配完就没有回来的理由。

**做法**：新增定时任务类型 `ai_digest`（`scheduled_task.go` 已有 4 种类型，加第 5 种），
每天固定时间生成一条摘要，包含：昨日变化最大的指标、触发了哪些事件、被静默期抑制了几次、
通知渠道是否健康。可选推送到已有 38 个渠道中的任意一个（包括邮件）。

**成本说明**：AI 版可直接复用 `AIChat` 与 `ai_usage_logs`；
纯规则版（不调模型）也能做，且更稳定——**建议先做规则版**。

**验收**：用户第二天打开邮箱/企业微信，能看到一条「你的产品昨天涨了 12 个 Star」的消息。

### P0-3：目标值与进度（把「数字」变成「目标」）

**问题**：只有当前值和变化量，没有「离目标多远」。这是产品/运营最关心的语义。

**做法**：`Metric` 增加 `TargetValue` 与 `TargetDate` 字段；
大屏与指标卡展示进度条与「还差 N」；触发条件增加 `target` 类型
（跨过目标值时提醒，边沿触发逻辑已有 `compare` 可直接复用）。

**验收**：大屏上能直接看到「Star 1,234 / 目标 2,000，还差 766」。

### P1-1：能力体检（配置质量，直接减少「配完就不响」）

**问题**：配完不等于能响。当前能查到的「坏配置」至少有：
- 提醒静默期默认 0（`metric_alert.go:26`），GitHub 每 5 分钟同步一次，
  「任意增长」提醒会每 5 分钟响一次 → 用户很快关掉它；
- 产品从未测过通知渠道（`availability = unknown`）；
- 产品绑了仓库但没有 GitHub 指标；
- 指标长期无上报数据。

**做法**：一个只读的「体检」接口 + 首页卡片，列出问题清单与一键修复链接。
规则可测试、可解释，**不需要 AI**（AI 版可作为措辞增强，见
`docs/AI_CAPABILITY_ROADMAP_2026-12-18.md` 场景 4）。

### P1-2：跨产品统一收件箱

**问题**：事件散在各产品页，用户没有「一进来就知道今天发生了什么」的地方。

**做法**：复用 `ScreenEvent`，在首页做一个跨产品的「未读事件 + 最近事件」聚合，
点击直达对应产品大屏。`MessageTypeSystem` 已有枚举但无发送方，
可以顺手把「渠道连续失败」这类系统告警写进站内消息。

### P2-1：导出与分享（传播）

**问题**：没有导出（全库无 CSV/Excel 导出），没有对外分享卡。

**做法**：指标历史导出 CSV（一个接口即可）；大屏提供「分享卡」生成
（当前指标快照渲染成图片或公开的只读页面）。这是自然增长的最低成本手段。

---

## 四、明确不该做的事（PM 视角的取舍）

1. **不要再增加通知渠道。** 已有 38 个，边际价值接近 0。缺的是「知道哪个坏了」而不是「再多一个渠道」。
2. **不要再扩 GitHub 事件类型。** 与 Actions 重合区，投入产出最低。
3. **不要把 AI 做成聊天机器人。** AI 的差异化在「解释为什么没响」「诊断渠道」「写文案」，
   这些依赖平台侧数据；泛化聊天不构成价值。
4. **不要做多租户 SaaS 的计费体系。** 当前是自托管 + 游客演示的形态，
   在留存链路没打通前做计费是顺序错误。

---

## 五、一个具体的 30 天执行建议

| 周 | 做什么 | 验收 |
| --- | --- | --- |
| 1 | P0-1 试响闭环 + 首页空态指向场景页 | 新用户 3 分钟内听到锣声、收到一条真实通知 |
| 2 | P0-3 目标值与进度（数据模型 + 大屏 + 触发条件） | 大屏显示「x / 目标 y，还差 z」 |
| 3 | P0-2 规则版每日摘要（不依赖 AI） | 次日收到一条摘要推送 |
| 4 | P1-1 能力体检 + P1-2 统一收件箱 | 首页能一眼看出「哪个产品配坏了」 |

这四项都不需要新的技术选型，全部可以基于现有接口与表结构完成。

---

## 六、一句话回答「如何提供更大的价值」

**把「配置一次就结束」变成「每天都想打开看一眼」。**
产品现在已经把「增长发生的那一刻」做得很好——音效、大屏、38 个渠道。
缺的是让这一刻**再次发生、被别人看见、并且值得回来**。

具体到动作：先做「试响」（证明它会响），再做「摘要」（给回来的理由），
再做「目标」（让数字有意义）。

---

## 七、迭代记录

### 2026-12-19：P0-1 试响闭环已落地

**做了什么**

- 新增 `POST /api/metrics/:metric_id/dry-run` 与 `POST /api/products/:id/dry-run`
  （`internal/services/dry_run_service.go`、`internal/handlers/dry_run_handler.go`）。
- 前端新增 `DryRunDrawer`（`GoodNewsRingWebPage/src/components/DryRunDrawer.tsx`），
  接入指标详情页「试响」按钮与场景结果页「试响：现在涨一次看看」。

**关键取舍（三条，都是「不产生副作用」）**

1. **不写 `MetricReport`**。试响不是真实上报：写进去会污染历史曲线，并让下一次真实
   上报的变化量基准错掉。
2. **不刷新静默期**。否则用户试响一次，之后 30 分钟内的真实增长会被静默——
   试响把真提醒关掉了。测试 `TestDryRunDoesNotWriteReportsOrTrigger` 直接验证
   「试响后立刻真实上报，提醒仍然会响」。
3. **外部通知默认只渲染不发送**。试响不该消耗渠道额度、也不该在用户只想看看时
   真把消息发到群里。前端请求体显式带 `send_notifications: false`，
   单测锁死了这条契约；用户显式切换后才真发。

**与正式链路的关系**：触发判定、动作生成、播报变量替换、通知内容渲染全部复用正式代码
（`getAlertPlansForMetric` 同源的 `MetricAlertService.CheckTriggerCondition`、
`models.ActionFromAlert`、`NotificationEvaluator.CheckTriggerCondition/renderNotificationContent`），
只在「静默期」与「是否落库」两处有意分叉，避免预览与真实行为漂移。

**验收证据**

- 后端 `TestDryRun*` 5 例全过（命中、不落库/不占静默期、通知只渲染、未配置告警、禁用指标拒绝）。
- 前端 `DryRunDrawer.test.tsx` 2 例全过（默认只预览、未配置时展示警告）。

**仍未覆盖**：场景结果页目前只用 `metric_ids[0]` 做试响；多指标场景（如 5 个 GitHub 指标）
还是一次只试第一个。后续可改成产品级试响或指标下拉。

### 2026-12-19：P0-3 目标值与进度 / P0-2 每日摘要 / P1-1 配置体检已落地

**P0-3 目标值**
- `Metric` 新增 `target_value` / `target_date`；产品详情与大屏返回
  `progress_percent` / `remaining`，口径统一在 `calculateTargetProgress`
  （未设目标 0、超过目标封顶 100、负值钳 0）。
- `UpdateMetric` 改为全量字段写入：原先 `model.Updates` 只写非零值，
  导致「清空目标」永远存不进去（回归测试 `TestUpdateMetricKeepsAndClearsTarget`）。
- 修掉一个真实缺陷：大屏 WebSocket 实时更新时直接展开旧指标对象，
  `progress_percent`/`remaining` 停在上一次的值，进度条不会动。
- 「跨过目标时提醒」不需要新条件类型：已有 `compare(gt)` 就是边沿触发。

**P0-2 每日摘要**
- 复用产品已有通知渠道（`ProductNotification.digest_enabled/digest_time`），
  不新建「摘要渠道」体系。
- `DigestService` 纯规则生成：逐个指标算「昨天最后一次 vs 之前最后一次」的差值
  （不是数上报条数）、统计触发/被静默期挡下次数、坏渠道数，大数字带千分位。
  零模型依赖——模型没配也不会让留存链路断掉。
- 新任务类型 `daily_digest` 每分钟扫 `HH:MM` 到点配置：无状态自愈，
  用户改时间下一分钟生效。
- `GET /products/:id/digest/preview` 让用户在开启前先看到内容。

**P1-1 配置体检**
- `HealthCheckService` 六条规则：无提醒、无通知渠道、渠道从未测试、
  渠道最近失败、提醒无静默期（高频同步下会刷屏）、指标 7 天无数据、
  绑了仓库却没有 GitHub 指标。每条都带 `fix_path` 直达修复入口。
- 首页新增「配置体检」卡片（分数 + 清单 + 一键修复），失败时降级为空清单。

**验证证据**
- 后端：`TestDryRun*`、`TestBuildDigest*`、`TestHealthCheck*`、
  `TestUpdateMetricKeepsAndClearsTarget`、`TestCalculateTargetProgress` 全过；
  services/handlers 全量回归通过。
- 前端：`tsc` 通过；DryRunDrawer / Dashboard / ProductNotifications / MetricCard 用例通过。
- 演示栈真实验证：试响 200 且 reports 与 `last_triggered_at` 不变；
  摘要预览输出「GitHub Stars ↑ 10个（1,610 → 1,620个）」；
  体检查出 4 条问题且每条带 fix_path。

### 2026-12-19：P1-2 跨产品统一收件箱已落地

- `GET /api/inbox/events` / `PUT /api/inbox/read-all`
  （`screen_event_service.go` 的 `GetUnreadEventsForUser` / `MarkAllEventsReadForUser`）。
- 归属过滤在 SQL 里完成：只查「用户是所有者或成员、且同租户」的产品；
  「全部已读」也只影响自己的产品（`TestUnreadInboxIsScopedToOwnProducts` 直接验证
  别人的事件保持未读）。
- 前端新增 `/inbox` 页面与导航项：跨产品列出未读事件，每条显示命中提醒与
  `trigger_detail` 判定位（fired / cooldown / not_matched），并提供
  「打开大屏」「问 AI」两个直达动作。

至此 PM 建议里的四项 P0/P1 全部落地：试响闭环、每日摘要、目标值与进度、
配置体检、统一收件箱。剩余为 P2-1 导出与分享，以及原文档里的 30 天表之外的项。

### 2026-12-19：首页空态指向接入 + P2-1 指标历史导出已落地

- 首页「暂无指标数据」空态不再只有一句话，加了「一键接入第一个指标」主按钮，
  直达 `/scenarios`（修掉「新用户不知道要去哪」的旅程断点）。
- `GET /api/metrics/:metric_id/history.csv?days=N` 导出 CSV；按 RFC 4180 转义
  用户可控文本（单位里的逗号/引号/换行），数值列不带千分位。
- 实测发现并修掉一个真实缺陷：无 BOM 的 UTF-8 CSV 在 Excel 里中文单位会乱码，
  现补 UTF-8 BOM（`\ufeff`），双击打开即可正确显示。

---

## 八、本轮迭代交付总览（2026-12-19）

| # | 能力 | 后端 | 前端 | 关键取舍 |
| --- | --- | --- | --- | --- |
| P0-1 | 试响闭环 | `dry_run_service.go` / `POST /metrics/:id/dry-run`、`/products/:id/dry-run` | `DryRunDrawer`、指标页与场景结果页入口 | 不写上报、不占静默期、通知默认只渲染 |
| P0-2 | 每日摘要 | `digest_service.go`、`daily_digest` 任务、`/products/:id/digest/preview` | 通知高级配置里的开关 + 预览 | 纯规则（不依赖 AI）；复用已有渠道，不新建渠道体系 |
| P0-3 | 目标值与进度 | `Metric.target_value/target_date`、统一 `calculateTargetProgress` | 指标卡进度条、编辑页目标字段、实时重算 | 不新增触发类型，复用 `compare(gt)` 边沿触发 |
| P1-1 | 配置体检 | `health_check_service.go`、`/health-check` | 首页体检卡片 + 一键修复 | 规则可测可解释，AI 只做措辞增强 |
| P1-2 | 统一收件箱 | `GetUnreadEventsForUser`、`/inbox/events`、`/inbox/read-all` | `/inbox` 页面 + 导航项 | 归属过滤在 SQL 完成；全部已读只影响自己的产品 |
| P2-1 | 导出 CSV | `GET /metrics/:id/history.csv` | 指标页导出按钮 | RFC 4180 转义 + UTF-8 BOM（Excel 中文不乱码） |

**顺带修掉的真实缺陷**（都是联调中暴露的，不是臆测）：

1. 大屏 WebSocket 实时更新时进度不重算，进度条停在上一次的值。
2. `UpdateMetric` 用 `model.Updates` 只写非零值，「清空目标」永远存不进去。
3. 默认定时任务每次进程启动被软删重建，任务表随重启无限增长
   （演示库实测积累 5 条 `daily_digest`）——已收窄清理范围并加回归测试。
4. 指标编辑页目标文案用了字面中文，触发项目 i18n 硬编码规则——已改翻译 key。
5. CSV 无 BOM 时 Excel 打开中文单位乱码——已补 BOM。

**验证口径**：后端 `go build` / `go vet` / 全仓 `go test`；前端 `tsc --noEmit` +
`vitest` 全量；演示栈逐项真实请求（试响 200 且无副作用、摘要输出差值、
体检清单、收件箱跨产品、CSV 带 BOM 与真实数据、大屏进度字段）。
