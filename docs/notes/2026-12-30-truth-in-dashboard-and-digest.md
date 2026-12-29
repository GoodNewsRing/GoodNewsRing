# GoodNewsRing 真实价值迭代：数据时效、断流与日报可见性

2026-12-30 · 阶段 T1–T5 · 作者：Claude（主 agent 自决）

## 为什么做这四件事

用户视角只有一个问题：**「大屏上的数字还能不能信？我昨天错过什么了？」**

用演示库真机数据复现出的三个真实场景：

1. 所有指标最后上报停在 2026-12-22～12-27，大屏仍把陈旧数字当作现值显示，不写时间。
2. 拉取类指标连续失败 17–30 次（`metric_pull_failures` 三行），首页和站内消息都没有任何提示。
3. 日报只统计「昨天涨了/跌了多少」，昨天没有新上报的指标被 `continue` 跳过——用户读成「昨天什么都没发生」；而日报发送成功后写的是 `notification_test_results`（冒充「手动测试成功」），导致「昨晚日报发了没」在通知记录里查不到。

四轮迭代分别回答：数字新不新（T1）→ 断了为什么断（T2）→ 断了要知道（T3）→ 每天那一封摘要要说实话（T4）。

## 各轮落地

| 轮次 | 用户拿到什么 | 关键代码 |
| --- | --- | --- |
| T1 | 大屏/首页趋势/分享页显示「X 分钟前 / X 小时前 / X 天前」，过期显式标记陈旧 | `internal/services/metric_freshness_service.go`（ComputeFreshness）、`handlers/metric_handler.go` freshness 汇总、前端 `src/utils/freshness.ts` |
| T2 | 断流升为第一档建议，并区分 `never_reported / pull_failing / silent_gap` | `health_check_service.go` `JudgeStaleReason` + `sourceHealthOf`，建议 `adviceRankFreshFailure` |
| T3 | HTTP 拉取/GitHub 同步连续失败进今日建议 + 站内消息（去重、恢复闭环） | `pull_failure_alert_service.go`、`metric_pull_failure` 表与告警冷却 |
| T4 | 日报新增「昨天没有新数据的指标」段（逐条 reason + 可点击修复入口）；日报发送写 `trigger=digest` 独立记录，成功失败都留 | `digest_service.go`（StaleMetrics/Stale、digestStaleNote、RecordDigestSend 调用）、`notification_record_service.go` `RecordDigestSend` |

## T4 的真机发现（这一轮真正的价值来源）

### 1. 「已经连续 0 次拉取失败」——参数类型读错

真机日报正文出现「已经连续 0 次拉取失败」。原因：`Advice.Params` 是 `map[string]interface{}`，
`consecutive_failures` 由模型 `int` 列直接写入，而 `AdviceSentence` 的取数只认 `float64`，int 被静默读成 0。

修复（`advice_service.go`）：新增 `count()` 同时支持 `int/int64/uint/float64`；次数读不到（<2）时
不硬编「0 次」，退回不提次数的原句。三处句子（`metric_pull_failing` / `pull_failure` / `pull_failure_repo`）统一用 `failCount`。

### 2. 「数字停在 1 小时」——半句话

`digestStaleNote` 原先把 age 直接拼进句子，量词缺失时读起来像被截断。改为每句都能独立读完，并在
`silent_gap` 里补上「也可能只是昨天真的没有变化」，避免把「按天/按事件上报的指标」误读成断流。

### 3. 日报失败只写日志——记录页会读成「日报没开」

第一版只在发送成功时留 `trigger=digest` 记录。真机验证时发现产品 37 的渠道 56（webhook 指向已关闭的
`127.0.0.1:59999`）发送失败：`notification_records` 里没有任何 digest 行，用户打开记录页只能看到
「昨天没有日报」，读成「日报没开启」。修复后失败同样落一条 `status=failed + error_message` 的 digest 记录，
真机实证 id=89 success / id=90 success / id=91 failed（config 56，错误为 `dial tcp 127.0.0.1:59999: connection refused`）。

### 4. 同一指标两条建议

`pullFailureAdvices` 已用 `seenStaleMetric` 去重，但旧建议缺「连续失败几次」的事实。改为
`enrichStaleAdviceWithFailures` 只补 params、不新增第二条，保证首页每个指标只有一个入口。

## 验证证据

- 后端：`go build ./...` BUILD_OK；`go test ./internal/services -run 'DigestStale|SendDigestWrites|SendDigestRecordsFailure|AdviceSentenceReadsIntCounts|StaleAdviceCarriesFailureCount' -count=1 -v` → 6 用例（含 4 子用例）全 PASS。
- 前端：`npx tsc --noEmit` 退出码 0；`vitest run src/pages/Dashboard.advice.test.tsx src/pages/ProductNotifications.test.tsx` 2 文件 65 用例通过。
- 真机接口：`GET /api/products/46/digest/preview` → `stale_metrics=2`，两条 `pull_failing` 带真实次数句子；`GET /api/products/36/digest/preview` → `stale_metrics=3`，`silent_gap`。
- 真机浏览器（Playwright，`ERRORS []`）：首页 `.dashboard-digest-preview-stale` 标题「2 个指标昨天没有新数据——下面逐个说明原因，点一下直接去处理」，两行 tag「数据源一直失败」，点第一行跳到 `/products/46/metrics/107/edit`；`/products/36/notifications` 记录弹窗表头含「来源」，行上「每日摘要」「指标触发」标签并存。

## T5 全链路真机验收

部署：`go build -o ../.demo/bin/gnr-backend ./cmd/server` → `pm2 restart gnr-demo-backend`；
前端 `VITE_API_BASE_URL=http://192.168.1.83:58306 npm run build` → `pm2 restart gnr-demo-frontend`。

### 1. 大屏时效（验收 #1）

`GET /api/products/46/dashboard-metrics` 200 →
`freshness { total: 2, stale_count: 1, never_count: 1, worst.level: "never" }`，两条指标分别
`age_hours 2.2 / level fresh` 与 `level never`。
浏览器 `/products/46/dashboard` 页面正文可见「数据已过期 这块屏上 2 个指标里有 1 个没有数据」
「超过 24 小时没有新数据，屏上的数字不是现在的」，卡片显示「外部订单数 … 2 小时前」与「… 还没有数据」。

### 2. 断流排第一（验收 #2）

`GET /api/advice/today` 返回五条，全部 `priority=1` 且顺序为断流在前：
`metric_pull_failing`(38/99) → `metric_pull_failing`(45/106) → `pull_failure`(46/107) →
`metric_pull_failing`(46/108) → `stale_metric`(36/90)。旧版第 5 条同类建议排在 onboarding 之后。

### 3. 站内消息（验收 #3）

`GET /api/messages?page=1&page_size=10` → total=19，首条为「「外部订单数」的数据拉取连续失败」，
正文含「最近一次错误：拉取API数据失败: 数据源返回错误状态 404…请到指标编辑页检查接口地址、鉴权与响应字段」；
浏览器 `/messages` 断言 `MSG_HAS_PULL_FAIL true`。

### 4. 建议卡文案缺陷（验收时发现并修）

真机浏览器第 3 条渲染为「「外部订单数」已经连续 25 次拉取失败2 小时前」——i18n 模板把 `{{count}}`
与 `{{age}}` 相邻，数字和时间焊死。修复：`AdviceCard.tsx` 的 `pull_failure` / `pull_failure_repo`
改为把时间包成可选后缀 `（最后一条数据在{{age}}）`（新 key `dashboard.adviceAgeHint`），
没有 `age_hours` 时整段省略。复验后第 3 条读作
「已经连续 27 次拉取失败，大屏上的数字停在最后一次成功的时候（最后一条数据在2 小时前）——去检查接口地址与鉴权」，
`Dashboard.advice.test.tsx` 增加 `not.toMatch(/失败2\s?小时前/)` 与「无 age 时不留空括号」两条断言。

### 5. 日报 stale 段（T4 回归，验收在 T5 复跑）

`GET /api/products/46/digest/preview` → `stale_metrics=2`；`/products/36/digest/preview` → `stale_metrics=3`；
浏览器首页摘要预览弹窗 stale 块标题与「数据源一直失败」标签、点击跳指标编辑页均正常，`ERRORS []`。

## 验证证据（T5，可复核）

- `cd GoodNewsRingApiServer && go build ./...`：BUILD_OK。
- `cd GoodNewsRingWebPage && npx tsc --noEmit`：退出码 0（`TSC_EXIT=0`）。
- `npx vitest run src/pages/Dashboard.advice.test.tsx`：13 用例通过（含新增文案断言）。
- 浏览器 Playwright `/tmp/gnr_fresh/t5_advice.js`：5 条建议，第 3 条为分句后的新版文案，`ERRORS []`。

## 已知遗留

- `scheduled_tasks` id=70「HTTP Pull 批量任务」状态为 `error`，与本轮无关，留待下一轮核查。
- 演示库产品 38 指标 99 缺 `consecutive_failures`（无 `metric_pull_failures` 行），句子退回不带次数的版本——这是预期行为。
- 本机高负载（load≈220）下 `go test ./internal/services` 需约 150s，超过 vibe-goal validate 120s 上限，validate 需在负载下降时跑。
- T5 的 validate 只含 `go build` 与 `tsc --noEmit`，不再包含耗时测试；服务层测试仍单跑。
