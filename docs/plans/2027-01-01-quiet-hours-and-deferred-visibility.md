# 夜间勿扰窗口与「推迟」的可见性（T1–T3）

日期：2027-01-01

## 用户处境

用户自己就是这个产品唯一的用户。真实的一天是这样的：

- 上班时间（早 9 点到晚 9 点）任何增长都值得知道——涨了 20 个 star 是好消息。
- 睡觉时间（晚 10 点到早 8 点）一秒都不想响——被叫醒的代价不可逆，而这条消息本身到早上再读完全一样。

在这之前，唯一的降噪手段是「静默期 N 分钟」。配 60 分钟，等于**每小时**准点叫醒一次；配 480 分钟，等于把白天的提醒也一起关掉。用户真正的诉求是**按钟点定义的窗口**，不是靠调大分钟数去凑。

而「窗口内被挡住的消息去哪了」这个问题，在改动前完全没有答案：事件表什么都不记，用户第二天只会看到「昨天什么都没发生」，同时日报又写着「另有 N 次被静默期挡下」——两处互相矛盾，用户会以为消息被丢了。

## 三个任务的边界

| 任务 | 解决的问题 | 落地位置 |
| --- | --- | --- |
| T1 | 能不能按钟点定义「别吵我」 | `services/quiet_hours.go`、`notification_evaluator.go` |
| T2 | 这个窗口用户能不能自己配、配错会不会静默失效 | 通知配置接口 + 前端通知页 |
| T3 | 被挡下的消息在事件页/日报里说得清吗 | `screen_event_service.go`、`digest_service.go`、`event_explanation.go` |

## T1：窗口内不发送，而是推迟

关键决策是**推迟（deferred）而不是丢弃（suppressed）**：

- 静默期是「这条不发了」，勿扰是「这条晚点发」——夜里涨的那 20 颗星标不能凭空消失。
- 落库状态用 `NotificationStatusDeferred` 而不是 `pending`：`GetPendingRetries` 会把超过 5 分钟的 `pending` 当作「发送中途崩溃」立刻重试，那就等于没勿扰。
- 已渲染的标题/正文原样存进记录的 payload，`next_retry_at` 推到窗口结束，由 retry worker 按首次发送投递（不消耗重试次数）。
- **同一夜同一指标只留一条**：第 2、3 次变化改写已有记录的标题/正文与数值（`FindPendingDeferred` + `UpdateDeferredPayload`），不是各建一条。否则早上会收到「3 点涨了」「4 点涨了」……一串，比不开勿扰还吵。
- 本地执行型渠道（`browser_push`）不参与：送达发生在用户浏览器里，服务端没有可推迟的动作。

配置本身容忍坏输入：空值、只填一端、起止相同、非法格式（`25:00`、`abc`）一律视为「没开窗口」，不能让一条写坏的时间把通知永久静音。合法值统一归一化成 `HH:MM`（`8:00` → `08:00`）。

## T2：可配、可读、可校验

接口与前端把窗口做成通知渠道上的三个字段（开关 + 起止）。要点：

- 保存时校验并归一化，非法值直接报错，让用户在保存那一刻就看到，而不是存下一个永不触发的字符串。
- 读回时给出「此刻是否在窗口内、下一次窗口在几点结束」（`QuietHoursStatus` / `BuildQuietHoursStatuses`），用户不用自己心算跨午夜。

## T3：被推迟的事件必须说真话

这是三个任务里最绕的一个，因为**结论比事件晚到**：

```
ReportMetric → dispatchReport
  ├─ 建 screen_event（此刻还不知道渠道会不会被勿扰挡住）→ 拿到 eventID
  ├─ WS 广播
  └─ 异步扇出通知（go func，渠道可能超时，不能阻塞上报接口）
        └─ 求值器返回 QuietHoursHold{Channels, ResumeAt}
              └─ hook 回到 quietHoursSink.Report
                    └─ sink.Listen(eventID) 等到结论 → 按 id 回写 trigger_detail
```

具体取舍：

1. **求值器返回结构而不是 bool**。用户看到的是「3 个渠道将在 08:00 补发」，需要渠道名与补发时刻；`QuietHoursHold.ResumeAt` 取各渠道中**最早**的那个——日报与解释说的是「最早什么时候会响」，取最晚会让用户误以为要等到最后一家窗口结束。
2. **回写只更新一列，不重新广播**。异步回调里再推一次 WS 会让前端收到两条同 id 事件；前端下一次拉列表即可看到完整判定。
3. **等待有 3 秒上限**（`quietHoursOutcomeWait`）。外部渠道慢时宁可事件表少说一句，也不让上报接口被拖住。拿不到结论时保留原有判定。
4. **日报口径从字符串 Contains 改为解析 `TriggerOutcome.Status`**。`quiet_hours` 计入 `SuppressedEvents`（确实没在这个钟点响），但单独累加 `QuietHoursEvents`，正文追加一句「其中 N 次因夜间勿扰推迟，已在窗口结束后补发」。按状态分桶也免得以后加一个新状态又要回来改这里。
5. **解释器新增 `quiet_hours` 判定与 `ExplainItem.kind`**，逐条列出渠道，与 `cooldown` 明确区分——用户看到「静默期」会以为这条不发了，看到「夜间勿扰」才知道早上会收到。未知状态仍返回 `nil`（前端隐藏解释行），不虚构文案。

事件表里最终长这样：

```json
{
  "status": "quiet_hours",
  "evaluated": 3,
  "quiet_hours_channels": ["微信", "Webhook", "Telegram"],
  "resume_at": "2027-01-02T08:00:00+08:00"
}
```

前端把它渲染成：`命中 3 个渠道，处于夜间勿扰，将在 08:00 之后补发（不会丢）`。

## 验证

后端：

```bash
cd GoodNewsRingApiServer
go build ./...                                                    # EXIT=0
go test ./internal/services -run 'QuietHours|Digest|Explanation' -count=1   # ok
go test ./internal/services -count=1                              # ok，全量无回归
```

覆盖的契约（`internal/services/quiet_hours_outcome_test.go`、`quiet_hours_test.go`）：

- 窗口内命中 → 渠道 0 次请求、落 `deferred` 记录、`next_retry_at` ≈ 窗口结束；求值器返回的 hold 带渠道名与补发时刻
- 窗口外 → 不返回 hold，正常发送一次
- `CreateScreenEventRecord` + `quietHoursSink` 端到端：`trigger_detail` 含 `"status":"quiet_hours"` 与 `resume_at`，且与 hold 一致
- 无 hold 时不得改动事件（白天的 `fired` 不会被写成 `quiet_hours`）
- 日报：`quiet_hours_events=1 / suppressed_events=1 / triggered_events=1`，正文含「其中 1 次因夜间勿扰推迟」
- 解释器：`code=quiet_hours`、`channel_count=2`、`resume_at=08:00`、逐条 `kind=quiet_hours`；未知状态仍为 `nil`
- 同夜多次变化折叠成一条；未到补发时刻的 `deferred` 不会被 worker 提前捞走；补发不消耗重试次数

前端：

```bash
cd GoodNewsRingWebPage
npx tsc --noEmit                            # EXIT=0
npx vitest run src/utils/eventExplanation.test.ts   # 4 passed
```

`eventExplanation.test.ts` 锁的是「两件事不能混」：`quiet_hours` 说会补发，`cooldown` 说不会，未知 code 回落到空串。

## 遗留

- `resume_at` 用的是服务器本地时区，跨时区用户看到的是「服务器时间」。目前产品是单机部署、用户与服务器同时区，暂不处理；将来要支持多时区需要把时区随用户偏好一起下发。
- 3 秒超时窗口内的结论丢失只影响事件的「补发说明」一句话，不影响真正投递——投递由 retry worker 按 `next_retry_at` 兜底。
