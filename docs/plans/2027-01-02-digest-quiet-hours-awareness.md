# 夜间勿扰与日报互相知道（T2）

日期：2027-01-02
任务：goal `10-6b37c8` / T2（原编号 T5）

## 用户处境

用户设了夜间勿扰 22:00–08:00，希望夜里别被叫醒；同时把每日摘要设成 07:00（起床早的人很自然的选择）。
两件事单独看都合理，放在一起就天天撞车：旧实现里日报走 `SendDigestForProduct`，
**完全不看这个渠道自己的勿扰窗口**，于是「设了勿扰却每天 07:00 收到一条」。

另一面同样有害：如果为了让勿扰生效就把那天的日报丢掉，用户第二天只会看到「昨天没日报」，
会读成「日报没开」或者「我关掉了吗」。推迟与丢弃对用户是两件完全不同的事。

## 改了什么

### 1. 冲突判定与勿扰同一口径（`internal/services/quiet_hours.go`）

新增 `DigestQuietConflict(n *ProductNotification, at time.Time) (time.Time, bool)`：
把日报时刻构造到当天的 `time.Time` 上，再交给既有的 `NextQuietHoursEnd`。
口径与 `InQuietHours` 完全一致（`[start, end)`、跨午夜拆分），不另写一套钟点比较——
两份实现迟早会分叉，出现「列表说勿扰中、日报却按时发了」。

覆盖的边界（`digest_quiet_test.go` 的 9 个 case）：跨午夜前半段/后半段、正好在窗口起点、正好在窗口终点、
普通不冲突、没开日报、没开勿扰、时刻写坏、当天窗口（不跨午夜）。

### 2. 日报路径不再「看不见窗口」（`internal/services/digest_service.go`）

`SendDigestForProduct` 在逐渠道投递前先判冲突；冲突时：
- 不调用 `SendNotification`（夜里叫醒的代价不可逆）；
- 调用新增的 `RecordDigestDeferred` 落一条 `status=deferred`、`trigger=digest`、`next_retry_at=窗口结束` 的记录；
- 记录进同一个 `DigestRecords` 计数，另加 `DeferredDigests` 单独计数。

补发完全复用指标 deferred 的同一条链路：`retry_worker` 按 `next_retry_at` 捞，
正文前插入「夜间勿扰推迟，原发生于 HH:MM」，成功后 `MarkAsSuccess`。
所以日报补发也不需要另写一套 worker。

**为什么 `DeferredDigests` 要单独计数**：这部分没有「送达」，但不是失败。
混进 `DeliveryError` 会被读成渠道坏了，用户会去修一个没坏的渠道。

### 3. 接口带出结构化事实（`internal/handlers/product_notification_handler.go`）

`GET /api/products/:id/notifications` 新增 `digest_quiet`：

```json
{ "digest_enabled_count": 1,
  "channels": [{"notification_id": 1, "name": "微信", "digest_time": "07:00",
                "quiet_start": "22:00", "quiet_end": "08:00", "resume_at": "08:00"}],
  "pending_deferred": 2 }
```

`pending_deferred` 来自 `CountPendingDeferredDigests`（JOIN `product_notifications` 且带 `deleted_at IS NULL`）。
两条事实不能互相推出来：冲突说的是「按配置今天这条会被推」，待补发说的是「记录表里确实躺着 N 条还没发」。

### 4. 前端两条事实分开说（`ProductNotifications.tsx`）

横幅 `digest-quiet-banner`：
- 有配置冲突 → `warning`，逐渠道写「微信 07:00 → 08:00」，因为这是要用户去改配置的坑；
- 只有待补发 → `info`，「N 条日报正等待勿扰窗口结束补发」，这是一件事都不用做的当下状态；
- 都没有 → 不渲染。

中英双语都走 `l()`，没有新增外部依赖。

### 5. 任务日志不谎报「已发送」（`task_executor_service.go`）

`executeDailyDigestTask` 原来只要 `SendDigestForProduct` 没报错就 `sent++`。
整产品的日报都被勿扰推迟时，日志会说「成功 1 个产品」，而用户一间没收到。
改为按 `res.Delivered` 与 `DeferredDigests` 分桶，日志补一句「另有 N 个产品（M 个渠道）因夜间勿扰推迟」。

## 验证

- `go build ./...` → EXIT=0
- `go test ./internal/services -run 'TestDigestQuiet|TestBuildDigestQuiet|TestSendDigest' -count=1` → `ok ... 0.150s`
  - `TestDigestQuietConflictUsesInQuietHoursBoundary`：9 个边界 case，每个额外用 `InQuietHours` 复算一致性
  - `TestBuildDigestQuietSummaryListsConflictingChannels`：区分「没开日报 / 被禁用 / 冲突 / 正常」四种
  - `TestSendDigestDefersWhenDigestTimeFallsInQuietHours`：窗口内 0 次投递 → deferred 记录 `next_retry_at=08:00` → 待补发 1 条
    → 改到期后 `ProcessRetries` 真发出去，正文含「夜间勿扰推迟」且标题与摘要原文都在
  - `TestSendDigestOutsideQuietHoursStaysImmediate`：不冲突时照常投递、落 success、正文不带推迟说明
- 前端 `npx tsc --noEmit -p .` → EXIT=0；`npx vitest --run src/pages/ProductNotifications.test.tsx` 全绿

## 遗留

- 日报推迟只发生在「日报时刻本身落在窗口内」这一确定性冲突上；若用户把日报设在 08:00 整（窗口终点），
  按 `[start, end)` 不算冲突，这是刻意的（与指标触发的口径一致）。
- 一天多条日报（跨多个渠道）里若部分冲突，`Delivered` 由未冲突渠道决定，符合「至少一个真送到」的口径。
