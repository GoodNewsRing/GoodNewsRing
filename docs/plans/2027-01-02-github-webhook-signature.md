# 安全收尾：GitHub Webhook 签名校验与 secret 配置（T4）

> 任务：T4 — 安全收尾：GitHub Webhook 签名校验与 secret 配置
> 日期：2027-01-02

## 问题

产品对接 GitHub 仓库是核心场景。webhook 入口 `POST /api/webhooks/github/:token` 用**产品级 webhook token** 认产品，而 `X-Hub-Signature-256` 一直是「暂时跳过」（原 `github_webhook_handler.go:66` 的 TODO）。后果不是抽象的「安全红线」，而是具体的：那条 URL 会出现在产品详情页、场景引导页、文档与别人截的图里，**任何看过它的人都能 POST 一条伪造的 star/fork 事件**，把用户的指标曲线、大屏事件与提醒全部刷起来。这个产品的价值建立在「曲线上的数字是真的」之上，数据完整性交给 URL 保密性就等于没有保证。

## 设计

签名能力的载体放在**产品**上，而不是新加一层策略：

- `products.webhook_secret`（varchar 255，可空）：GitHub 仓库 Webhook 设置里填的 Secret。为空 = 沿用老行为（跳过校验），老产品与既有集成零成本兼容。
- `products.webhook_secret_updated_at`：最近一次设置/清除时间，详情页回答「什么时候设的」。
- 明文入库、接口与日志一律不回显，只回 `webhook_secret_set` 布尔。它与既有 GitHub API Token 的处理一致（后者同样依赖 secret 列本身不对外暴露）。**没有做 AES 加密**，因为这是用户必须能「拿回去对一遍」的凭证：加密后就再也无法自证填的是不是同一个值，反而逼用户重新生成。

校验本身放在 handler 入口、读原始 body 之后、解析 JSON 之前：

1. `body` 早已由 `io.ReadAll(c.Request.Body)` 读成原始字节 —— 签名**必须**基于这些字节。改成 `ShouldBindJSON` 再重新序列化去算 HMAC，键序与空白都会变，GitHub 的签名永远对不上。
2. 产品未配置 secret：保持现状可用，但响应带 `secret_set=false` 与 `webhook_secret_not_configured` 提示，让用户知道这条路现在谁都能写。
3. 配置了 secret 且签名缺失 / 格式错 / HMAC 不匹配：`401`，**在读校验结果之前不碰任何指标、报告、大屏事件**——伪造请求连一条记录都不该落。
4. 比对用 `hmac.Equal`（常数时间），不按字节前缀比较。

设置/清除入口（PUT / DELETE `/api/products/:id/webhook-secret`）：

- PUT 留空 = 服务端生成 32 字节随机值（64 位 hex）；给了值则要求 8–200 字符。
- 响应里明文**只出现这一次**，供用户复制到 GitHub；之后任何读接口都不回显。
- 清除 = 回到老行为，响应再次提示「现在谁拿到 URL 都能伪造」。
- 写操作只允许产品所有者（成员能看 URL，但不该替所有者决定「谁能往曲线里写数」）；中间件沿用 `RequireUserToken + RequireProductAccess`。

前端在产品详情页的 GitHub Webhook 卡片里加一段状态区：已配置显示绿标 + 设置时间 + 「更换/关闭」；未配置显示橙字「任何拿到这条 URL 的人都能伪造 star/fork 事件」+「配置签名密钥」。设置弹窗支持手填或「帮我生成一个」，生成后立刻显示明文并提示「只显示这一次，请现在复制到 GitHub」。

## 改动文件

后端 `GoodNewsRingApiServer`：

- `internal/models/product.go`：新增 `WebhookSecret`（`json:"-"`）、`WebhookSecretUpdatedAt`。
- `internal/services/product_webhook_secret.go`（新）：`GenerateWebhookSecret`、`VerifyGitHubWebhookSignature`、`SetProductWebhookSecret`、`ClearProductWebhookSecret`、`ProductWebhookSecretState`，以及长度错误哨兵。
- `internal/handlers/github_webhook_handler.go`：入口签名校验，响应新增 `signature_verified` / `secret_set` / `warning`。
- `internal/handlers/product_handler.go`：`GetWebhookURL` 返回 `webhook_secret_set` 与更新时间；`GetProduct` 同样带这两项；新增 `SetWebhookSecret` / `ClearWebhookSecret`。
- `internal/handlers/routes.go`：新增两条写路由。
- `internal/services/product_webhook_secret_test.go`（新）：生成随机性/格式、签名校验（正确、错 body、错 secret、各种畸形头、空 secret）、设置-状态-生成-太短-清除。
- `internal/handlers/github_webhook_secret_test.go`（新）：配了 secret 时缺签名/错签名/畸形头 401 且 `MetricReport`/`ScreenEvent` 计数为 0；签名正确照常落报告且响应标志正确；未配 secret 老路径 200 + 提示；PUT 生成后读接口不含明文、DELETE 后归零。

前端 `GoodNewsRingWebPage`：

- `src/pages/ProductDetail.tsx`：secret 状态、设置/清除/复制处理、Modal（`webhook-secret-generate` / `webhook-secret-revealed` 等 testid）、三态展示块。
- `src/i18n/locales/zh-CN.json`、`en-US.json`：各 21 个 `products.webhookSecret*` 键。
- `src/pages/ProductDetail.test.tsx`：新增 4 条用例（未配置提示、已配置状态、生成后只展示一次且 PUT body 为 `{secret:""}`、关闭后回到提示态）。

## 验证

```
cd GoodNewsRingApiServer && go build ./... && go test ./internal/services -count=1
  → ok  github.com/GoodNewsRing/GoodNewsRingApiServer/internal/services  11.241s

cd GoodNewsRingApiServer && go test ./internal/handlers -count=1
  → ok  github.com/GoodNewsRing/GoodNewsRingApiServer/internal/handlers  112.656s

cd GoodNewsRingApiServer && go test ./... -count=1
  → 19 个包 ok，无 FAIL

cd GoodNewsRingWebPage && npx tsc --noEmit -p tsconfig.json && npm run build
  → built in 8.35s

cd GoodNewsRingWebPage && npx vitest run src/pages/ProductDetail.test.tsx
  → 27 passed (27)，含 4 条 webhook signing secret 用例
```

## 边界与风险

- **老产品零变更**：`webhook_secret` 为空时校验分支根本不进入，既有测试（大量 `TestH2GitHubWebhook*`）全部保持 ok。
- **「未配置就提示」不等于「强制」**：今天仍允许不配 secret 直发，因为大量既有仓库已经在用这条 URL；提示与详情页橙字是过渡手段。要真正关闭这条路径，需要给产品加一个「强制签名」开关——那会同时影响既有 GitHub 侧配置，留作后续任务。
- **secret 明文入库**：列入列宽 255，且只可能通过数据库直连看到。接口读侧已逐项断言不含明文。
- **回滚点**：删除两条路由 + 停用 `secretConfigured` 分支即可回到旧行为；新增两个可空列不影响既有数据。
