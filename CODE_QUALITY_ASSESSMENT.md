# GoodNewsRing 代码质量评估（2026-10-06）

范围只覆盖 `GoodNewsRingApiServer` 与 `GoodNewsRingWebPage` 的行为保持重构。本文不声称修复鉴权、令牌权限、WebSocket JWT、SSRF、OAuth `state`、默认密钥、Webhook HMAC 或部署配置。通知渠道测试请求仍发往现有的 `POST /notifications/test`，请求体字段不变。

判定标准：重复逻辑、把纯决策嵌在过大的 handler/页面/服务里、死代码，或本次改动包里原本就失败的测试/格式门禁。

## 已修复

### 1. 创建与更新通知配置重复同一套触发策略

`GoodNewsRingApiServer/internal/handlers/product_notification_handler.go` 的 `CreateNotification` 与 `UpdateNotification` 各写了一遍：非法 `trigger_type` 拒绝、空类型默认 `any_change`、`max_retries <= 0` 默认 3、`retry_interval <= 0` 默认 30。两处一旦改偏，写入契约就会分叉。

抽出 `services.NormalizeNotificationPolicy`。HTTP 状态码与错误文案仍由 handler 返回，文案保持 `无效的触发类型，支持: any_change, absolute, relative`。

锁定测试：`GoodNewsRingApiServer/internal/services/notification_policy_test.go` 的 `TestNormalizeNotificationPolicy`。

### 2. 同一对模板错误包装写了两遍

同上文件，创建与更新都把 `TemplateRenderer.ValidateTemplate` 的错误拼成 `标题模板错误: …` / `内容模板错误: …`，空模板跳过。这是纯决策，却嵌在两个 HTTP 处理函数里。

抽出 `services.NotificationTemplateFieldError`，handler 仍把返回值放进 `400` 的 `error` 字段。

锁定测试：`notification_policy_test.go` 的 `TestNotificationTemplateFieldError`。该测试调用已交付的 `NotificationTemplateFieldError`，并用已交付的 `TemplateRenderer.ValidateTemplate` 作为校验函数。

### 3. GitHub 指标取值嵌在过大的 MetricHandler 里，类型名单写了两遍

`GoodNewsRingApiServer/internal/handlers/metric_handler.go` 约 780 行，同时做鉴权、JSON 绑定和 GitHub I/O。`isGitHubMetricType` 与 `SyncGitHubData` 里的 `switch` 各维护一份 `github_star` / `github_fork` / `github_watch` / `github_issue` / `github_pr`。名单漂移时，前置检查与取值会给出不同的 400。

抽出 `GitHubMetricValue`。`isGitHubMetricType` 与同步路径都调用它。未知类型仍是 `false` / 0，不改变错误响应文案。

锁定测试：`GoodNewsRingApiServer/internal/handlers/metric_github_value_test.go` 的 `TestGitHubMetricValue`。

### 4. 五个通知发送器复制同一份测试样本

`slack_notifier.go`、`discord_notifier.go`、`telegram_notifier.go`、`email_notifier.go`、`webhook_notifier.go` 的 `SendTest` 各自拼一份「测试指标 / 测试产品 / 100 / 150 / +50 / 50%」以及同一种时间格式。改一处不会带动其余渠道。

抽出 `services.SampleNotificationData(now)`。各 `SendTest` 改为 `SampleNotificationData(time.Now())`，字段与 `2006-01-02 15:04:05` 格式不变。`Unit` 仍为空。

锁定测试：`GoodNewsRingApiServer/internal/services/notification_sample_test.go` 的 `TestSampleNotificationData`。

### 5. WebHook 的 HTTP 方法默认值嵌在发送 I/O 里

`webhook_notifier.go` 的 `Send` 在创建请求前把空 `method` 写成 `POST`，其它值原样保留（包括小写 `get`，因此仍不会被当成 GET）。这个分支不需要网络。

抽出 `ResolveWebHookMethod`，`Send` 改为调用它。

锁定测试：`notification_sample_test.go` 的 `TestResolveWebHookMethod`。

### 6. 六个渠道表单复制变量占位符和表单合并

`GoodNewsRingWebPage/src/components/notifications/` 下 `WebHookConfig.tsx`、`EmailConfig.tsx`、`TelegramConfig.tsx`、`SlackConfig.tsx`、`DiscordConfig.tsx`、`BrowserPushConfig.tsx` 各有一份 `VARIABLE_PLACEHOLDERS` 和 `triggerChange`（`{ ...value, ...changedValue }`）。占位符 key 相同，文案走各自的 i18n 前缀。浏览器推送少 `{{change_percent}}` 与 `{{timestamp}}`。

抽出 `src/utils/notificationForm.ts`：

- `notificationVariablePlaceholders(translate, prefix, omitTokens)` 按原顺序生成 `{ key, desc }`，翻译键仍是 `` `${prefix}.${label}` ``。
- `mergeNotificationForm` 做原来的对象展开合并。

测试发送的 URL、`type` 和 `config` 字段没有改。

锁定测试：`GoodNewsRingWebPage/src/utils/notificationForm.test.ts`。

## 延期

- `metric_handler.go` 的鉴权、参数绑定、GitHub 拉取和 HTTP Pull 仍在同一个 handler。本次只抽出取值决策，不拆路由或权限判断。
- `internal/services/metric_service.go`（约 570 行）把入库、音频配置、HTTP API 指标令牌和通知扇出放在一个服务里。拆开会碰到数据库与外部调用，本次不动。
- `internal/services/notification_evaluator.go` 的 `CheckTriggerCondition` 与带原因的评估函数各有一套触发类型 `switch`。合并会碰到「是否发送通知」的行为，超出质量重构。
- 各 `*_notifier.go` 仍各自持有 HTTP 客户端、状态码判断和渠道载荷。Discord embed、Slack blocks、Telegram `sendMessage`、邮件 SMTP 并不相同，不能合成一次发送。
- 多个 handler 重复 `c.JSON(..., gin.H{"error": ...})`。抽公共响应器容易改掉中英文错误文案和状态码，本次不改。
- `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx`（约 1150 行）同时负责列表、编辑、记录和统计。整页拆分不在本次范围。
- `GoodNewsRingWebPage/src/contexts/ThemeContext.tsx`（约 1500 行）把主题目录、特效、排期和持久化放在一个 Provider。已有 `ThemeContext.test.ts`，本次不重写。
- `GoodNewsRingWebPage/src/pages/ProductDashboard.tsx`、`AlertEdit.tsx`、`AlertCreate.tsx` 同样偏大，本次不改。
- 前端渠道测试按钮与 API 的 `TestNotificationConfig` 路径不一致（客户端使用 `/notifications/test`）。按范围保持该路径和请求体。
- 2026-10-02 发布审计里的安全与交付问题不在本次修复。
- 仓库没有项目级 ESLint 配置，`npm run lint` 不作为本次门禁，也不新增规则。
- 改动前 `GoodNewsRingWebPage` 的 `npm test` 已有 3 个失败、401 个通过（`baseline-web-test.log`）：`src/i18n/i18n.test.ts` 里「key 必须是 namespace.key」和「顶层 key 必须落在命名空间白名单」两条，以及 `src/pages/AlertEdit.test.tsx` 的界面文案覆盖（20 秒超时）。本次没有改这两个文件，所以这三处仍是延期，不算已修复。改动后的 `npm test` 仍是这 3 个失败，405 个通过；多出来的 4 个通过来自 `notificationForm.test.ts`。机器较忙时，同一文件里的 page title 用例可能跟着那条超时一起失败，单独跑该文件时它通过。最终核验日志里没有这条失败。改动前和改动后 `npx tsc --noEmit` 退出码都是 0。`GoodNewsRingApiServer` 的 `go test ./...` 在改动前和改动后都是 `ok` 或没有测试。

## 明确没有改动的契约

- 不新增产品功能，不改 HTTP 路由注册、鉴权中间件和响应状态码约定。
- 通知测试请求体仍是 `{ type, config }`，渠道字段（如 `webhook_url`、`bot_token`、`chat_id`、`recipients`）保持原样。
