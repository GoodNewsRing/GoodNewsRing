# T6 浏览器推送渠道的日报要说真话

**日期**：2027-01-02
**目标**：继续挖掘通知机制对用户的真实价值（goal 10-6b37c8）
**任务**：T3（计划原名 T6）
**关联**：[2026-12-30 本地执行型渠道语义分层](2026-12-30-local-exec-channel-semantics.md)、[2027-01-02 夜间勿扰与日报互相知道](2027-01-02-digest-quiet-hours-awareness.md)

## 用户处境

只配了一个「浏览器推送」渠道、并且开了每日摘要的用户，每天早上会经历三件事：

1. 浏览器里没有弹出昨晚的摘要（服务端本来就不会投递）；
2. 通知记录页上那条日报的记录写的是「浏览器内送达」，但**为什么服务端没发**没有一句解释；
3. 如果他去翻调度任务日志，会看到「摘要发送完成: 成功 1 个」——服务端一条都没发出去。

这三件事合起来的效果是：用户以为日报在正常工作，实际上他从未收到过任何一个摘要；
而一旦他哪天把浏览器推送删掉、只留一个坏掉的 webhook，日志又会变成「成功」而不是「失败」，
因为旧逻辑用一句 `sent++` 兜底了所有非推迟情况。

## 现状（调研结论）

| 位置 | 旧行为 | 问题 |
| --- | --- | --- |
| `notification_service.go:262-268` | `browser_push` 返回 `NonRetryableError(LocalExecOnlyCode)` | 服务端本无投递动作，却先制造一次「失败」 |
| `digest_service.go`（发送循环） | 无条件 `SendNotification`，拿到 local-exec 错误后仍计入 `firstErr` | `DigestResult.DeliveryError` 被写成 `BROWSER_PUSH_LOCAL`，前端显示「日报没送到 + 机器码」 |
| `RecordDigestSend` | 事后把记录从 failed 改成 `local_exec` + 通用 `LocalExecNote` | 记录终态对了，但日报上下文里的说明缺失 |
| `task_executor_service.go` | `sent++` 兜底一切非推迟情况 | 只有浏览器推送的产品被算成「发送成功」 |
| `DigestResult` | 只有 `Delivered` + `DeliveryError` | 无法表达「服务端送达 / 本地执行 / 失败」三种现实 |
| `ProductNotifications.tsx` 详情弹窗 | 不展示 `response_payload` | 后端写的说明文案用户永远看不到 |

## 改动

### 1. 不再「先失败再洗白」

`internal/services/notification_record_service.go` 新增：

```go
const DigestLocalOnlyNote = "浏览器推送由前端本地送达，服务端本次日报未投递（不是发送失败）"

func (s *NotificationRecordService) RecordDigestLocalOnly(configID uint, title, content string) (*models.NotificationRecord, error)
```

直接写 `status=local_exec` + `trigger=digest` 的正确终态，`ResponsePayload` 是日报自己的说明，
`ErrorMessage` 为空、`NextRetryAt` 为空（它不需要重试，也不该进重试队列）。

### 2. 发送路径按渠道类型分流

`internal/services/digest_service.go` 的 `SendDigestForProduct` 循环顺序变为：

1. **勿扰冲突**（`DigestQuietConflict`）→ 落 deferred（不变）
2. **本地执行型渠道**（`IsLocalExecChannel`）→ 落 `local_exec`，**不调用 `SendNotification`**
3. 其余 → 正常投递

判定顺序的理由：勿扰是用户更强的指令（「这个钟点连准备都不要」），
所以本地执行渠道撞上勿扰时仍然先落 deferred，补发时刻再由 retry worker 收成 `local_exec`
（`retry_worker.go` 里日报记录用 `DigestLocalOnlyNote`，其它触发用通用 `LocalExecNote`）。

同时把 `DigestService.notifier` 从 `*NotificationService` 收成接口 `digestNotifier`。
这不是为了抽象——是为了能验证「一次都没调过」：具体类型在测试里只能靠外部副作用推断，
接口能直接数调用次数。

### 3. 结果对象的三个分桶

```go
ServerDelivered int `json:"server_delivered"` // 记录 success
LocalOnly       int `json:"local_only"`       // 记录 local_exec
Failed          int `json:"failed"`           // 记录 failed
LocalChannels   int `json:"local_channels"`   // 该产品开启中的本地执行渠道数
Delivered       bool   // 收窄为「服务端至少真送达了一条」
```

`Failed` 按**记录终态**统计而不是按 `sendErr != nil`，避免「结果说成功、记录页说失败」的自相矛盾。

`LocalChannels` 用来在日报正文里补一句：

> ℹ️ 另有 N 个浏览器推送渠道的日报由浏览器本地送达，服务端不投递（也不是发送失败）。

不说这句，用户看到日报没收到时会去怀疑服务端坏了。

### 4. 任务日志不再用一个数字掩盖三种现实

`executeDailyDigestTask` 的输出改成：

```
摘要发送完成: 服务端送达 X 个产品，本地执行 Y 个产品，失败 Z 个（其中 N 个渠道由浏览器本地送达，服务端未投递）
```

- 只有 `ServerDelivered > 0` 才算服务端送达产品；
- 全部走本地执行且无失败 → 记本地执行产品，不报错、也不记成功；
- 真失败（`Failed > 0`）→ 错误信息带出每个失败渠道的错误原文；
- 三条分桶全空且确有产品 → 记「没有服务端可投递的日报渠道」。

## 验证

```
cd GoodNewsRingApiServer
go build ./...                                   # EXIT=0
go test ./internal/services -count=1             # ok ... 20.452s
```

新增/更新的测试（`internal/services/digest_local_only_test.go`）：

| 测试 | 断言 |
| --- | --- |
| `TestSendDigestSkipsSendNotificationForLocalExecChannel` | 假投递器调用次数 **0**；`local_only=1`、`server_delivered=0`、`failed=0`、`delivered=false`、`DeliveryError==""`；记录 `local_exec` + `DigestLocalOnlyNote`，无 error_message、无 next_retry_at；正文含「浏览器本地送达」 |
| `TestDigestResultBucketsMixedChannels` | 浏览器推送 + 坏 webhook：`local_only=1`、`failed=1`、`server_delivered=0`、`delivered=false`；投递器只被调用 1 次；两条记录分别是 `local_exec` 与 `failed` |
| `TestDailyDigestTaskReportsLocalOnlyWithoutFailing` | 只开浏览器推送：任务不返回错误，输出含「本地执行」与「服务端送达 0 个产品」 |
| `TestDailyDigestTaskReportsRealFailureWithReason` | 只有坏 webhook：任务返回错误，输出含「个渠道发送失败」 |

前端：

```
npx tsc --noEmit -p .                                       # EXIT=0
npx vitest --run src/pages/ProductNotifications.test.tsx -t 'local_exec'
# Tests 1 passed | 63 skipped —— local_exec record explains why the server did not deliver it (2193ms)
```

前端新增：记录详情弹窗在 `status === 'local_exec'` 时展示 `response_payload`
（`data-testid="record-local-exec-note"`），用例同时断言**不出现「错误信息」行**——
这条记录不是失败，出现错误行就会把中性终态读成坏渠道。

### 顺带修好的一条相邻假失败：重发按钮

排查时发现两个相邻路径会把本地执行渠道重新判成失败：

- `RetryRecord`（`internal/handlers/notification_record_handler.go`）对任何非 `success`
  的记录返回 `delivered:false + error`，而 `RetryRecordNow` 对本地执行渠道返回的是
  `local_exec`（中性终态）→ 前端弹出「重发失败：渠道仍不可用」，渠道其实一次都没坏。
  现在 handler 单列 `local_exec` 分支并带回说明（`local_exec:true`、`note`）。
- 前端 `handleRetryRecord` 按 `data.local_exec` 先走 `message.info(note)`，不再走红色失败分支。

并且重发路径上的说明也按 `trigger` 分口径：`RetryRecordNow` 与 `retry_worker` 对
`trigger=digest` 的记录写 `DigestLocalOnlyNote`，其它触发仍用通用 `LocalExecNote`。

对应测试：`TestRetryRecordOnLocalExecChannelStaysNeutralWithDigestNote`（历史 failed 日报记录 →
重发后 `local_exec` + 日报说明 + 无 error_message）与前端
`resend on a local-exec channel explains instead of reporting failure`。

## 口径对照表

| 现实 | 记录 status | DigestResult 分桶 | 任务日志 | 用户看到 |
| --- | --- | --- | --- | --- |
| 服务端真的交出去了 | `success` | `server_delivered` | 服务端送达 | 渠道里收到摘要 |
| 浏览器推送，服务端不投递 | `local_exec` | `local_only` | 本地执行 | 记录页「浏览器内送达」+ 说明 |
| 撞夜间勿扰 | `deferred` → 补发后 success/local_exec | `deferred_digests` | 推迟补发 | 记录页「夜间推迟」+ 补发时刻 |
| 渠道坏了 | `failed` | `failed` | 失败 + 错误原文 | 记录页「失败」+ 原因 + 站内信告警 |

## 遗留

- 浏览器推送的日报「本地送达」目前只在记录语义上成立：服务端不会广播，前端也不会主动弹。
  真要让用户在浏览器里看到，需要日报落一条可在前端轮询/推送的站内事件——超出本任务范围，
  本任务只保证「不谎报、不制造假失败、说明写清楚」。
- `DigestResult` 新字段只被任务日志消费；前端日报预览（`DigestPreview`）尚未展示分桶，
  等有真实使用场景再加，避免又多一个没人看的字段。
