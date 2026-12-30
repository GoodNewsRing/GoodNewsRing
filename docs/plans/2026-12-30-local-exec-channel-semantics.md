# T6 通知渠道失败语义分层：本地执行型渠道不进服务端失败链路

日期：2026-12-30 · 任务：T1（goal 内编号 T6）· 前序调研：`docs/notes/2026-12-30-notification-truth.md`

## 一、问题（真机实锤，不是推测）

`NotificationService.SendNotification` 对 `browser_push` 返回
`NewNonRetryableError("BROWSER_PUSH_LOCAL", ...)`（`notification_service.go:233-238`）。这个返回值本身是对的
——服务端确实没有可执行的发送动作，不能返回 nil 冒充送达。错的是**消费方**：

| 消费方 | 位置 | 发生了什么 |
| --- | --- | --- |
| 评测器 | `notification_evaluator.go:136-159` | 非重试错误 → `MarkAsFailed` + `NotifyChannelFailure` |
| 重试 worker | `retry_worker.go:157,185` | 同一支分流，同样 `MarkAsFailed` + 告警 |
| 试响预览 | `dry_run_service.go:277` | 对本地渠道也「真发送」，必然失败，`send_error` 挂到预览结果 |
| 手动重发 | `notification_record_service.go:430` | 用户主动点重发 → 仍调服务端发送 → 再标一次 failed |
| 体检 | `health_check_service.go:216-240` | `broken/degraded → broken_channel`，`unknown → untested_channel` |
| 日报 | `digest_service.go:165` | `broken/degraded` 计入 `BrokenChannels`，日报正文写「有 N 个通知渠道最近发送失败」 |

演示库实测（2026-12-30）：

- `product_notifications` 里 `browser_push` 共 6 条（id 61–66，产品 39–44）；
- 这 6 条渠道下的 9 条发送记录 **100% 是 failed**；
- `messages` 中 `related_type='channel_failure'` 共 29 条，其中 **8 条**来自浏览器推送（产品 39–44 各 1–3 条）；
- 产品 38 的 21 条 webhook 告警是**真故障**，必须原样保留。

告警正文本身是错的事实：浏览器推送的实际送达走的是前端 `sendBrowserNotification`
（`ProductDashboard.tsx:511` 的 `browser_ping` 动作 + 通知页本地测试按钮），服务端从未是它的投递方，
「这意味着增长发生时，这个渠道不会再真实送达」这句纯属误判。

## 二、设计决定

### 2.1 引入中性终态，而不是复用 success/failed

新增记录状态 `local_exec`（`models.NotificationStatusLocalExec`）：

- 不用 `success`：服务端没有送达任何字节，记 success 会污染送达统计，并让
  `DetermineAvailability` 把「从没验证过的本地渠道」读成可用；
- 不用 `failed`：失败是「本该送达但没送达」，本地渠道压根不该由服务端送达；
- 中性终态不参与 `GetPendingRetries`（不会进重试队列），不参与 `failure_count` 统计。

### 2.2 「本地执行型」是可增长的集合，集中一处判定

`models.ProductNotification.IsLocalExecOnly()` + 自由函数
`models.IsLocalExecOnlyType(t)`：当前只有 `browser_push`，注释写明新增本地动作型渠道时只改这里。
services 层再包一个 `services.IsLocalExecChannel(n)` 供调用方统一使用。

### 2.3 四支消费方都分流，不留半条链路

- 评测器：不 Send、直接写 `local_exec` 记录（带 `CHANNEL_LOCAL_FALLBACK` 说明 + 指向前端动作的指引），不告警；
- 重试 worker：兜底——若遇到该类型记录直接落 `local_exec`，不告警（防历史 retrying 记录回流）；
- 试响预览：本地渠道不发 HTTP，标 `sent=false` + `local_exec=true` + 明确说明，前端据此提示；
- 手动重发：直接落 `local_exec` 并返回明确原因，不再制造新 failed。

### 2.4 体检/日报/可用性对本地渠道改口径

- 体检：本地渠道**不再**判 broken/unknown；只有从未配置动作时给一条 `info`（不扣分口径下 info 仍扣 3 分，
  因此仅在「无任何大屏动作」时才报）；
- 日报 `BrokenChannels` 只数真外部渠道；
- 列表接口 `availability[id].availability = "local"`（前端新增一档展示）。

### 2.5 存量噪音清理：增量机制码，不做破坏性全表改写

历史 8 条假告警不随代码修复消失，会继续让用户点开就烦。做法：

- 新增 `CHANNEL_LOCAL_FALLBACK` 系统消息：针对每条「只剩本地渠道失败证据」的产品，写一条「已改口径」的说明；
- 原 8 条 `channel_failure` 由一次性运维脚本（`.demo/` 下，不进仓库）标为已读并保留审计痕迹，
  不物理删除；脚本只在演示库执行，执行记录写进本文档。

**不改**：`browser_push` 的发送能力本身（仍返回明确错误，防止别处误当成功）。

## 三、改动清单

| 文件 | 改动 |
| --- | --- |
| `internal/models/notification_record.go` | 新增 `NotificationStatusLocalExec`；`NotificationStats.Availability` 增加 `AvailabilityLocal` |
| `internal/models/product_notification.go` | 新增 `NotificationType.IsLocalExecOnly()`、`IsLocalExecOnlyType()`、`IsLocalExecOnly()` |
| `internal/services/notification_service.go` | 新增 `IsLocalExecOnlyError(err)`（识别 `*NotificationError` 的 `local_exec_only` 标志 / `BROWSER_PUSH_LOCAL` 码） |
| `internal/services/notification_evaluator.go` | 本地渠道分流：不 Send、写 `local_exec`、不告警 |
| `internal/services/retry_worker.go` | 同样分流兜底 |
| `internal/services/dry_run_service.go` | 本地渠道不发送，标 `local_exec` |
| `internal/services/notification_record_service.go` | `RetryRecord` 本地渠道落 `local_exec`；新增 `MarkAsLocalExec`；`GetAvailability` 对本地渠道判 `local` |
| `internal/services/health_check_service.go` | 本地渠道不进 broken/unknown 判定 |
| `internal/services/digest_service.go` | `BrokenChannels` 只数外部渠道 |
| `internal/services/local_exec_fallback_service.go`（新） | 一次性口径修正消息 `CHANNEL_LOCAL_FALLBACK` |
| `internal/handlers/product_notification_handler.go` 等 | 试响响应带 `local_exec` |
| 前端 `ProductNotifications.tsx` | 记录状态多一档「本地执行」；可用性多一档「浏览器内提醒」 |

## 四、测试计划（validate 覆盖）

1. 本地执行型渠道在评测器里**不产生 failed、不写 channel_failure**，产生 1 条 `local_exec` 记录；
2. 真实 webhook 4xx 仍然 failed + 写 channel_failure（防止「一刀切全放行」）；
3. 重试 worker 遇到本地渠道记录落 `local_exec`、不写告警；
4. `GetAvailability` 对本地渠道返回 `local`，体检对仅含本地渠道的产品不出 `broken_channel`/`untested_channel`；
5. 日报 `BrokenChannels` 不把本地渠道计入；
6. 试响预览对本地渠道 `Sent=false`、`LocalExec=true`。

validate：`go build ./... && go test ./internal/services -run 'ChannelAlert|LocalExec|BrowserPush' -count=1`（strict，连续 3 轮）。

## 五、风险与回滚

- 风险 1：新增状态值 `local_exec` 前端未识别 → 前端同步新增映射，且后端字符串长度 20 足够。
- 风险 2：真实渠道被误判为本地型 → `IsLocalExecOnly` 用**白名单枚举**（仅 `browser_push`），
  绝不用「发送返回 BROWSER_PUSH_LOCAL」之外的启发式；测试 2 专门守这条。
- 风险 3：存量 failed 记录让统计看起来仍然很红 → 不回填状态（历史是真实发生过的失败），
  仅通过 `local_exec` 记录保证今后不再增长，并在本文档记录存量口径。
- 回滚：单点集中在 `IsLocalExecOnly` 与 `local_exec` 分支，回滚即恢复旧行为（假告警也会回来），
  因此同时保留 `CHANNEL_LOCAL_FALLBACK` 的说明消息，用户能读懂为什么会话里少了这类告警。

## 六、实施与验证记录（2026-12-30 落地）

### 6.1 实际落地的分流点

| 分流点 | 位置 | 行为 |
| --- | --- | --- |
| 渠道判定 | `models/product_notification.go` `IsLocalExecOnlyType` / `IsLocalExecOnly` | 白名单只有 `browser_push`；新增渠道必须显式加入，防止把真渠道误判成「本地」 |
| 错误判定 | `services/notification_service.go` `IsLocalExecOnlyError` | 只认 `*NotificationError` 的 `Code == LocalExecOnlyCode`，**不做文案匹配**（避免改一句中文就把真失败静默掉） |
| 评测器 | `notification_evaluator.go` `evaluateAndSendSingle` | 本地渠道记录初始状态直接 `local_exec`，写 `ResponsePayload=LocalExecNote`，不调 `SendNotification`；失败分支兜底 `IsLocalExecOnlyError → MarkAsLocalExec` |
| 重试 worker | `retry_worker.go` `processRetry` | 第 131 行读到配置即判本地渠道 → `MarkAsLocalExec` 并 return，`retry_count/NextRetryAt` 清空，不进「已达最大次数」「请求内容损坏」两条失败分支 |
| 手动重发 | `notification_record_service.go` `RetryRecordNow` | 同一判定，直接收成中性终态 |
| 日报记录 | `notification_record_service.go` `RecordDigestSend` | 本地渠道的日报记录同样是 `local_exec` |
| 告警入口 | `channel_alert_service.go` `NotifyChannelFailure` | 读完配置立即 `if IsLocalExecChannel { return false, nil }`，任何遗漏路径都写不出假告警 |
| 体检 | `health_check_service.go` switch 新增 `case AvailabilityLocal` | 不判 broken，也不判 untested |
| 日报正文 | `digest_service.go` `BuildDigest` | 本地渠道不计入 `BrokenChannels` |
| 可用性 | `notification_record_service.go` `GetAvailability` | 读配置判本地则覆盖 `Availability=local`；读配置失败按外部渠道处理（保守） |
| 试响预览 | `dry_run_service.go` | 命中本地渠道 `LocalExec=true`、`SendErr=LocalExecPreviewHint`，不发、不记手动测试 |
| 试测接口 | `product_notification_handler.go` `TestNotification` / `TestNotificationConfig` | 200 + `local_exec`/`needs_browser`/`test_success=false` + `availability=local`，不再 500、也不再写失败记录 |
| 一键试测 | 同上 `TestAllNotifications` | browser_push 的可用性标 `local` 而不是 `unknown` |
| 前端 | `ProductNotifications.tsx` 可用性列 + 记录状态 | `local` 不给成功图标、不显示时间戳，Tooltip 说明「服务端不投递」；记录状态新增 `local_exec`「浏览器内送达」 |

### 6.2 验证证据

- 构建：`cd GoodNewsRingApiServer && go build ./...` 成功；14 个改动文件 `gofmt -l` 全部干净。
- 定向测试：`go test ./internal/services -run 'ChannelAlert|LocalExec|BrowserPush' -count=1` **连续 3 轮** `ok`（约 1.1s/轮）。
- 新增测试（`internal/services/local_exec_channel_test.go`）：
  - `TestLocalExecChannelDoesNotProduceFailureOrAlert`：真实触发 2 次 → 2 条 `local_exec`、`error_message` 为空、`next_retry_at` nil、`messages` 中 `channel_failure` 计数 0、`GetAvailability=local`；
  - `TestRealWebhookFailureStillAlerts`：webhook 配置坏 JSON → 仍 `failed` + 写告警 + 可用性 broken（防「一刀切静默」）；
  - `TestRetryWorkerOnLocalExecChannelStaysNeutral`（exhausted / bad-payload / in-flight 三个子用例）：重试 worker 不重试、不告警、不产生 failed；
  - `TestChannelAlertIgnoresLocalExecChannel`、`TestHealthCheckSkipsLocalExecChannel`、`TestRetryRecordNowOnLocalExecChannelEndsNeutral`、`TestRecordDigestSendOnLocalExecStaysNeutral`、`TestIsLocalExecOnlyTypeWhitelist`、`TestIsLocalExecOnlyErrorRequiresCode`。
  - 原有两条「用 browser_push 当无网络渠道」的重试用例（`TestRetryWorker_ProcessRetriesNonRetryableAndExhausted` / `TestRetryWorker_ProcessRetry_BadPayload`）改用 Telegram / Slack：它们验证的是外部渠道的重试语义，继续用本地渠道会与新语义冲突。
- 回归：`go test ./internal/services -count=1` 全绿（26.9s）；`go test ./... -count=1` 中除 `internal/handlers` 因本机高负载 600s 包超时外全部 `ok`（见 6.3）。`internal/handlers` 定向通知测试 `go test ./internal/handlers -run 'TestH2TestNotification'` 全绿。
- 前端：`npx tsc --noEmit` 退出 0；`vite build` 成功；`vitest run src/pages/ProductNotifications.test.tsx` 52/52 通过，`src/i18n/i18n.test.ts` + `src/pages/i18n-no-hardcoded-chinese.test.ts` 90/90 通过。

### 6.3 真机演示栈验收（重建二进制 + 前端后）

| 检查 | 结果 |
| --- | --- |
| `POST /api/notifications/61/test`（browser_push） | 200，`{"availability":"local","local_exec":true,"needs_browser":true,"test_success":false}` |
| `POST /api/notifications/test-config`（未保存 browser_push） | 200，`local_exec=true, needs_browser=true` |
| `POST /api/metrics/100/report {"value":777}`（产品 39 唯一渠道是 browser_push） | 201，落 1 条记录 id=92：`status=local_exec`、`error_message` 空、`response_payload=本地执行型渠道…`、`retry_count=0`、`next_retry_at=NULL`；该时间窗内 `channel_failure` 新增 **0** 条 |
| `GET /api/products/39/notifications` | `availability["61"].availability = "local"` |
| `GET /api/products/39/health-check` | 200，`issues: []`，`score 100`，无 `broken_channel`（产品 40/41 只剩 `stale_metric`，与渠道无关） |

### 6.4 存量噪音清理（一次性脚本，不进仓库）

`.demo/cleanup-local-exec-alerts.sh`（`.demo/` 已被 `.gitignore` 覆盖；口令只从 `GNR_DEMO_MYSQL_PASSWORD` 读，不落盘）：

- 目标：`related_type='channel_failure'` 且仍是 `unread`、且 `related_id` 是只挂了 browser_push 的产品、且未 resolved 的消息；
- 处理：`status=read`、标题加「（已改口径）」前缀、正文追加口径更正说明、`extra_data` 追加 `resolved:true` / `resolved_at` / `resolution:"local_exec_reclassified"`（与「渠道恢复」同一个闭环字段，前端 `Messages.tsx` 无需改动即可显示已恢复）、**不物理删除**保留审计痕迹；
- 执行结果：命中 8 条（id 29–36），执行后 `still_unread_local_fake_alerts=0`，产品 38 的 6 条未读真 webhook 告警 `real_webhook_alerts_untouched=6` 原样保留；复跑幂等（0 命中）。
- 踩坑记录：首版用 `NOT (extra_data->>'$.resolved')` 过滤，JSON 键缺失时表达式是 SQL NULL，谓词恒假 → 0 命中。改成 `COALESCE(JSON_UNQUOTE(JSON_EXTRACT(...)), 'false') <> 'true'` 后正确命中 8 条。
