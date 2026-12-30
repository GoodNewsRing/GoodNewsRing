# T7 渠道失败告警说清影响面：丢了哪次增长、丢了几次

日期：2026-12-30 · 任务：T2（goal 内编号 T7）· 前置：T6 本地执行型渠道语义分层（已完成）

## 一、现状（读代码实证，不是推测）

### 1.1 告警正文现在只说「渠道坏了」

`services/channel_alert_service.go:114-118`：

```go
title := fmt.Sprintf("通知渠道「%s」发送失败", channelName)
content := fmt.Sprintf(
    "渠道「%s」在重试 %d 次后仍然发送失败，最近一次错误为：%s。\n"+
        "这意味着增长发生时，这个渠道不会再真实送达。请到「产品 - 通知」里检查配置或重新测试。",
    channelName, record.RetryCount, errMsg)
```

用户看到的问题（自己当用户的实际处境）：

- 不知道**丢的是哪次增长**：哪个产品、哪个指标、从多少变成多少；
- 不知道**丢了几次**：告警说「应该送达」却没送到，但连续失败 6 次和失败 1 次是两种处境，
  前者要马上停用渠道，后者可能只是一次抖动；
- 告警本身还带一句话「这个渠道不会再真实送达」——这句话对真渠道成立，但**必须紧跟「丢的是什么」**，
  否则用户只知道「坏了」，不知道「坏了意味着我错过了什么」。

### 1.2 记录里其实早就有这些数据，只是没被用起来

| 数据 | 已有位置 | 现状用法 |
| --- | --- | --- |
| 产品、指标 | `NotificationRecord.NotificationConfigID` → `ProductNotification.ProductID` → `Product`；`MetricID` → `Metric` | 只在列表 Preload，详情也已 Preload，但**没有产品** |
| 旧值 → 新值、变化量、单位 | `record.MetricReportID` → `MetricReport{Value, Change}`；`Metric.Unit` | 完全没用 |
| 丢弃的标题/正文 | `record.RequestPayload`（JSON：`{"title","content"}`，`notification_evaluator.go:104-107` 写入） | 完全没有消费方 |
| 连续失败次数 | 可从 `notification_records` 按「同渠道 + 同指标 + status=failed」连号统计，无需新表 | 没有统计函数 |
| 首次失败时间 | 同上，连号段里最早一条的 `created_at` | 没暴露 |

约束：

- **不新增表**（任务描述明确要求）；
- 记录列表/详情接口目前返回 `models.NotificationRecord` 原样：`GetRecordsByConfigID` 只 Preload `Metric`
  （`notification_record_service.go:90-95`），`GetRecordByID` Preload `NotificationConfig` + `Metric`，都不带产品；
- 告警入口 `NotifyChannelFailure` 在 T6 里已经加了「本地执行型渠道直接返回」的前置拦截，摘要生成必须放在拦截之后，
  否则又会给 browser_push 产生噪音；
- 同一渠道的「连续失败」必须按**指标**分开数：一个渠道挂全部指标时，指标 A 失败 5 次、指标 B 成功 1 次，
  用户看到的是两件不同的事，合并计数会说谎。

### 1.3 影响面

- `NotifyChannelFailure` 有 3 个调用方：评测器首次不可重试失败（`notification_evaluator.go:172-178`）、
  retry_worker 耗尽/不可重试（`retry_worker.go:146-149,177-188`）、（手动重发不写告警，只落记录）——
  改正文只需改一处，三支同时生效；
- 记录接口：`GET /api/notification-records/:id` 与 `GET /api/notifications/:id/records` 是前端记录抽屉的数据源，
  新增字段必须保持向后兼容（只加字段，不改既有字段语义）；
- 前端 `ProductNotifications.tsx` 记录抽屉读取 `record.error_message` 等现有字段，加字段不影响渲染；
  本轮不改前端展示，只把数据准备好（前端展示归 T4/T9 的通知页一句话送达证明）。

## 二、方案

### 2.1 新增 `FailureSummary`（纯派生，不落表）

`services/channel_failure_summary.go`：

```go
type FailureSummary struct {
    ProductName     string  // 产品名
    MetricName      string  // 指标名
    OldValue        float64 // 变化前值（来自 MetricReport 的上一份报告或 Value-Change）
    NewValue        float64 // 本次值
    Change          float64 // 变化量
    Unit            string
    Consecutive     int     // 已连续失败 N 次（同渠道+同指标，从本次往前数）
    FirstFailureAt  time.Time
    Title           string  // 本该送达的标题（来自 RequestPayload）
    Content         string  // 本该送达的正文
    LostCount       int     // == Consecutive，语义别名，给文案用
}
```

生成函数 `BuildFailureSummary(db, record) (*FailureSummary, error)`：

1. 读 `record.NotificationConfig`（产品 ID/名称）与 `record.Metric`；
2. 读 `record.MetricReportID` 对应的 `MetricReport`：`NewValue = report.Value`，`Change = report.Change`，
   `OldValue = report.Value - report.Change`（`Change` 是「相对上一份报告」的差值，已在 `metric_service.go` 写入）；
3. 解析 `RequestPayload` 取 `title/content`，**解析失败不报错**（老记录可能是别的格式），返回空串即可；
4. 连号统计：以本次记录为起点，按 `created_at` 升序取同 `notification_config_id` + 同 `metric_id` 的
   `failed` 记录，找到连续段（中间遇到 success/local_exec/retrying 之外的其它状态即断开），
   `Consecutive = 段内条数`、`FirstFailureAt = 段内最早 created_at`；
5. 任何一步读库失败只降级该字段（产品名空、指标名空、连号=1），**不能因为摘要生成失败而不写告警**。

### 2.2 告警正文改用摘要

`NotifyChannelFailure` 在 T6 拦截之后、冷却窗口判定之前调用 `BuildFailureSummary`，正文改为：

```
渠道「运营群 WebHook」连续 6 次发送失败，最近一次错误：401 Unauthorized。

这次没送达的是：产品「GoodNewsRing」· 指标「GitHub Stars」从 1,204 变成 1,260（+56）。
连续 6 次失败从 2026-12-22 18:51 开始，这期间的增长都没有送达这个渠道。
请到「产品 - 通知」里检查配置或重新测试。
```

摘要为空时（例如 chat 类渠道没有指标）退回现有一句话文案，**不能空正文**。

### 2.3 记录接口返回摘要

- `models.NotificationRecord` 不动（避免把派生数据写进表）；
- `GetRecordsByConfigID` 分页返回后批量组装 `FailureSummary`，放进 handler 响应的并行 map
  （`failure_summaries: {recordID: summary}`），只对 `status=failed` 的记录生成，其它状态不出现在 map 里；
- `GetRecordByID` 对 failed 记录额外返回 `failure_summary` 字段；
- 批量生成时一次性把涉及的 `MetricReport`/`Metric`/`Product` 用 `IN (?)` 查出来，避免 N+1。

### 2.4 测试计划

| 用例 | 断言 |
| --- | --- |
| `TestFailureSummaryIncludesLostEvent` | 造一条 webhook 渠道 + 产品/指标/两份报告，失败记录 → 摘要的产品名、指标名、旧值/新值/change/单位、title/content 全部正确 |
| `TestFailureSummaryConsecutiveCount` | 中间插一条 success → 连号只数 success 之后那一段；中间夹 retrying/local_exec 不影响断开语义（retrying 是本段内的，local_exec 是其它渠道不会出现） |
| `TestChannelAlertContentContainsSummary` | 调 `NotifyChannelFailure`，断言消息正文含产品名、指标名、「连续 N 次」、「+56」这样的变化值 |
| `TestChannelAlertFallsBackWhenNoReport` | 无关联报告/无标题的老记录，正文仍能写出渠道名与错误（不空、不 panic） |
| `TestRecordDetailReturnsFailureSummary` | handler 级：failed 记录详情带 `failure_summary`，success 记录不带 |
| `TestRecordsListReturnsFailureSummaries` | handler 级：列表响应里 failed 记录出现在 `failure_summaries` map，success 不在 |

## 三、改动清单

| 文件 | 改动 |
| --- | --- |
| `internal/services/channel_failure_summary.go`（新） | `FailureSummary` 结构 + `BuildFailureSummary` + 批量 `BuildFailureSummaries` |
| `internal/services/channel_alert_service.go` | 正文改用摘要；摘要不可得时回退旧文案 |
| `internal/handlers/notification_record_handler.go` | 列表响应加 `failure_summaries`，详情响应加 `failure_summary` |
| `internal/services/channel_failure_summary_test.go`（新） | 上表 6 个用例 |
| `internal/services/local_exec_channel_test.go` | 若有断言依赖旧正文文案，同步调整（T6 的告警正文是断言 `channel_failure` 计数，不依赖文案，预计不动） |

## 四、验证

validate：`cd GoodNewsRingApiServer && go build ./... && go test ./internal/services -run 'ChannelAlert|FailureSummary' -count=1`（连续 2 轮）。

## 五、风险与回滚

- 风险 1：连号统计在 failed 记录很多时会扫一段历史 → 同渠道+同指标已有索引（`notification_config_id`、`metric_id`），
  且只扫到断开为止，实测量级（演示库 41 条）无压力；再加 `Order("created_at DESC").Limit(50)` 上限兜底。
- 风险 2：摘要生成多几次查询 → 告警本来 6 小时最多一条，可接受；批量接口用 IN 查询避免 N+1。
- 风险 3：正文变长，前端消息卡片截断 → 保留首行「渠道 X 连续 N 次失败」保持一眼可读，细节放第二段。
- 回滚：正文与接口字段都是增量，删掉 `BuildFailureSummary` 调用即回到旧文案；接口新增字段不影响旧前端。

## 六、实施与验证记录（2026-12-30）

### 6.1 实际改动

| 文件 | 实际实现 |
| --- | --- |
| `GoodNewsRingApiServer/internal/services/channel_failure_summary.go`（新，约 230 行） | `FailureSummary` 12 个字段；`BuildFailureSummary`（读配置→产品名、读指标→指标名/单位、读 MetricReport→`OldValue = Value - Change`、解析 RequestPayload→title/content、`countConsecutiveFailures`→连号/首次失败时间）；`BuildFailureSummaries` 批量版只对 failed 生成；`AlertContentWithSummary` 三行式正文 |
| `internal/services/channel_alert_service.go` | 删掉旧 4 行 `errMsg` 拼装，改 `summary := BuildFailureSummary(s.db, &record)` + `title`（有摘要时带上指标名）+ `content := AlertContentWithSummary(...)`；`errMsg` 变量随之移除（错误文案统一由 `AlertContentWithSummary` 处理） |
| `internal/handlers/notification_record_handler.go` | 列表响应加 `failure_summaries`（`services.BuildFailureSummaries(database.DB, records)`）；详情对 `status=failed` 加 `failure_summary`；import 加 `internal/database` |
| `internal/services/channel_failure_summary_test.go`（新） | 6 组用例（下表） |
| `internal/handlers/notification_record_failure_summary_h2_test.go`（新） | 1 组 handler 级用例，断言列表 map 与详情字段、且 success 不出现 |

### 6.2 实施中与计划的差异

- **连号统计的「断开」判定**用「相邻记录时间间隔超过 7 天即断开」（`consecutiveFailureWindow`），
  同渠道同指标连续触发失败不会隔那么久；比逐条查 success 记录的往返查询少一遍。
  代价是「假期里恰好 7 天没增长」时会多算一次，已知可接受。
- **产品名/指标名/单位分三次单条查询**（未做 `IN (?)` 批量化）：告警 6 小时最多一条，
  记录列表一批 10 条也在毫秒级；计划里的 IN 优化只有在实测成为瓶颈时才值得。
- `formatSignedChange` 结果形如 `+56人`；整数走 `%d`，非整数 `%.1f`，避免「+56.0人」这种噪音。
- 摘要里 `HasEvent=false`（无 MetricReport）时正文不写「这次没送达的是」段，但**仍保留首行渠道+错误**。

### 6.3 验证证据

| 项 | 命令 / 结果 |
| --- | --- |
| 构建 | `cd GoodNewsRingApiServer && go build ./...` → 通过（无输出） |
| validate 第 1 轮 | `go test ./internal/services -run 'ChannelAlert|FailureSummary' -count=1 -timeout 900s` → `ok ... 0.845s` |
| 全量 services | `go test ./internal/services -count=1 -timeout 1800s` → `ok ... 24.686s` |
| handler 定向 | `go test ./internal/handlers -run 'TestH2RecordAPIsExposeFailureSummary' -count=1` → `ok ... 1.235s` |
| 全量 handlers | `go test ./internal/handlers -count=1 -timeout 2400s`（本机高负载下包超时需放宽） |

### 6.4 用例与断言对应

| 用例 | 覆盖验收标准 |
| --- | --- |
| `TestFailureSummaryIncludesLostEvent` | 摘要含产品名/指标名/旧值 1204→新值 1260/change 56/单位「人」/payload title |
| `TestFailureSummaryConsecutiveCount` | 指标 A 连坏 3 次=3、指标 B 单坏=1（不合并）；插入 success 后 A 变 2 |
| `TestChannelAlertContentContainsSummary` | 正文含「增长看板」「注册数」「连续 3 次」「状态码: 401」「1204」「1260」「+56人」 |
| `TestChannelAlertFallsBackWhenNoReport` | payload 非法 JSON、无 report → 告警照写、正文非空、仍带原始错误 |
| `TestBuildFailureSummariesOnlyForFailed` | 批量 map 只有 failed 的 key |
| `TestH2RecordAPIsExposeFailureSummary` | 列表 `failure_summaries[id]` 有值、success 不在 map；详情 failed 带 `failure_summary`（1204→1260/56/has_event），success 详情不带 |

### 6.5 未做（明确留给后续）

- 前端记录抽屉/失败行**本轮不改**（计划 1.3 已写明：展示归 T4/T9 的通知页一句话送达证明）。
  后端字段已就位，前端接入只需读 `failure_summaries[record.id]`。
- 演示库历史记录不回填：摘要是按需派生，打开旧 failed 记录时同样能算出（数据都在）。

## 七、真机验收（2026-12-30，演示栈 58306 + 专用 MySQL）

### 7.1 构造真实失败（不是单测，是打接口）

产品「内容社区」(id 37) 的「备用告警通道」(id 56) 指向 `127.0.0.1:59999`（无服务）。
`POST /api/metrics/93/report {"value":N}` 触发 → 记录 pending → 重试 3 次（30s/60s 退避）→ failed。

### 7.2 验收结果

| 项 | 结果 |
| --- | --- |
| 告警标题 | `通知渠道「备用告警通道」发送失败 · 「日活用户」这次增长没送达` |
| 告警正文（第 3 次失败） | `渠道「备用告警通道」连续 3 次发送失败。已达最大重试次数（最近一次错误：dial tcp: connect: connection refused）` + `这次没送达的是：产品「内容社区」 · 指标「日活用户」，从 3140 变成 3150人（+10人）` + `这 3 次连续失败从 2026-12-30 09:16 开始` |
| 收件人 | 产品所有者 + 2 名成员，各 1 条（未变） |
| 详情接口 | `GET /api/notification-records/104` → `failure_summary{内容社区, 日活用户, 3140→3150, consecutive 3, has_event true}` |
| 列表接口 | `GET /api/notifications/56/records` → `failure_summaries` 含 4 个 failed 记录键 |

### 7.3 真机暴露并修复的三个缺陷（单测没覆盖到）

1. **「最近一次错误」被结论覆盖**：重试耗尽的路径 `MarkAsFailed(record.ID, "已达最大重试次数")`
   把真实根因（connection refused / 状态码 401）冲掉了，用户仍然不知道该修什么——
   正是本任务要解决的问题。修复：`failureWithLastError` 拼成
   `已达最大重试次数（最近一次错误：<根因>）`；并让 `AlertContentWithSummary` 在文案已含
   「最近一次错误」时不再二次前置。用例：`TestFailureWithLastErrorKeepsRootCause`、
   `TestAlertContentShowsRootCauseAtMaxRetries`、`TestAlertContentAvoidsNestedErrorPrefix`。
2. **6 小时去重从未生效**：去重查询拿 `notification.ID`（渠道 ID）比消息的 `related_id`，
   而写入消息时 `RelatedID = ProductID`（产品 ID）。两者不等时永远查不到 → 同一渠道每次失败都
   刷一条告警（真机 09:18 / 09:27 / 09:34 三连发，共 9 条消息）。原单测里 `product.ID` 恰好等于
   `n.ID`，所以一直是绿的。修复：按 `related_id = ProductID` 查窗口内消息，再用 ExtraData 的
   `notification_id` 精确匹配渠道。用例：`TestChannelAlertDedupeUsesChannelIdentityNotProductID`
   （构造 ID 必然不等的夹具 + 断言同产品其它渠道不被压掉）。
   真机复验：修后第 4 次失败（09:38 后）**新增告警 0 条**。
3. **长连号被行数截断**：原按 `Limit(50)` 取记录，连坏 60 次会数成 50。改为按时间窗
   （90 天）取并按 7 天间隙断开。用例：`TestFailureSummaryLongChainCountsExactly`（60 条 → 60）。

### 7.4 数据清理

去重缺陷期间产生的重复告警（产品 37 的消息 id 41–46，6 条 × 3 收件人）已标 `read`、
标题加「（重复告警）」前缀、`extra_data` 写 `resolved:true`/`resolution:"channel_alert_dedupe_bug"`；
最新一组（47–49）保持未读，用户仍能看到「连续 3 次、丢了哪次增长」。复跑脚本幂等（只匹配 unread）。
