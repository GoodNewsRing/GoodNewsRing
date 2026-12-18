# 事件触发器与执行器设计

本文描述「指标变化 → 是否触发 → 执行哪些动作」这条链路的契约，以及 2026-12-12
这一轮审查后的收敛结果。代码位置：

| 层 | 位置 |
| --- | --- |
| 触发条件求值 | `internal/models/metric_alert.go` — `TriggerCondition.Evaluate` / `models.EvaluateTriggerCondition` |
| 上报入口与分发 | `internal/services/metric_service.go` — `ReportMetric` / `DispatchMetricReport` / `dispatchReport` |
| 事件落库与广播 | `internal/services/screen_event_service.go` — `recordAndBroadcast` / `applyPlansToEvent` |
| 外部通知（渠道） | `internal/services/notification_evaluator.go` — `EvaluateAndSend` |
| 客户端执行器 | `GoodNewsRingWebPage/src/utils/audioPlayback.ts` — `runActions` |
| 大屏接线 | `GoodNewsRingWebPage/src/pages/ProductDashboard.tsx` — `handleScreenEvent` / `handleMetricUpdate` |

## 一、两段式契约

1. **触发器（决定是否触发）**
   `models.TriggerCondition` 是唯一实现。指标提醒（`MetricAlert.TriggerCondition` 的 JSON）
   与产品通知（`ProductNotification.TriggerType/TriggerThreshold`）都折成它再求值，
   此前两条链路各写一份 switch，语义已经漂移。

   | `type` | 含义 |
   | --- | --- |
   | `any` / 空 | 任意正向变化 |
   | `decrease` | 任意负向变化（下降告警） |
   | `absolute` | 变化量 ≥ threshold |
   | `relative` | 变化百分比 ≥ threshold（基准为 0 时按正向变化判定） |
   | `compare` | 数值**跨过**阈值（边沿触发），`compare=lt/gt` |

   `compare` 是边沿触发而非电平触发：只有从阈值另一侧跨过来才命中。否则值一直
   高于（或低于）阈值时，每次上报都会再响一次，阈值提醒会变成持续噪音。旧值恰在
   阈值上时按「已在阈值上」处理，不重复触发。

   空条件（未配置）在提醒链路上按「任意变化」放行，在通知链路上「无变化不触发」优先。

2. **执行器（决定做什么）**
   一次触发最多产生一组 `AlertPlan`，每计划是若干 `ClientAction`：
   `sound`（内置音效 / 上传音频）、`speech`、`visual`（subtle/notice/celebrate）、
   `browser_ping`、`toast`。后端只负责「把动作算出来并下发」，播放由前端 `runActions` 完成。

## 二、执行语义

- **即时动作先执行**：视觉与通知在第一段同步触发，不被前面的长语音拖住。
- **声音类串行**：`speech` / `sound` 按顺序播放并等待结束，「先叮一声再播报」不会互相盖住。
- **页内单声道**：同一次变化的多条提醒共用一个组件级串行队列（`queueActionsRef`），
  后一条等前一条播完，不叠加盖音。
- **单一播报源**：`metric_update` 只刷新数字/折线图；声音、语音、通知**只**由 `screen_event`
  执行。前端此前在 `metric_update` 上又播一遍，导致同一次变化响两遍——已移除。
- **方向感知**：视觉动作带事件方向（`change<0` 为下降）。下降告警即使配了 `celebrate`
  强度也只闪红，不做全屏庆祝；`actions` 为空的事件（例如全部被静默期抑制）仍按方向
  补一次默认视觉反馈，避免大屏对坏消息毫无动静。
- **声音类失败隔离**：单个动作失败只记日志，不阻塞后续动作。

## 三、事件与可追溯

- `ScreenEvent` 落库时同时保存：
  - `audio_plans`：原始计划数组（兼容旧读取方）
  - `actions_json`：拍平后的动作数组，事件回放按现场执行顺序复现
  - `audio_kind/audio_id/audio_file`：保留历史字段，老前端仍可读
  - `trigger_name`：命中的提醒配置名，用于排查「这次为什么响」
  - `trigger_detail`：**触发判定摘要**（`models.TriggerOutcome` JSON），
    `status` 取值 `fired` / `not_matched` / `cooldown` / `fallback` / `config_error`，
    并列出命中、被静默期抑制、未命中的提醒名与最终动作条数。配了提醒但被静默期抑制时
    事件仍会建档（状态为 `cooldown`、动作为空），靠它就能解释「为什么没响」。
- WebSocket `screen_event` 载荷同时带 `audio_plans[].actions` 与旧版 `audio_config`；
  `priority` 由变化幅度计算（≥100 critical、≥10 important），前端据此决定闪光强度，
  下降到「庆祝」强度不触发全屏庆祝。

## 四、入口收敛

所有会让指标数值变化的入口都走同一条分发：

| 入口 | 路径 |
| --- | --- |
| 手动上报 / API Token 上报 | `POST /api/metrics/:id/report` → `ReportMetric` |
| 指标 webhook | `internal/handlers/webhook_handler.go` → `ReportMetric` |
| HTTP Pull | `internal/services/http_pull_service.go` → `ReportMetric` |
| 定时 GitHub 同步 | `internal/services/task_executor_service.go` → `ReportMetric` |
| GitHub Webhook（star/fork/issues/pr） | `recordWebhookMetric` → `ReportMetric` |
| 手动「同步 GitHub」 | `GitHubRepoUpdateHandler` → 落库 `MetricReport` → `DispatchMetricReport` |

此前 GitHub 的两条路径各自手搓 `ScreenEvent`，既不命中提醒配置，也不带动作；
统一后它们和手动上报行为一致。要点：

- **变化量只在 `ReportMetric` 的写库锁内计算**。手动同步与 webhook 都先写库再分发，
  不能各自「先查旧值 → 减出 change → 分发」：并发（webhook 撞上定时同步）会读到同一条
  旧报告，同一次增长被响应两次。手动同步此前只分发不落库，下一轮同步仍以旧值为基准，
  同一次增长会每轮重复响。
- **`ReportMetric` 按指标 ID 分片加锁**（16384 个分片），同一指标的「查上一条 → 写本条 →
  分发」串行；不同指标互不阻塞。生产为单容器，内存锁即够。

**禁用指标**（`Metric.Enabled=false`）只入库数据，不再产生事件；并且
`NotificationEvaluator` 自身也会跳过禁用指标与 `change==0`，作为第二道闸。

## 五、可靠性

- **WebSocket 不丢动作**：`screen_event` / `metric_update` 不再被节流器丢弃
  （此前 100ms 内的第二条会被直接扔掉），其余消息类型仍按连接节流；
  连接断开时清理节流表（`MessageThrottler.Forget`）。
- **外部通知**：异步扇出，失败按 `NotificationRecord` 重试。
  - 成功发送的时间以 `updated_at` 为准：重试可能数十分钟后才送达，用 `created_at`
    会让静默期从「第一次失败」起算，提前失效。
  - 重试失败后显式写回 `status=retrying`；否则记录停在 `pending`/其它状态时
    `GetPendingRetries` 永远捞不到，通知静默丢失。
  - 首次发送中途崩溃留下的 `pending` 记录（超过 5 分钟未进入终态）也会进入重试，
    避免通知永远卡在待发送。
- **字段校验**：`compare` 必须带 `lt/gt`，否则保存被拒；阈值不得为负。
  通知配置的写入口与发送器支持的全部渠道一致（企业微信/钉钉/飞书/Server酱/
  WebHook/邮件/Telegram/Slack/Discord/浏览器推送）；此前只放行前四种，其余渠道
  「能建表单、存不进去」。更新通知配置时一并持久化触发条件、静默期、模板与重试策略，
  此前这些字段改了不生效。

## 六、已知边界

- `TriggerCondition.TimeWindow` 已存储、前端也在传，但求值时不使用：判定只依赖相邻两次上报
  的差值，没有按时间窗聚合。若要实现，需要在上报时取窗口内历史值参与比较。
- 执行后不回报「已播放」状态，事件表只有 `is_read`，没有逐动作执行结果；
  `trigger_detail` 记录的是后端「下发」结果，不能证明客户端真的播放了。
- 声音类动作的执行队列在页面实例内串行；多标签页各自独立播放，没有跨页去重。
- 指标提醒的静默期按「真正产出动作」的 `last_triggered_at` 计算，`MarkTriggered`
  与事件建档是两次写库操作，进程在中间崩溃时静默期可能少了这一次，不影响正确性。

## 七、2026-12-13 一轮审查的修复清单

| 缺陷 | 影响 | 修复 |
| --- | --- | --- |
| 通知配置更新只写 5 个字段 | 改阈值/静默期/模板/重试策略保存后不生效，无报错 | `product_notification_service.go` 全字段写入 |
| 通知配置校验只认 4 种渠道 | WebHook/邮件/Telegram/Slack/Discord/浏览器推送建表即失败 | 校验覆盖发送器支持的全部渠道 |
| `EvaluateAndSend` 不看 `Enabled` / `change` | 禁用指标持续推送；首条上报也能触发 | 入口直接跳过禁用与零变化 |
| 重试失败不写回 `retrying` | 记录卡在 `pending`，重试链中断 | `retry_worker` 显式写状态 |
| 静默期以 `created_at` 为准 | 重试晚送达时静默期提前失效 | 改用 `updated_at`，并捞超时 `pending` |
| 手动同步只分发不落库 | 下一轮仍用旧基准，同一次增长每轮重复响 | 先落库再分发 |
| GitHub webhook 自行算 change | 与定时同步并发时重复触发 | 统一走 `ReportMetric` 写库锁 |
| `compare` 电平触发 | 保持在阈值一侧时每次上报都响 | 改为跨阈值边沿触发 |
| 兜底文案方向错误 | 下降时显示「下降了 -10」 | `FallbackAction` 用 `-change` |
| 前端 visual 动作无方向 | 下降告警放全屏庆祝 | `runActions` 注入事件方向 |
| 无动作事件无视觉反馈 | 全部被静默期抑制时大屏毫无动静 | 空动作也按方向补默认视觉 |
| 事件回放 URL 去掉 `/api` | 历史音频 404 | 直接用 `API_URL` 拼接 |
| 通知渠道表单 camelCase 未折算 | 保存后 `webhook_url`/`bot_token` 为空 | 新增 `notificationConfigToWire/FromWire` |
| 通知编辑框关闭时 `resetFields` | 再次打开带出上一份配置 | 关闭时不再重置，由打开时显式设值 |
| 事件类型标签只认旧指标类型 | 新增事件显示原始 `metric_increase` | `EventList` 增加增长/下降/更新标签 |
| 提醒测试预览固定按增长 | 下降告警的示例文案方向相反 | `TestAlert` 按触发条件选择方向 |
| 最新报告按秒级时间排序 | 同秒两条上报时旧值基线不确定 | 改为 `created_at DESC, id DESC` |
| 通知阈值/静默期未校验 | 负阈值在无变化时也命中 | 保存时拒绝负数 |
| 事件列表回放按钮仅看旧字段 | 只有 `actions_json` 的事件无法回放 | 动作可用即显示回放 |
| `trigger_name` 只记第一条 | 同时命中多条/被抑制时无法解释 | 新增 `trigger_detail` 判定摘要 |
| `CheckTriggerConditionWithDetails` 另写一份 switch | 详情结论可能与真实发送不一致 | 统一走 `models.TriggerCondition.Evaluate` |
