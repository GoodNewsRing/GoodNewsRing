# 提醒兜底链：主力渠道坏了，还有一条能送到（T3）

## 要解决的痛点

用户在一条指标上配了两三个渠道，最典型的组合是「企业微信群 + 邮件」。企业微信机器人 key 过期或 IP 白名单变了，返回 401；钉钉限流返回 429；飞书偶发 502。**这几种都是暂时的、可修的**，但当前实现里一次失败就意味着这条提醒当天彻底收不到——站内告警只能在事后告诉你「你的渠道坏了」，它没法把那条「指标涨了 30%」送到你手上。

「主 → 备」在用户心里一直是存在的（「先发群，发不出去再发我邮箱」），产品里却没有任何地方能声明它。要么每条渠道命中都各发一遍（同一件事响两次），要么只发主力渠道（主力坏了就丢消息）。

## 设计

### 挂在渠道上，而不是新增一张策略表

`product_notifications` 新增一列 `fallback_notification_id`（指向**本渠道**的后备渠道，`models/product_notification.go`）。语义：

- 空（NULL/0）= 老行为，一个分支都不多走：主力失败就是失败，照旧落 `failed` 记录、照旧进 6 小时冷却告警。
- 非空 = 主力失败后沿这条链继续试，成功即停。

不做「策略表 + 主备组合」的原因是：一个产品上往往只有一两对主备关系，新表要为它引入迁移、权限、AI 配置同步工具、前端表单四套改动；挂在渠道上则连 `notification_evaluator` 的既有循环都能复用。

### 只在服务端能投递的失败上兜底

`DeliverWithFallback`（`internal/services/notification_fallback.go`）的判定顺序：

1. `db == nil`、未配后备、或主渠道本身是本地执行型（`browser_push`）→ 直接走老的 `SendNotification` 一次，**不发兜底**。这一条保证默认路径零变化。
2. 主力成功 → `Delivered = true`，轨迹为空。
3. 主力返回本地执行型错误（`BROWSER_PUSH_LOCAL`）或**不可重试**错误（4xx / 401 / 403）→ 不兜底，直接返回失败。理由：不可重试意味着地址/密钥错了，换一条渠道发出去只是掩盖配置错误，用户永远修不好它。
4. 主力可重试失败（超时 / 429 / 5xx）→ 记一条轨迹，沿 `fallback_notification_id` 往后走，链长上限 5、`visited` 防环。

候选只接受：**存在、同产品、已启用、非本地执行型**的渠道；任何一种不满足都只写一条轨迹（`FALLBACK_MISSING` / `FALLBACK_CROSS_PRODUCT` / `FALLBACK_DISABLED` / `FALLBACK_LOCAL_ONLY`）并停止，绝不越界到别的产品。

### 后备渠道不抢跑

`NotificationEvaluator.EvaluateAndSend` 会遍历该产品**所有**启用渠道。如果不处理，被声明为后备的渠道会在常规评估里自己先发一条——「主 → 备」会变成「两条都发」，兜底失去意义（`notification_evaluator.go` 的 `fallbackTargets` + `continue`）。这一条是 TDD 阶段由 `TestEvaluateAndSend_FallbackDeliveredIsSuccessWithTrace` 抓出来的真实缺陷：记录里 `delivered_by=0`，说明主力那条被后备自己那次成功覆盖了。

### 一条消息只落一条记录

一次投递无论试了几条渠道，只写一条 `notification_records`：

- `notification_config_id` 仍是**主力**渠道（告警冷却仍按它算，不会因为换了后备就绕过 6 小时窗口）。
- `delivered_by_notification_id` 记录实际送达渠道（0 = 主力自己送的）。
- `fallback_attempts` 是 JSON 轨迹快照（每条试过的渠道 + 错误 + 是否可重试）。

读侧的 `DescribeRecordFallback`（`notification_fallback.go`）从这三列派生 `FallbackLanding`，`Kind` 只有两档：`fallback_delivered`（主力挂了、后备送到，**消息没丢**）与 `all_failed`（全都失败，**消息丢了**）。`Summary()` 出中文句给告警/旧客户端，`SummaryEn` 出英文句，`Kind` 给前端自己取本地化文案——避免把后端中文句子直接渲染到英文界面。

### 两档告警

| 情况 | 走哪条告警 | 正文 |
| --- | --- | --- |
| 主力失败、后备送达 | `channel_fallback_delivered`（新码） | 「主力渠道 X 发送失败，这次由 Y 送达 …… 这条消息没有丢，不用手动补发」+ 逐条失败原因 |
| 主力与后备全失败 | 既有 `channel_failure`（6 小时冷却不变） | 既有失败摘要 + 兜底轨迹 |

「后备送达」这一档刻意不进冷却窗口：它是**好消息**，用户不需要 6 小时后再被提醒一次；而「全失败」仍然走既有的冷却入口，避免主渠道持续坏掉时刷屏。

### 前端

- 通知列表「类型」列直接标注「后备 → 邮件」「兜底「企业微信群」」，配完马上能看出这条链生效没（`ProductNotifications.tsx`）。
- 记录列表状态列加「后备送达」/「全部失败」标签；详情抽屉分两档渲染：后备送达是橙色提示（明说「消息没有丢，不用手动补发」，并列出每条失败原因），全部失败是红色提示（引导用「重发」补上）。
- 编辑表单「高级配置 → 触发条件配置」新增「发不出去时改由谁送达」下拉：只列同产品、非浏览器推送的渠道，停用渠道置灰不可选，`allowClear` 清空时提交 `null`（否则后端收不到「取消」的意图）。

### 校验（保存时就拦住，而不是运行到一半才发现）

`validateFallbackNotification`（`product_notification_service.go`）拒绝：

- 自指；候选不存在；候选跨产品；候选已停用；候选是浏览器推送；本渠道是浏览器推送。
- 成环（沿候选自己的 `fallback_notification_id` 最多走 5 跳回到自己，或链上出现重复节点）。

`UpdateNotification` 会先写 `updates.ID = id` 再校验，保证编辑路径也走同一套规则（创建路径本来就有 ID 时同样生效）。

## 验证

后端（`GoodNewsRingApiServer`）：

```
go build ./...                                             → 通过
go test ./internal/services -count=1                        → ok
go test ./internal/services -run 'Fallback' -count=1        → ok（11 个用例）
go test ./... -count=1                                      → 全绿
```

`internal/services/notification_fallback_test.go` 覆盖：无配置时默认路径只调一次（回归）、主力 500→后备 200、两条都失败、主力 401 不兜底、越界候选（不存在/跨产品/停用/本地型）、手工成环不无限循环、校验函数 8 种情况、读侧两档派生（含「failed 但无痕迹返回 nil」）、评估器端到端（落 success 记录 + 一条 `channel_fallback_delivered` 且 0 条 `channel_failure`）、全失败端到端（一条 failed 记录 + 一条 `channel_failure`）、重试 worker 路径。

前端（`GoodNewsRingWebPage`）：

```
npx tsc --noEmit -p tsconfig.json      → 0 错误
npm run build                          → 构建成功
vitest run src/pages/ProductNotifications.test.tsx → 70/70 通过
```

新增用例：记录列表区分「后备送达 vs 全部失败」+ 详情抽屉两档文案、后备下拉只列可用渠道并提交 `fallback_notification_id`、类型列显示兜底关系、新建不选后备时提交 `null`（保持老行为）。

## 遗留

- `fallback_attempts` 只保留最后一次投递的轨迹；重试成功后的轨迹会覆盖失败那次的（两者都是「这条消息怎么送到的」的真实片段，但历史不叠加）。
- 目前只支持单链（A → B → C），没有「多个后备并列尝试」；用户如果想让两条同时收，仍然是配两条独立渠道。
