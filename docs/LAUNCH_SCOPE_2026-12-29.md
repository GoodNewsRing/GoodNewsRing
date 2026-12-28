# 第一版范围裁定：这个产品凭什么让人用（2026-12-29）

这份文档只回答一个问题：**开发了近两年、迟迟没发第一版，到底是因为「价值不存在」，
还是因为「价值被埋得太深」。** 结论先行，然后给出可以被反驳的证据。

- 前作：`docs/PRODUCT_VALUE_VS_GITHUB_ACTIONS_2026-12-18.md`（价值辨析）、
  `docs/PRODUCT_REVIEW_PM_2026-12-19.md`（旅程断点与 P0/P1）、
  `RELEASE_ASSESSMENT_2026-10-06.md`（发布阻断项）。
- 本文不重复功能盘点。每条判断都对着今天的代码核过，附文件:行号或接口；核不到的不写。

---

## 一、结论：价值不是不存在，是「不能在第 90 秒被看见」

一句话：**这个产品有真价值，但它的价值出现在第 2 天，而用户在第 90 秒就走了。**

三年积累下来，真正能让人「非得用它」的东西已经都有了（下面第二节逐条给证据）。
没发版不是因为缺功能，是因为**第一次使用要靠用户自己把价值拼出来**：

| 现在的第一次使用 | 实际发生的事 |
| --- | --- |
| 登录 → 首页一张空看板 | 要看数据得先去 `/scenarios`，那里有 12 个场景、**44 个表单字段**（`scenario_service.go` 里 `ScenarioField{}` 共 44 处） |
| 选一个场景、填仓库、填推送 Key | 建完只有「配置成功」，**没有一次会响的东西**（试响 `dry_run` 需要用户自己再点一次，且默认不真发通知） |
| 想给别人看 | 得先知道 `/products/:id/dashboard` 和 `/share/:id` 这两个 URL 才知道存在 |
| 第二天 | 日报要手动开（本仓上一轮已补「一键开启」，但仍需用户点） |

竞品那一边：GitHub Actions 五分钟一个 workflow、Grafana 连上数据源就有图、
一个微信机器人一节教程就能发消息。**我们的第一次使用比它们都长，而我们的价值在第二天才出现。**

产品经理的裁定：**不是加功能，是把「第一个 90 秒」重做成一条不用动脑的路径**，
让「价值」在第 90 秒就发生一次真实的事（不是预览、不是示例）。

---

## 二、三条真价值（附代码证据 + 为什么竞品给不了）

这三条不是我作为作者的自夸，是**对着代码核过、并且逐条排除了竞品能做到的部分**后的结论。

### 价值一：任意数字接进同一块屏，涨了当场响

- 证据：12 个预置场景（`GoodNewsRingApiServer/internal/services/scenario_service.go:144`
  `ListScenarios`），其中 8 个与 GitHub 无关：npm / PyPI / RubyGems / B 站粉丝 / Gitee / GitLab /
  任意 JSON 拉取 / 任意系统 Push 上报。
- 证据：大屏是免登录的公开接口（`internal/handlers/routes.go:110`
  `GET /api/products/:id/dashboard-metrics`），实时推送是 `routes.go:342` 的
  `GET /ws/products/:id`；现场反馈有 110 个内置音效（`internal/models/metric_alert.go:151`
  `GetBuiltinAudios`，按 `File: "builtin:` 计数）+ 浏览器语音合成 + 5 类动作
  （`sound/speech/visual/browser_ping/toast`，见 `models.ActionFromAlert`）。
- 为什么竞品给不了：GitHub Actions 只能看见自己的仓库（Actions 的触发源是仓库事件）；
  Grafana 做得出图，但「涨了敲锣、跌了报警、会议室电视免登录」不是它的产品形态；
  各家的报警工具都没有「多源数字 + 现场声音」这个组合。
  **这是唯一一条竞品在结构上做不到、而不是做得差一点的价值。**

### 价值二：坏了会告诉你、好了会记得说一声（可解释、可补救）

- 证据：每次变化都落 `screen_events` 并带 `trigger_detail`
  （`TriggerOutcome`：`fired / not_matched / cooldown / fallback / config_error`），
  事件页可以回答「这次为什么没响」；本轮之前的 `AnomalyService` 还会给出
  「平时一次约 +9，这次 +1200」这类偏离量（`docs/PRODUCT_ROADMAP_NEXT_2026-12-22.md` 第七节 T2）。
- 证据：渠道有可用性判定（`NotificationStats.DetermineAvailability`：verified/ok/degraded/broken/unknown），
  坏渠道会写站内系统消息并在修好后允许 `POST /notification-records/:id/retry` 补发
  （`docs/PRODUCT_REVIEW_PM_2026-12-19.md` 2026-12-22 小节）。
- 为什么竞品给不了：Grafana/Alertmanager 只回答「这次触发了没有」，
  不会回答「为什么这次没触发」「上次那条发失败了怎么补」。这是只有平台侧存了
  求值过程与发送记录才能做的事。

### 价值三：把「看数据」变成「读结论」（日报 / 建议 / 分享页）

- 证据：`AdviceService.BuildToday`（`internal/services/advice_service.go:164`）把体检、上手清单、
  动量合成一张待办；`DigestService.BuildDigest`（`internal/services/digest_service.go:75`）
  生成纯规则日报；`ShareService.BuildSnapshot`（`internal/services/share_service.go:138`）
  给出免登录的对外成果页（含本周同日对比、近 30 天走势、里程碑）。
- 为什么竞品给不了：这一条**竞品在能力上做得到**（任何 BI 都能做日报），
  但我们有别人没有的前提——我们已经知道「哪个提醒会响、哪个渠道坏了、哪个目标快到了」。
  所以我们的结论是**带动作的**（每条建议都能点进去修），不是「今天 3100 单」这种复述。
  **诚实标注：这条是「做得更顺」，不是「结构上不可替代」。**

---

## 三、第一版必须有的 4 项（其余全部砍掉）

判断标准只有一条：**去掉它，上面三条价值里有一条就看不见了。**

| # | 必须做 | 为什么必须在第一版 |
| --- | --- | --- |
| M1 | **一条 90 秒的真实路径**：只填「名字 + 一个数字」，系统自动建产品/指标/提醒/大屏，并**当场真响一次**，同时给出可对外分享的成果页与可嵌入的 badge | 价值一、价值三如果第一次使用看不见，用户不会等到第二天 |
| M2 | **公开面对外可控**：大屏有显式分享开关（能开能关），关闭后 HTTP 与 WebSocket 同一规则拒绝 | 发布阻断项；公开大屏目前靠猜产品 ID 就能看，第一条价值（给别人看）反而是风险 |
| M3 | **成果页可被发现**：分享链接有社交卡片标题与署名 + 「做一个我自己的」入口 | 价值三要靠外人才有传播；没有标题卡，链接发出去没人点 |
| M4 | **一份能复跑的发布清单**：安全回归用例 + 公开路由鉴权核对 + 构建，一条脚本跑出 PASS/FAIL | 两年没发版的另一半原因是「不知道还差什么」，靠感觉比靠清单更慢 |

**本轮已在这份裁定之后立刻做 M1~M4**（见文末「本轮落地」）。

---

## 四、明确不做（与既有结论对齐）

与 `docs/PRODUCT_VALUE_VS_GITHUB_ACTIONS_2026-12-18.md` 第四节、
`docs/PRODUCT_REVIEW_PM_2026-12-19.md` 第四节完全一致，这里只做重申并标注是否改判：

1. **不再增加通知渠道**（已有 38 个，`product_notification.go` 里
   `NotificationType = "..."` 共 38 处）。**未改判。**
2. **不再扩 GitHub 事件类型**（重合区，边际价值最低）。**未改判。**
3. **不做聊天机器人式 AI**（AI 只做解释/诊断/措辞）。**未改判。**
4. **不做多租户计费体系**。**未改判**，但补一条理由：留存链路没打通前，计费只会加速流失。
5. **本轮新增的不做项**：不做「团队协作增强」（成员权限、审批、审计日志）——
   第一版的目标用户是**一个人就能拍板的场景**（独立开发者 / 小团队产品负责人），
   协作增强要等到有第一批真实用户之后。
6. **本轮新增的不做项**：不做移动端 App、不做微信小程序——
   现场反馈的载体是会议室那块屏，不是手机。

**与旧结论的唯一实质性改判**：`PRODUCT_REVIEW_PM_2026-12-19.md` 的 30 天表把「试响闭环」
排在第一位，理由是「证明它会响」。改判为：**试响必须成为接入路径的一部分（而不是一个
用户还要去找的按钮），并且必须是真实链路**。理由：试响作为独立功能存在三年，
但用户要先知道它存在；它不进入第一次路径，就等于不存在。

---

## 五、发布阻断项（现状证据）

来自 `RELEASE_ASSESSMENT_2026-10-06.md` 的四条 P0，逐条核对到今天的代码：

| 项 | 2026-10-06 现状 | 2026-12-29 现状（代码核对） | 本轮处理 |
| --- | --- | --- | --- |
| P0-01 指标级 Token 可升级为用户级 | `POST /api/api-tokens/user` 未校验 token 级别 | **已修**：`routes.go:142` `POST /api/api-tokens/user` 挂了 `middleware.RequireUserToken()`；`:143` `product/:product_id`、`:144` `metric/:metric_id` 同样 | 无需再改 |
| P0-02 WebSocket 只要求 token 非空、`userID` 硬编码 1 | `websocket_handler.go:148-160` | **已修**：`websocket_handler.go:184` 起 `auth.ParseToken(token)` 校验 JWT，`:192` 取真实 `userID`，`:205` 再校验产品成员/所有者 | 无需再改 |
| P0-03 大屏指标默认匿名可读、顺序 ID 可枚举 | `GetProductDashboardMetrics` 不读登录态 | **部分修**：分享快照 `/api/products/:id/share`（`routes.go:115`）已白名单化；但大屏 `/dashboard-metrics`（`routes.go:110`）仍然匿名可读且无开关 | 本轮 M2 |
| P0-04 HTTP 指标拉取可访问任意 URL（SSRF） | `fetchDataFromAPI` 无校验 | **已修**：`http_pull_service.go:105` 注释 + `validatePullURL`（`:287`）、`isDisallowedIP`（`:338`）拦 loopback / 链路本地 / 169.254.169.254；保存时也在 `metric_service.go:739` 先校验 | 无需再改 |
| 部署脚本不能当公开发布流程 | `deploy.sh` 缺项 | 未在本轮处理：第一版若只做「自托管 + 官方演示站」，可以先不开放自助注册 | 明确不做（见下） |

**仍需在发布前解决的一条**：`websocket_handler.go:20-21` 的 `CheckOrigin` 直接 `return true`。
在「大屏有开关」之后，跨站订阅的风险被读权限挡住（非成员订阅会被拒），
但仍建议发布时把 Origin 白名单化（本轮记为遗留项，不在 M1~M4 里）。

---

## 六、本轮落地（M1~M4 的实现与证据）

四项都已落地，证据在各自文件里；复核清单见 `docs/RELEASE_READINESS_2026-12-29.md`。

### M1 一条 90 秒的真实路径（已完成）

- 后端：`GoodNewsRingApiServer/internal/services/quickstart_service.go`（`Start` 在一个事务里建产品 +
  指标 + 提醒 + 事件，并真的走一次 `ReportMetric` 链路去取 `TriggerOutcome.Fired`）；
  `internal/handlers/quickstart_handler.go` + `routes.go:155` `POST /quickstart`、`routes.go:115`
  `GET /products/:id/share/badge.svg`。
- 前端：`GoodNewsRingWebPage/src/pages/Quickstart.tsx`（只填名字 + 一个数字，出分享链接与 badge markdown），
  首页空态主按钮直接跳这里（`Dashboard.tsx` 空态按钮）。
- 真机证据：`pid 44 / mid 105 / aid 288`，触发详情 `{"status":"fired","fired":["数值上涨就响"]}`，
  badge 返回 `200 image/svg+xml`。
- 「不做预览」的取舍：不另建一条假链路预演，而是写基准值后走真实上报，再从刚落的事件反查结果 ——
  用户看到的那次响，就是生产会响的那条路径。

### M2 公开面对外可控（已完成）

- `models.Product.PublicDashboard`（`product.go:24`）+ `services.DashboardAccess`（`dashboard_access.go:25`）
  作为**唯一判定点**，HTTP（`metric_handler.go:140`）与 WS（`websocket_handler.go:219`）共用。
- 编辑页开关 `ProductEdit.tsx`；关闭后大屏页显示「这块大屏目前不对外」并提供去编辑页打开的按钮。
- 真机证据：关闭后 `/dashboard-metrics` = `403 DASHBOARD_NOT_PUBLIC`、WS 握手被拒；重开恢复 200；
  关闭期间分享页与 badge 仍 200（分享是独立开关语义，没被误伤）。

### M3 成果页可被发现（已完成）

- 服务端渲染 `GET /share/:id`（`internal/services/share_page.go` + `share_handler.go` + `routes.go:355`）：
  带 `og:*` / `twitter:card`、零外部请求、全字段转义、无基址时不编造地址。
  标题按四种变化码给中文句子（`share_headline.go`），小数不再被四舍五入成整数。
- 生产 nginx 按 UA 分流（`config/nginx-gnr-host.conf` 的 `$gnr_is_crawler` map）：爬虫拿服务端 HTML，
  真人仍进 React 页；React 页页脚新增「复制链接」。
- 真机证据：Twitterbot / Slackbot UA 均拿到完整 og；`/share/99999` 仍返回 404 的 HTML 页而不是裸 JSON。

### M4 一份能复跑的发布清单（已完成）

- `scripts/release-check.sh`：只读，分「公开路由鉴权 → 已知阻断 → 构建 → 回归用例」四段，
  输出 `PASS / FAIL / KNOWN`，退出码只反映 FAIL。
- 本次运行：`PASS 18 · FAIL 0 · KNOWN 3`，`EXIT=0`；三个 KNOWN（GitHub webhook HMAC、WS CheckOrigin、
  容器路径 `__API_BASE__`）都在 `docs/RELEASE_READINESS_2026-12-29.md` 里有裁定与解放条件。
- 它同时替代了「靠感觉判断能不能发」：今天四条 P0 全部核对为已修，剩下的是两条有明确解放条件的
  可选入口 / 部署路径，而不是代码里还没修的洞。

---

## 七、判断标准（留给下一次「要不要做这个功能」时用）

三条问句，任一答不上来就不做：

1. **它让第二节三条价值中的哪一条在第 90 秒就能被看见？** ——不能就排后面。
2. **竞品能不能在结构上做到？** ——能（比如「GitHub 涨了发通知」），就不当卖点。
3. **去掉它，用户会不会立刻觉得少了一块？** ——不会，就是噪声。

用这三条过一遍当前需求池，能砍掉大半。这也解释了为什么近两年功能越来越多、
版本却一直发不出去：**在按「能做什么」排队，而不是按「第 90 秒能看见什么」排队。**
