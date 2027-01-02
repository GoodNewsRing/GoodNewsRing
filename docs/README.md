# 文档索引

`docs/` 根只放本索引；新文档按类别放进子目录（`notes/` `plans/` `audits/` `design/` `ops/` `guides/` `archive/`）。

## 按类别

### notes（迭代记录 / 复盘）

- [2026-12-30 通知机制的真实价值盘点](notes/2026-12-30-notification-truth.md) — 调研：8 条站内告警骂的是「不该由服务端发」的浏览器推送渠道；失败只说失败不说丢了什么；日报失败是孤岛；通知缺时效上下文。据此定 T6–T9 四项。
- [2026-12-30 真实价值迭代：数据时效、断流与日报可见性](notes/2026-12-30-truth-in-dashboard-and-digest.md) — T1–T5 五轮：新鲜度显示、断流原因分级、拉取失败告警、日报 stale 段与 digest 独立记录、全链路真机验收；含真机发现的「0 次失败」「日报失败无记录」「次数与时间粘连」三处缺陷。

### plans（方案文档）

- [2027-01-02 GitHub webhook 事件面收口：让真实事件接得进来（T5）](plans/2027-01-02-github-webhook-event-surface.md) — 签名只保证请求来自仓库设置，事件语义仍接不住：`default` 分支只打日志、GitHub Recent Deliveries 里永远是「processed successfully」，star 取消与新增走同一条曲线，release 事件连日志都没有。改成结构化 `webhookOutcome` 并回填到响应 `event/action/inserted/ignored/reason/metric_type/value/change/report_id`；unsupported 事件与非计数 action 明确 `ignored` 且零写入；star 按 created/deleted 分流、Message 标注新增或取消并由测试锁定 `change=+1/-1`；release 接入 `published`，按 `tag_name` 去重累计 `github_release`，重复投递与 unpublished 均 `ignored`；`SyncGitHubData` 对事件型 `github_release` 明确 400；前端指标下拉、类型标签、大屏事件名与 i18n 同步补该类型，详情页写明已接入事件与 Recent Deliveries 核对方式。

- [2027-01-02 GitHub Webhook 签名校验与 secret 配置（T4）](plans/2027-01-02-github-webhook-signature.md) — webhook 入口只认产品级 token，签名校验一直是 TODO：那条 URL 会出现在详情页、场景页与截图里，任何看过它的人都能伪造 star/fork 把曲线和提醒刷起来。`products` 新增 `webhook_secret`/`webhook_secret_updated_at`，入口用 `io.ReadAll` 的原始 body 算 HMAC-SHA256 并 `hmac.Equal` 常数时间比对；配了 secret 时缺/错签名一律 401 且不落任何报告或大屏事件，没配的保持老行为但响应带「建议配置」提示；PUT/DELETE `/products/:id/webhook-secret` 支持手填或服务端生成，明文只在写入响应里出现一次，读接口只回布尔；详情页给出已开启/未开启两态与后果说明。
- [2027-01-02 提醒兜底链：主力渠道坏了还有一条能送到（T3）](plans/2027-01-02-notification-fallback.md) — 主渠道 401/超时当天就彻底收不到提醒，而站内告警只能事后通知。`product_notifications` 新增 `fallback_notification_id`（本渠道的后备），只在可重试失败时沿链继续试（链长 5、防环、同产品已启用非本地型），不可重试错误不兜底；一次投递只落一条记录，用 `delivered_by_notification_id` + `fallback_attempts` 记下实际送达者与轨迹；被声明为后备的渠道在常规评估里不抢跑（修复「主备都发」的缺陷）；告警分两档（`channel_fallback_delivered` 说「消息没丢、不用补发」/ 全失败仍走 6h 冷却的 `channel_failure`）；前端列表标注主备关系、记录列表与详情分档渲染、表单可选后备并支持清空。
- [2027-01-02 目标达成闭环：到了之后告诉我（T2）](plans/2027-01-02-target-achievement.md) — 提醒响过之后产品就失声，动量卡/建议层/战报继续报「还差 X」。新增 `TargetAchievementService`（唯一判定口径，派生自 `MetricReport`，不新增迁移）：最新值 ≥ 目标即达成，达成时刻取首条达标上报，重复上报不改它；动量卡输出 `target_reached`/`target_reached_at`/`target_reached_value` 并撤掉 remaining/ETA，建议层把 `target_near`/`target_off_track` 换成 `target_reached` 完成态，战报高光与日报动量句带达成日；前端三张卡按新字段渲染，达成后物理上显示不出「还差」。
- [2027-01-02 历史数据导入：把已有曲线接进来（T1）](plans/2027-01-02-metric-history-import.md) — 迁徙用户的历史进不来，周对比/月趋势/动量/异常基线/日报全都没有基准。新增 `POST /api/metrics/:id/reports/import`：按 `reported_at` 升序落库并复用既有变化量算法，幂等跳过重复行，非法行逐行报原因不整单失败；导入的历史行**只落库不发分发**（不建 `screen_event`、不广播、不扇出通知），只有晚于库内最新值的那几条才走真实分发；错序补录会修正后方既有行的 change；前端指标页加「导入历史」弹窗，可粘贴导出 CSV 或表格内容并看 inserted/skipped/dispatched/invalid 分桶。
- [2027-01-02 一条消息坏掉后别再静默（T7/T4）](plans/2027-01-02-deferred-failure-speaks-plainly.md) — 夜间推迟补发失败不再只报「渠道失败」：`FailureSummary` 带出折叠账（次数/合计变化/起始时刻）与推迟来源条数，正文说「昨夜共 N 次变化，合计 +X，今早补发也没送达」；连号扫描集合补上 `deferred`（失败项）与 `success`（断点），跨夜三连不再数成 1；日报口径单独成句；deferred 记录落库即写「推迟到 HH:MM 补发」，前端 failed 状态下仍展示该说明与折叠账。
- [2027-01-02 浏览器推送渠道的日报要说真话（T6/T3）](plans/2027-01-02-digest-local-exec-honesty.md) — 日报对 `browser_push` 不再「先制造 BROWSER_PUSH_LOCAL 失败再洗成 local_exec」：直接落 `local_exec` + 日报专属说明，`SendNotification` 调用次数为 0；`DigestResult` 新增 `server_delivered`/`local_only`/`failed` 三分桶与 `local_channels`，正文补一句「浏览器本地送达」；任务日志改成「服务端送达 X / 本地执行 Y / 失败 Z」，不再用一个数字掩盖三种现实；前端记录详情展示说明文案。
- [2027-01-02 夜间勿扰与日报互相知道（T5/T2）](plans/2027-01-02-digest-quiet-hours-awareness.md) — `DigestQuietConflict` 与 `InQuietHours` 同一口径（含跨午夜）；日报撞窗口时不投递、落 `trigger=digest` 的 deferred 记录，窗口结束由既有 retry worker 补投（正文带推迟说明）；接口新增 `digest_quiet`（冲突渠道逐条 + 待补发条数），前端两条事实分开渲染；任务日志不再把「全被推迟」记成发送成功。
- [2026-12-30 本地执行型渠道语义分层（T6）](plans/2026-12-30-local-exec-channel-semantics.md) — browser_push 不进服务端失败链路：中性终态 `local_exec`、告警入口拦截、体检/日报/可用性改口径；含真机验证与存量 8 条假告警的清理记录。
- [2026-12-30 渠道失败告警说清影响面（T7）](plans/2026-12-30-channel-failure-impact-summary.md) — 失败告警正文补「丢了哪次增长、丢了几次、从何时开始」；记录列表/详情返回 `failure_summaries`/`failure_summary`；摘要全部从既有记录派生，不新增表。
- [2026-12-30 日报失败也进站内信（T8）](plans/2026-12-30-digest-failure-alert.md) — 日报失败复用指标告警的同一入口与 6h 冷却窗口，文案按 `trigger` 分成「哪份日报没送到」；连号只数同类失败；`RecordDigestSend` 返回记录以取得告警所需的真实 ID。
- [2027-01-01 夜间勿扰窗口与「推迟」的可见性（T1–T3）](plans/2027-01-01-quiet-hours-and-deferred-visibility.md) — 按钟点定义「别吵我」；窗口内改丢为推迟（同夜同指标折叠一条、窗口结束按首次投递）；事件先建档再按 id 回写 `status=quiet_hours`+`resume_at`（3s 超时兜底、不重播 WS）；日报按 `TriggerOutcome.Status` 分桶并单独说明次数；解释器新增 `quiet_hours` 判定，与 `cooldown` 明确区分。
- [2026-12-30 通知页一句话送达证明（T9）](plans/2026-12-30-delivery-proof.md) — 产品级聚合「几个渠道真能送达 / 最近一次真实送达是谁在何时」；只算启用渠道，手动测试算可用但不算送达；页面顶部一条横幅回答三档结论。

### 根目录存量文档（历史遗留，未分类）

- [LAUNCH_SCOPE_2026-12-29.md](LAUNCH_SCOPE_2026-12-29.md) — 上线范围
- [RELEASE_READINESS_2026-10-02.md](RELEASE_READINESS_2026-10-02.md) / [2026-12-29](RELEASE_READINESS_2026-12-29.md) — 发布就绪体检
- [EVENT_ACTION_DESIGN.md](EVENT_ACTION_DESIGN.md) / [SCENARIO_AND_AI_ASSISTANT.md](SCENARIO_AND_AI_ASSISTANT.md) — 设计文档
- [PRODUCT_ROADMAP_NEXT_2026-12-22.md](PRODUCT_ROADMAP_NEXT_2026-12-22.md) / [AI_CAPABILITY_ROADMAP_2026-12-18.md](AI_CAPABILITY_ROADMAP_2026-12-18.md) — 路线图
- [DOCKER_DEPLOYMENT.md](DOCKER_DEPLOYMENT.md) / [SSL_SETUP.md](SSL_SETUP.md) / [SSO_OIDC.md](SSO_OIDC.md) / [OAUTH_*](OAUTH_CORRECT_SETUP.md) — 部署与接入
