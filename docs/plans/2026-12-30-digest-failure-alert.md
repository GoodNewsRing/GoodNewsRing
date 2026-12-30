# 日报失败也进站内信（T8）

## 一、要解决的问题

T4 之后，日报发送失败已经会落一条 `trigger=digest`、`status=failed` 的通知记录。
但**只落记录不写站内信**：用户只有主动打开「产品 - 通知」逐条翻记录，才知道
「昨晚 09:00 的日报没送到」。而同一渠道的**指标**发送失败会写 `channel_failure`
站内系统消息——同一个渠道坏掉，指标失败有人喊、日报失败没人喊，两条链路口径不一致。

真实处境：渠道坏了三天。指标触发的通知失败会刷三条告警，用户修了；但每天
09:00 的日报同样失败，消息中心里却一条都没有——用户以为「日报还在发，只是
没内容」，实际是连续三天的每日摘要他都没收到。

## 二、现状事实（调研结论）

| 位置 | 事实 |
| --- | --- |
| `channel_alert_service.go:62 NotifyChannelFailure(recordID)` | 入参是通知记录 ID：读记录 → 读渠道 → 本地执行型拦截 → 恢复判断（`latestSuccess.UpdatedAt >= record.UpdatedAt`）→ 6h 冷却窗口（按 `related_type=channel_failure` + 产品 + `extra_data.notification_id` 精确比对渠道）→ 写站内信 |
| `channel_alert_service.go:123` 文案分支 | 退出条件固定为 `摘要.HasEvent && 指标名非空` 才把标题改成「…这次增长没送达」；`AlertContentWithSummary` 正文写「这次没送达的是：产品 · 指标，从 A 变成 B」 |
| `notification_record_service.go:211 RecordDigestSend(configID, title, content, sendErr) error` | 只返回 error，**拿不到刚写入的记录 ID**；本地执行型失败写 `local_exec` 中性终态，其余失败写 `failed` + `error_message`，`Omit("MetricID","MetricReportID")` 让外键列落 NULL |
| `digest_service.go:497` | 拿到 `sendErr` 后只 `log.Printf`，不写任何站内信 |
| `channel_failure_summary.go:64 BuildFailureSummary` | 日报失败记录 `metric_id=0` → `HasEvent=false`、指标名空，走的是「这意味着增长发生时…」这套**指标口径**的兜底文案，与「丢了一份日报」不是一回事 |
| `channel_failure_summary.go:170 countConsecutiveFailures` | 只在 `record.MetricID != 0` 时加指标过滤；日报记录的连号会把指标失败也算进「连续 N 次」 |
| `retry_worker.go` / `notification_evaluator.go` | 指标链路的失败只在「重试耗尽」或「不可重试」时调用告警；日报没有重试链路，失败即终态 |

约束：

- **不能另起一套去重**：验收要求「复用 6h 去重窗口」。同一渠道在 6 小时内既可能
  因指标失败报过，又可能因日报失败再报，二者必须互相抑制。
- **恢复判断必须仍然成立**：若该渠道在本条日报失败之前刚发送成功，就不该告警
  （迟到失败不打扰）。
- **不能把日报失败写成增长口径**：「从 1204 变成 1260」对日报毫无意义，用户要读的是
  「哪份日报没到」。
- **本地执行型渠道不告警**：`browser_push` 的日报「失败」是必然的，`RecordDigestSend`
  已记成 `local_exec`，不能因为日报把这类渠道报红（T6 的结论）。

## 三、方案

### 3.1 让日报失败记录能被同一条告警链路消费

`RecordDigestSend` 改为返回 `(*models.NotificationRecord, error)`：写入后把记录带回，
调用方就有 `recordID`。这是让「复用」成立的前提——恢复判断、连号统计、去重窗口、
`extra_data.record_id` 全部需要真实记录。

### 3.2 不新增告警入口，按 trigger 分支文案

`NotifyChannelFailure(recordID)` 保持唯一入口：

- 恢复判断、本地执行型拦截、6h 去重、收件人、`related_type=channel_failure` 全部不变；
- 只把「标题 + 正文」按 `record.Trigger` 分两支：
  - `metric`：维持现行「这次增长没送达」口径（T7 的成果）；
  - `digest`：标题「每日摘要没送达 · 通知渠道「X」发送失败」，正文第一句
    `渠道「X」没把「每日摘要」送到，最近一次错误：…（这是日报，不是指标触发的通知）`，
    第二句「这次没送到的是「<日报标题>」」，第三句连号说明，末句修渠道；
- `extra_data` 增加 `"source":"digest"`，前端/接口能区分这条告警源自日报。

### 3.3 连号只数同类失败

`countConsecutiveFailures` 在 `record.Trigger == digest` 时加 `trigger = digest` 过滤：
日报告警说「连续 3 次」就是 3 次日报没送到，不把同渠道的指标失败混进来。

`FailureSummary` 增加 `digest` / `digest_title` 两个字段（记录抽屉里能说清「丢的是哪份日报」），
字段全部由既有记录派生，不落新表。

### 3.4 调用点

`SendDigestForProduct` 每渠道：`RecordDigestSend` → 记录为 `failed` 时
`NewChannelAlertServiceWithDB(database.DB).NotifyChannelFailure(record.ID)`，
任何错误只记日志（告警不得反过来影响日报发送循环）。

## 四、验收（对应 T3 三条标准）

1. 日报失败写出 `channel_failure` 系统消息，正文/标题标明「每日摘要」；
2. 同一渠道 6h 内已有失败告警（无论来自指标还是日报）时不再重复推送；先日报后指标、先指标后日报两个方向都覆盖；
3. 单测覆盖「日报失败 → 写消息」「已有告警 → 不重复」，并验证本地执行型渠道的日报失败不告警。

validate：`cd GoodNewsRingApiServer && go build ./... && go test ./internal/services -run 'Digest|ChannelAlert' -count=1`

## 五、实施与验证记录

### 5.1 代码改动

| 文件 | 改动 |
| --- | --- |
| `internal/services/notification_record_service.go:213` | `RecordDigestSend` 返回 `(*models.NotificationRecord, error)`，写入后带回记录 |
| `internal/services/digest_service.go:498` | 日报每个渠道：落记录后，若 `status=failed` 调 `NotifyChannelFailure(rec.ID)`；写告警失败只记日志 |
| `internal/services/channel_alert_service.go:122` | 文案按 `record.Trigger` 分支；`extra_data` 增加 `"source":"digest"` |
| `internal/services/channel_failure_summary.go:157` | 新增 `AlertContentForDigest`：日报口径正文 |
| `internal/services/channel_failure_summary.go:171` | `failureSummaryLookback` 查询对 `trigger=digest` 加 `trigger` 过滤 |
| `internal/services/channel_failure_summary.go:29` | `FailureSummary` 增加 `trigger` 字段 |
| `internal/services/digest_failure_alert_test.go` | 新增 5 个用例 |

### 5.2 单测

`go test ./internal/services -run 'Digest|ChannelAlert' -count=1` 连续 2 轮 `ok`（1.811s / 2.022s）；
全量 `go test ./internal/services -count=1` → `ok 27.083s`。新增用例逐一 PASS：
`TestDigestFailureWritesChannelAlert`、`TestDigestFailureDedupedByExistingAlert`、
`TestDigestConsecutiveCountsOnlyDigests`、`TestDigestFailureOnLocalExecChannelWritesNoAlert`、
`TestDigestFailureSkippedWhenChannelRecovered`。

### 5.3 真机验收（演示栈，产品 46「演示-拉取断流（T3 真机）」）

造一条 WebHook 渠道 67「日报坏通道」（`http://127.0.0.1:59999/notify`，必拒连接），
`digest_enabled=true`，交给每分钟运行的 `daily_digest` 调度任务触发。

**#1 日报失败写消息（10:25 自动触发）**

- 记录 107：`trigger=digest`、`status=failed`、错误 `dial tcp 127.0.0.1:59999: connect: connection refused`；
- 消息 50（收件人 4）：标题 `每日摘要没送达 · 通知渠道「日报坏通道」发送失败`，正文：
  - `渠道「日报坏通道」连续 1 次没送达「每日摘要」，最近一次错误：…connection refused。`
  - `这次丢的是每日摘要（不是指标触发的通知），里面有你昨天的增长、断流和今天建议。`
  - `没送到的是这一份：「📊 演示-拉取断流（T3 真机） 昨日摘要」。`
  - `extra_data`：`{"code":"channel_failure","source":"digest","record_id":107,"product_id":46,"notification_id":67}`

**#2 同日不重复（10:32 第二次日报失败 + 10:33 指标失败重试耗尽）**

- 记录 108：`trigger=digest`、`failed`，**告警 0 条**（6h 窗口内被抑制）；
- 同渠道指标上报后记录 109 `retry_count=3`、`status=failed`，**告警仍为 0 条**；
- 产品 46 的 `channel_failure` 消息总数全程为 1。

**接口侧**：`GET /api/notification-records/108` 返回
`failure_summary{product_name:"演示-拉取断流（T3 真机）", title:"📊 … 昨日摘要", has_event:false, trigger:"digest"}`；
`GET /api/notifications/67/records?status=failed` 的 `failure_summaries` 中
107/108 标 `digest`、109 标 `metric`。

**清理**：渠道 67 已软删；其 `notification_records`（107–109）与产品 46 的测试消息 50 已删除。
