# GitHub webhook 事件面收口：让真实事件接得进来（T5）

> 任务：T5 — GitHub webhook 事件面收口：让真实事件接得进来
> 日期：2027-01-02

## 问题

T4 用的是同一句话的两半：签名保证「请求确实来自 GitHub 仓库设置」，但**事件语义仍然接不住**。现状（`internal/handlers/github_webhook_handler.go`）：

1. `processGitHubEvent`（:126）按事件名写死六个分支，`default`（:140-143）只 `log.Printf("Unsupported GitHub event type: %s")` 然后 `return nil`。用户在 GitHub 的 Recent Deliveries 里看到的是一条 `200 Webhook processed successfully`——**投递成功，内容被扔了**。他没法知道自己的 `release`、`organization`、`deployment` 事件从来没被处理过。
2. `handleStarEvent`（:147-167）不看 `action` 的语义，created 与 deleted 都拿 `repository.stargazers_count` 快照写同一条 `github_star` 曲线，`Message` 一律 `GitHub webhook: created/deleted`。取消 star 与新增 star 在曲线上长得一模一样，用户看到的是「增长 -1」而不是「有人取消了 star」。
3. `recordWebhookMetric`（:236-241）在指标不存在时 `log` 后 `return nil`——这一条是对的（没配指标就不该写数），但响应里没有任何字段能区分「入库了」与「没入库」，用户排查「我的 star 怎么没涨」时无从下手。
4. `release` 事件完全没有分支。对一个开源产品，「发了一个版本」是最值得播报的一次事件，现在它连日志都只有一行 `Unsupported GitHub event type: release`。

## 设计

核心是把「处理结果」从 `error`（只有成功/失败二元）升级成一个**可回填到响应的结构化结果**：

```go
type webhookOutcome struct {
    EventType   string  // X-GitHub-Event
    Action      string  // payload.action（没有则为空）
    Inserted    bool    // 是否真的写了一条 MetricReport
    Ignored     bool    // 是否被明确跳过（不是因为错误）
    Reason      string  // 跳过原因，便于用户在 Recent Deliveries 里读
    MetricType  string  // 命中/未命中的指标类型
    Value       float64 // 写入的数值
    Change      float64 // ReportMetric 算出的变化量
    ReportID    uint    // 落库的报告 ID
}
```

响应固定回填 `event` / `action` / `inserted` / `ignored` / `reason` / `metric_type` / `value` / `change` / `report_id`，外加既有的 `signature_verified` / `secret_set` / `warning`。**这条响应就是用户在 GitHub Recent Deliveries 里看到的 body**，一次点击就能核对「我发的这条到底做了什么」。

各分支的行为收口：

| 事件 | action | 行为 |
| --- | --- | --- |
| `star` | `created` | 读 `stargazers_count` 快照写 `github_star`，`Message` 标注「新增 star」 |
| `star` | `deleted` | 同样写快照值，`Message` 标注「取消 star」，与新增在曲线上可区分 |
| `star` | 其它 | `ignored`，`reason=unsupported_action` |
| `fork` | 任意 | 读 `forks_count` 快照写 `github_fork` |
| `issues` | `opened/closed/...` | 读 `open_issues_count` 快照写 `github_issue` |
| `pull_request` | 任意 | 读 `open_issues_count` 快照写 `github_pr`（沿用既有简化口径） |
| `push` | — | `ignored`，`reason=noop_event`（推送本身不改计数，明确告诉用户不是程序出错） |
| `ping` | — | `ignored`，`reason=ping`（webhook 配置自检，本来就是探活） |
| `release` | `published` | 按 `release.tag_name` 去重后累计发布次数，写 `github_release` |
| `release` | 其它（`unpublished/edited/...`） | `ignored`，`reason=unsupported_action` |
| 其它事件 | 任意 | `ignored`，`reason=unsupported_event`，**零写入** |

`release` 的计数口径要写死在文档里，因为它是"事件型"而不是"快照型"指标：GitHub 的 release payload 里没有「本仓库历史发布总数」，只有这一次的 tag。做法是**数库里已有的 `github_release` 报告条数**（`value = 之前报告数 + 1`），并用 `tag_name` 去重——同一条 tag 重复投递（GitHub 重试、用户手点 Redeliver）不会把计数刷上去。`Message` 带出 tag 名，用户看到的是「发布 v1.2.0」而不只是一个数字。

## 边界与风险

- **`github_release` 是事件型指标，不能手动同步**：`SyncGitHubData` 对 GitHub 指标类型取的是快照计数，release 数在 GitHub REST API 里要分页遍历，不在 `FetchRepoInfo` 里。`GitHubMetricValue` 增加 `github_release` 会连带把 `isGitHubMetricType` 变宽，所以：`GitHubMetricValue` 保持**不**认 `github_release`（快照取不到），`SyncGitHubData` 对 `github_release` 走既有 `!isGitHubMetricType` 分支返回 400 + 明确文案。手动同步按钮在指标页只对快照型出现（前端按 `isSnapshotSyncable` 判断，这次不加）。
- **`release` 指标不会被自动创建**：`createGitHubMetrics` 自动建的是 5 个快照型指标，自动加一个「发布次数 0」的指标会让只想看 star 的用户多一条空曲线。`github_release` 由用户按需创建（指标类型下拉新增 `GitHub Releases`），或由场景/AI 助手按类型创建。
- **无指标时不算失败**：指标不存在仍是 `inserted=false, ignored=true, reason=metric_not_configured`，HTTP 200。这是既有行为（`TestH2GitHubWebhookStarNoMetricNoOp` 等 6 条用例锁定），保持。
- **payload 缺字段仍是 400**：`star` 缺 `action` 或 `stargazers_count` 现在是 500（`error` 分支）；改成 400 更符合「你发的 payload 有问题」，但会动既有 12 条断言 500 的用例。**本次不动**，保留 500，避免把「收口」做成「顺手改错误码」。
- **`release` 去重要和并发对齐**：与 `MetricService.ReportMetric` 一样按指标 ID 分片加锁——但去重查询在 handler 里做。做法是复用 `metric_service.go` 的 `metricReportKeyMutex`（同包内不可见）→ 改为在 `recordWebhookMetric` 的 release 分支用同一把 `ReportMetric` 内锁做不到，因此**新加一个 handler 侧的 `releaseDedupeMutex(metricID)` 与计数放同一次临界区**，然后把 report 交给 `ReportMetric`（它自己再加锁，是可重入的安全顺序：外层锁 → 内层锁，无反向路径）。
- **回归面**：`github_webhook_handler_h2_test.go` 37 条既有用例必须全绿。其中 `TestH2GitHubWebhookUnsupportedEventNoOp` 只断言 200，`ignored:true` 是新字段，不冲突；`issues/pull_request/fork/star created` 的正常路径必须仍 `inserted=true`。
- **回滚点**：新增字段与分支都是「读旧行为 + 加返回字段」，`git revert` 单次提交即可回到 T4 状态；`github_release` 指标只影响新建指标，已存在的产品不受影响。

## 测试计划

后端（`internal/handlers`）：

1. `TestGitHubWebhook_UnsupportedEventIsIgnoredWithZeroWrites` — `X-GitHub-Event: deployment_status`，响应 200 且 `ignored=true`、`event=deployment_status`、`reason=unsupported_event`，`MetricReport`/`ScreenEvent` 计数均为 0。
2. `TestGitHubWebhook_StarDeletedDistinguishedFromCreated` — 先建 `github_star` 指标与一条 value=5 的历史报告；`created` 带 `stargazers_count:6` → `inserted=true, change=+1, action=created`；再 `deleted` 带 `stargazers_count:5` → `inserted=true, change=-1, action=deleted`，且两条 `Message` 分别含「新增」「取消」。
3. `TestGitHubWebhook_StarUnsupportedActionIgnored` — `action: edited` → `ignored=true, reason=unsupported_action`，零写入。
4. `TestGitHubWebhook_ReleasePublishedCountsUniqueTags` — 建 `github_release` 指标，连发 `published` 两条不同 tag → 曲线值 1、2，`message` 含 tag；重复投递同一 tag → `ignored=true, reason=duplicate_release`，报告数不变；`unpublished` → `ignored=true, reason=unsupported_action`。
5. `TestGitHubWebhook_ResponseCarriesOutcomeForRecentDeliveries` — star created 正常路径：断言响应 JSON 同时含 `event/action/inserted/report_id/value/change`。
6. `TestGitHubWebhook_NoMetricIsIgnoredNotError` — star created 但没建指标 → 200、`inserted=false`、`ignored=true`、`reason=metric_not_configured`。

前端（`GoodNewsRingWebPage`）：`src/pages/ProductDetail.test.tsx` 追加一条「Webhook 卡片列出支持的事件与 release 前提」的渲染断言（不改交互）。

## 文档

`docs/plans/2027-01-02-github-webhook-event-surface.md`（本文）+ `docs/README.md` 索引一行。
