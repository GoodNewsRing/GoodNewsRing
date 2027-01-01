# 一条消息坏掉后别再静默：推迟补发失败要说清丢的是什么（T7/T4）

## 一、用户处境

夜间勿扰窗口把夜里的变化折叠成一条，窗口结束补发。**如果补发那一次也失败了**，
用户手上只剩一条记录行「发送失败 + 状态码 401」和一句「渠道失败」的站内信。

于是用户会问三个问题，现状一个都答不上：

1. **这条消息是哪来的？** 它本来就排在今早 08:00 补发，不是白天一直在失败——
   记录上曾经写过这句说明，但在转成 `failed` 之后没人展示它。
2. **丢了多少？** 昨夜攒了 3 次变化、合计 +120，只写「失败」等于把积压一夜的账抹掉。
3. **只有这一条，还是这几夜都卡住了？** 「连续 1 次」与「连续 3 夜都补发失败」
   是完全不同的处境，用户的动作也应该不同。

## 二、现状实测（两轮探针，做完即删）

| 探针场景 | 实测结果 | 判断 |
| --- | --- | --- |
| deferred 记录补发失败（401 不可重试） | 确实写出 1 条 `channel_failure` 站内信；正文为「通知渠道「夜间渠道」发送失败 · 「星标」这次增长没送达 / 连续 1 次发送失败 / 这次没送达的是：…从 120 变成 150个（+30个）」 | 链路通，但**折叠账（DeferredCount=2、DeferredChange=50）一字未提**，标题还说「这次增长」 |
| 503 重试耗尽 + 跨 3 夜各一条 | 三条记录 `status=failed retry=3`、各带 `deferred_count=2`；6h 冷却只写 1 条告警（去重成立），但正文说「连续 1 次」 | **连号口径错了**：deferred 行不在扫描集合里 |
| 同一场景的恢复 | 恢复后写出 1 条恢复通知，`still unread alerts=0` | **恢复链路正常，本次不动** |

结论：验收 #1 前半条（进同一条告警入口）现状已成立，缺的是「说真话」——
折叠账丢失、连号口径错、标题套「这次增长」、日报 deferred 失败无专门说法、
指标 deferred 记录上没有说明句。

## 三、改动

### 3.1 后端

| 文件 | 改动 |
| --- | --- |
| `GoodNewsRingApiServer/internal/services/channel_failure_summary.go:41-48` | `FailureSummary` 新增 `deferred_confirmed` / `deferred_count` / `deferred_change` / `deferred_since` / `deferred_in_chain` |
| `.../channel_failure_summary.go:96-110` | `BuildFailureSummary` 从记录既有列取折叠账（`deferred_count`/`deferred_change`>0 即确认；次数按 1 起算，兼容上线前的旧记录），**不新增表、不重新求值** |
| `.../channel_failure_summary.go:181` | 值变化段：推迟来源改说「其中最后一次是从 X 变成 Y（+Z）」，避免让用户以为是单次变化 |
| `.../channel_failure_summary.go:193-206` | 新增推迟说明段：「这条是夜间勿扰推迟后补发的：昨夜共 N 次变化，合计 +X，今天早晨补发也没送达（原发生于 01-02 15:04）」；单次变体单独成句 |
| `.../channel_failure_summary.go:211-214` | 连号段补一句：「其中 N 次是夜间勿扰推迟后的补发——这几个早晨的消息都卡在这一条渠道上」 |
| `.../channel_failure_summary.go:252-280` | 日报口径同步：`AlertContentForDigest` 加「这份摘要是撞上夜间勿扰、推迟到窗口结束后补发的（原定 MM-DD HH:MM），补发这一次也没送达」，连号段加「其中 N 份是被夜间勿扰推迟后补发失败的」 |
| `.../channel_failure_summary.go:300` | `countConsecutiveFailures` 扫描集合从 `failed` 扩到 **`failed ∪ deferred ∪ success`**：deferred 是「还没发出去的失败项」，success 是**断点**（渠道恢复过就必须断）；`pending`/`processing`/`retrying` 既不断开也不计数（既不是丢了也不是送达了） |
| `.../deferred_briefing.go:62-70` | 抽出 `DeferredRecordNote(resumeAt)`：「夜间勿扰，推迟到 15:04 补发」 |
| `.../notification_record_service.go:302` / `notification_evaluator.go:207` | 指标与日报两条 deferred 路径都写同一句说明到 `response_payload`，补发失败后仍留在记录上 |

### 3.2 前端

| 文件 | 改动 |
| --- | --- |
| `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx:1888-1892` | `status=failed` 且有 `response_payload` 时展开展示推迟说明（`data-testid=record-deferred-note`）——否则用户看到「失败 + 401」会以为白天一直在失败 |
| `.../ProductNotifications.tsx:1896-1913` | 折叠账展示条件从 `status==='deferred'` 改成只看 `deferred_count>=2`（`data-testid=record-deferred-folded`），failed 时标题改「夜里攒的（补发失败）」 |
| `.../ProductNotifications.tsx:208` | `NotificationRecord` 注释写明这两列不随状态失效 |

## 四、验证

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端构建 | `cd GoodNewsRingApiServer && go build ./...` | 0 错误 |
| 后端全量 | `go test ./internal/services -count=1` | `ok ... 12.484s` |
| 验收 #3 指定 | `go test ./internal/services -run 'Retry\|ChannelAlert\|QuietHours' -count=1` | `ok ... 3.006s` |
| 前端类型 | `cd GoodNewsRingWebPage && npx tsc --noEmit -p .` | `TSC_EXIT=0` |
| 前端通知页 | `npx vitest --run src/pages/ProductNotifications.test.tsx` | `Test Files 1 passed`，`Tests 66 passed` |

新增 7 条后端回归测试（`internal/services/deferred_failure_alert_test.go`）：

1. `TestDeferredFailureSummaryCarriesFoldedOvernightNumbers` — 折叠账进正文与摘要字段，且**不含**「这次增长」；
2. `TestDeferredFailureSummarySingleCountSaysJustDeferred` — 单次推迟不硬编「昨夜共 1 次变化」；
3. `TestConsecutiveFailuresCountsDeferredRecordsAcrossNights` — 跨 3 夜 deferred 失败 → 连号 3、`DeferredInChain=3`；
4. `TestConsecutiveFailuresIgnoresInFlightRecords` — `failed/retrying/deferred/failed` 连号 2，插入一次 success 后断面正确；
5. `TestDigestDeferredFailureExplainsTheQuietHoursResend` — 日报口径说「原定 12-31 07:00」，且不借用指标措辞；
6. `TestRetryWorkerDeferredFailureAlertCarriesFoldedNumbers` — 端到端走 `ProcessRetries`，落 failed、恰好 1 条告警、正文带折叠账、记录上留着推迟说明；
7. `TestEvaluatorDeferredRecordCarriesResumeNote` — 真实 `EvaluateAndSend` 撞勿扰窗口，落 deferred 且 `response_payload` 带补发时刻。

新增 1 条前端测试：`failed record keeps the overnight deferral note and the folded numbers`
（failed 状态下 `record-deferred-note` 与 `record-deferred-folded` 同时可见，后者标题为「夜里攒的（补发失败）」）。

## 五、遗留与边界

- **不新增去重**：仍用原有 6h 冷却窗口与恢复通知，本次只改文案与计数口径（回滚点是 `channel_failure_summary.go` 单文件 + 三处 `DeferredRecordNote` 调用）。
- **跨夜深链**：`DeferredInChain` 只数「本串里带折叠账的条数」，不代表那几夜的用户动作；若未来按周汇总，需要另算。
- **旧记录**：`deferred_count=0` 的存量 deferred 记录（上线前无记账）不会被认成推迟来源，文案退回普通口径——宁可少说，不说错。
- **本地执行型渠道**：仍被 `NotifyChannelFailure` 的拦截挡在告警链路外，本次不涉及。
