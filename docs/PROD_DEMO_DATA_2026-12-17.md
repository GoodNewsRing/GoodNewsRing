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
