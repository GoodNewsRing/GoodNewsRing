# prod 演示数据说明（2026-12-17）

线上实例：前端 `https://gnr.myaigchub.cn`，后端 `https://gnr-api.myaigchub.cn`。
本文件记录这次为「看有数据时长什么样」而建的演示数据，方便后续核对/清理。

## 一、产品清单

| id | 名称 | 来源场景 | 指标 | 提醒 | 事件 |
| --- | --- | --- | --- | --- | --- |
| 1 | 捷音坊演示产品 | （12-16 验收遗留） | 2 | 4 | 4 |
| 2 | 捷音坊本仓库（GoodNewsRing/GoodNewsRing） | `github_star_celebrate` | 5 | 3 | 0 |
| 3 | Gin 框架哨兵 | `github_issue_sentry` | 2（Issue/PR） | 2 | 0 |
| 4 | Vite 发布日看护 | `github_launch_watch` | 2（Star/Issue） | 2 | 1 |
| 5 | 夜间订单系统 | `custom_push_celebrate` | 1（Push） | 1 | 6 |
| 6 | GitHub API 公开监控 | `http_pull_celebrate` | 1（Pull） | 1 | 0 |

- 产品 2 的仓库 `GoodNewsRing/GoodNewsRing` 当前真实星标就是 **0**（GitHub API 实测），
  不是同步故障。
- 产品 5 的真实上报序列：120 → 180 → 260 → 300 → 420 → 390 → 500，
  `screen_events` 里有 6 条对应事件，大屏趋势图与事件列表都基于这些真实数据。
- 产品 6 的拉取接口是 `https://api.github.com/search/repositories?q=goodnewsring`，
  取 `total_count`，实测取回 7。平台每 5 分钟的批量任务按 `pullInterval` 节流。
- 产品 4 的 Vite 仓库同步后 Star=84511（真实值）。

## 二、这次顺带修掉的问题

1. **`custom_push_celebrate` 缺 `valueField`**：场景给出的 cURL 示例是 `{"value": 100}`，
   但指标配置里没有 `valueField`，webhook 处理器恒定返回 `Value field not configured`。
   已在创建时写入 `valueField: "value"`，并加回归测试 `TestScenarioCustomPushValueField`。
   线上已建的那条 Push 指标（id=12）用 SQL 补了该字段。
2. **问题哨兵步骤文案与实现不符**：原先写「自动建 5 个 GitHub 指标」，实际只建 Issue/PR，
   已改为「只建 Issues / Pull Requests 两个指标」。
3. **i18n 白名单漏登记 `aiFloating`**：`aiFloating` 命名空间是 AI 浮窗提交引入的，
   但 `i18n.test.ts` 的 `validNamespaces` 没登记，导致全量跑时偶发失败，已补上。

## 三、清理方式

演示数据都挂在用户 `CC11001100`（id=2）名下，删除时要先删子表再删产品：

```sql
delete from product_dashboard_user_settings where product_id in (...);
delete from pinned_products where product_id in (...);
delete from product_members where product_id in (...);
delete from screen_events where product_id in (...);
delete from metric_alerts where metric_id in (select id from metrics where product_id in (...));
delete from metric_reports where product_id in (...);
delete from metrics where product_id in (...);
delete from products where id in (...);
```

外键 `fk_product_dashboard_user_settings_product` 会挡住直接删产品，按上面顺序即可。

## 四、12-17 第二轮自查后补的数据与实测记录

- **新增演示产品 7（测试-星标庆祝）→ 后并入 8**：`github_star_celebrate` 应用到 gin-gonic/gin，
  5 指标 + 3 提醒（星标增长庆祝/语音播报/全屏庆祝），二次重放验证幂等（metric_ids/alert_ids 为空）。
- **产品 9（测试-Push）**：`custom_push_celebrate`，`{"value":100}` → webhook 实测
  128/156 两次上报，第二条 change=28 生成 `screen_events`（trigger_detail status=fired）。
- **产品 10/11（测试-Pull）**：`http_pull_celebrate` 指向 GitHub 搜索接口，5min 节流生效；
  另用 npm 下载量接口 `api.npmjs.org` 建了产品 13 做「能涨的」拉取演示（react 周下载 2.98 亿）。
- **产品 14（TmpSentry）**：`github_issue_sentry`，手动 `POST /webhooks/github/<token>` 两种事件均 200。
- **阈值语义实测**（产品 9 下 metric 35，三条 toast 提醒）：`compare gt 1000` 只在 900→1100 时触发；
  `compare lt 300` 只在 1200→250、350→100 时触发；`absolute ≥50` 每次变化 ≥50 都触发。
  连续处于阈值同侧不重复响（边沿触发），与 `docs/EVENT_ACTION_DESIGN.md` 描述一致。
- **访问控制实测**：用户 1 读产品 1 返回 403；用户 1 带 `product_id=9` 应用场景返回「无权访问该产品」；
  不存在的通知测试返回 404。
- **待清理/待删（已在第二轮末尾清理）**：产品 12（ShouldNotCreate）、产品 13（npm 拉取演示）、
  产品 14（哨兵 webhook 测试）、产品 8/9（星标/Push 临时演示）、产品 10/11（Pull 重复项）、
  产品 9 下的临时指标 23（html_scraper）、指标 31–35（compare/absolute 阈值测试）、
  产品 9 的重复 今日订单 指标 26/27、conversation 1（「测试对话」）。
  清理走的是 `DELETE /api/metrics/:id` 与 `DELETE /api/products/:id`（软删），
  最终保留上表 1–6 号产品，工作台今日事件只剩真实 GitHub 同步产生的记录。



## 五、12-17 第三轮（场景扩充 + 修复上线）

- **前端导航**：部署的前端包已是 `a800be9`（场景引导移出顶部导航，只留「产品列表」的
  「一键接入场景」按钮和产品详情页入口）。线上截图确认顶栏只有 仪表板 / 产品列表 / AI 助手。
- **新增两个包下载量场景**（线上可用，8 个场景）：
  - `npm_package_watch`：只填包名，拼 `https://api.npmjs.org/downloads/point/last-week/<包名>`，
    取 `downloads`，15 分钟拉一次。线上实测 `vite` → 320,126,999。
  - `pypi_package_watch`：只填包名，拼 `https://pypistats.org/api/packages/<包名>/recent`，
    取 `data.last_day`，6 小时拉一次。线上实测 `fastapi` → 22,957,050。
  - 包名先过正则（拒绝 `../`、query、空格、中文等会改变 URL 结构的字符），不真调外网；
    写错的包名会在第一次批量拉取时以 `scheduled_task_logs` 的 error 显现（HTML/404）。
- **本轮修掉的线上问题**：
  1. Push 场景返回的 `webhook_url` 与指标 config 里的 `webhookUrl` 都是
     `http://localhost:58306/...`。后端与前端不同域，用户拿示例 cURL 调不通。
     改为优先用 `PUBLIC_BASE_URL`（线上 `https://gnr-api.myaigchub.cn`），前端结果卡与
     指标详情页对「已是绝对地址」的 URL 不再拼 `window.location.origin`。存量行已 SQL 修正。
  2. 场景应用到已有产品时，表单里的仓库被写回、但**描述/主页/名称被静默丢弃**；
     现在按「空值不覆盖」合并进产品。
  3. 重复点「一键接入」会累积同名的 Push/Pull 指标与同名提醒（同一次增长会响两遍）。
     现在同名指标复用（拉取场景还会刷新拉取地址），同名提醒复用。
  4. **发布日看护的「Issue 增长提醒」条件写成了 `decrease`**，与场景文案（Issue 增长 /
     阈值 +1）完全相反，只在 Issue 被关闭时响。改为 `any`，线上存量提醒已修正。
  5. `DELETE /api/metrics/:id` 与 `DELETE /api/products/:id` 只软删指标/产品，**不删提醒**，
     提醒表里留下大量孤儿行。现在在同事务里连带软删除提醒，线上历史孤儿已清理。
  6. **定时任务失败一次就永久停摆**：`RecordExecution` 把失败任务写成 `status=error`，
     而调度器的两处闸门（`executeTaskSafely` 与 `loadActiveTasks`）都只放行 `active`。
     线上「HTTP Pull 批量任务」在 18:05 因一个 404 指标失败后，18:10 起再没执行过，
     所有拉取指标（含 GitHub 搜索接口那个）静默停止更新到 21:10。改为
     `IsScheduled()`（只把 `inactive` 当停用），error 仍显示为红色但继续调度；
     存量任务已改回 active，21:10 起恢复，npm 周下载量从 320,126,999 涨到 322,141,710，
     大屏事件「已触发 / 命中：增长庆祝」验证闭环。
- **验证**：后端 `go test ./...` 全绿；前端 `tsc` 通过、`ScenarioGuide`/i18n 测试通过
  （全量 vitest 有 2 个与本轮无关的偶发超时文件，单独重跑 3 次均通过）。

## 六、12-18 第四轮（场景扩充到 12 个 + 线上缺陷修复）

### 场景清单（线上 12 个，全部实测可达）

前 8 个见上；本轮新增 4 个，标识格式都在建产品之前校验，非法直接 400、不留孤儿产品：

| key | 只填什么 | 接口 / 取值字段 | 间隔 |
| --- | --- | --- | --- |
| `rubygem_watch` | RubyGems 包名（`rails`） | `rubygems.org/api/v1/gems/<gem>.json` / `downloads` | 30min |
| `bilibili_fans_watch` | B 站 UID（纯数字） | `api.bilibili.com/x/relation/stat?vmid=<uid>` / `data.follower` | 30min |
| `gitee_repo_watch` | `owner/repo` | `gitee.com/api/v5/repos/<owner/repo>` / `stargazers_count` | 30min |
| `gitlab_repo_watch` | `namespace/project`（支持多层） | `gitlab.com/api/v4/projects/<URL 编码后的路径>` / `star_count` | 30min |

选型依据：先在 landui-001 上逐个实测。Docker Hub、Steam、HuggingFace、crates.io 在
**源站网络**上超时或 403（不是代码问题），所以没有做成场景；上面 4 个在源站均 200 且 <1.2s。

### 本轮修掉的线上缺陷

1. **游客数据重置每天零点删掉真实产品的大屏历史曲线**。`Guest` 是 1 号用户，而
   GitHub 定时同步 / HTTP Pull / Push webhook / 手动同步四个入口历史上都把 `user_id`
   写死成 1（`reportUserIDForProduct` 之前），于是所有系统上报都记在 Guest 名下；
   `executeGuestDataResetTask` 又按 `user_id` 删除上报。12-17→12-18 零点那次删掉了
   **107 条真实上报**（产品 5 的订单曲线、产品 6/16 的拉取曲线全部变空）。
   - 系统上报改为记产品 owner（`services.ReportUserIDForProduct`）。
   - 重置任务只清理「所属产品已不存在（含软删）」的孤儿上报，不再按用户删。
   - 回归测试同步修改（`TestExecuteGuestDataReset` 断言真实产品的上报必须保留）。
2. **GitHub Watchers 与 Stars 永远相同**。GitHub 的 `watchers_count` 是 Star 的历史别名，
   实测 vitejs/vite 两者都是 84530。改取 `subscribers_count`（vite 609 / leetcode 1307 /
   flask 2165），大屏上不再是两个一模一样的数字。
3. **大屏趋势图 X 轴整排显示同一个时刻**。历史接口只返回 `2006-01-02`，前端把当天所有点
   解析成同一个零点 → 跨度恒为 0 → 按 `HH:MM` 输出成清一色 `08:00`。后端改为返回
   RFC3339 并按时间排序；前端 1 天内一律用「时:分」，不再按整点/十分钟归并。
4. **大屏「最近事件」白底白字**。`--theme-bg-card` 从未被任何主题写入，回落成白底，
   而标题/按钮用 `--theme-text-primary`（深色主题下是白色），极光绿/科技蓝下完全看不见。
   事件卡片内的标题、描述、时间、按钮统一改为深色文字。
5. **置顶产品一多，顶栏把用户名与头像挤出视口**（4 个置顶 + 3 个基础项时发生）。
   左侧菜单改为可收缩 + 横向滚动，右侧语言/头像区不压缩。
6. **Y 轴大数格式**：8 亿级下载量显示成 `834046.0k`，改为按「万 / 亿」收敛（`8.34亿`）。

### 本轮新建的长期演示数据（用户 CC11001100 名下）

| id | 名称 | 场景 | 真实数值（12-18 实测） |
| --- | --- | --- | --- |
| 28 | LeetCode 题解仓库 | `github_star_celebrate` | Stars 55,694 / Watchers 1,307 |
| 29 | React 生态下载量 | `npm_package_watch` | 周下载量 3.2 亿级 |
| 30 | Python requests 下载量 | `pypi_package_watch` | 近一日下载量 |
| 31 | 注册人数看护 | `custom_push_celebrate` | 10 次真实上报 120→640（含大屏事件） |
| 32 | Ruby on Rails 生态 | `rubygem_watch` | 累计下载量 834,046,492 |
| 33 | B 站「影视飓风」粉丝 | `bilibili_fans_watch` | 19,327,063 |
| 34 | Gitee 开源中国仓库 | `gitee_repo_watch` | Star 1,604 |
| 35 | 活跃开源仓库监控（pallets/flask） | `github_star_celebrate` | Stars 73,615 / Watchers 2,165 |
| 36 | GitLab 主项目监控 | `gitlab_repo_watch` | Star 6,238 |

置顶保留 28 / 31 / 33 / 35 四个（顶栏不至于太长）。

### 12-18 出现了两次临时数据，已清理

`SMOKE-*` 8 个产品（场景冒烟）与「星标微信推送」的假 SendKey 通知，都已通过
`DELETE /api/products/:id` 软删（连带提醒）。

### 上报归属的现状（后续新增入口请照此办理）

四条系统上报链路现在统一记产品 owner：

| 入口 | 位置 | 写法 |
| --- | --- | --- |
| 定时 GitHub 同步 | `task_executor_service.go` | `product.OwnerID`（本就如此） |
| 仓库变更处理器（手动同步） | `event_service.go` | `ReportUserIDForProduct` |
| HTTP Pull | `http_pull_service.go` | `ReportUserIDForProduct` |
| Push webhook | `webhook_handler.go` | `ReportUserIDForProduct` |

新增系统上报入口时务必用 `services.ReportUserIDForProduct`，不要再写死 1。

### 验证

- 后端 `go test ./...` 全绿（含新增 `TestScenarioPullFieldRouting`、`TestPackagePullSpecs`）。
- 前端 `tsc` 通过；全量 vitest 1817 passed / 1 偶发（`Messages.handlers` 的
  `window is not defined`，单独重跑通过）。
- 线上实测：11→12 个场景可列出；GitLab 场景实际拉起 `star_count=6238`；
  `metric_reports.user_id` 为 2（owner）而非 1；大屏截图确认深色主题下事件区可读、
  X 轴显示真实时刻、Watchers 与 Stars 数值不同。
