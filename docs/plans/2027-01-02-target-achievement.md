# 目标达成闭环：到了之后告诉我，而不是提前报喜（T2）

日期：2027-01-02
范围：`GoodNewsRingApiServer`（服务层 + 接口）、`GoodNewsRingWebPage`（首页三张卡）

## 问题：达成那一刻之后，产品就失声了

提醒系统已经能在「跨过目标值」的那条上报上响一次（`models.TriggerConditionTypeTarget`：`new_value >= threshold && old_value < threshold`，理由码 `target_reached`）。但那条提醒发完，产品就回到了「预测」状态：

- 动量卡继续算 ETA、继续报「还差 X 单」——哪怕目标早就过了；
- 建议层继续出 `target_near` / `target_off_track`，把用户已经做到的事说成还没做到；
- 战报的目标达成高光只说「首次完成目标」，没有达成日，第二天用户只能靠自己回忆；
- 日报的动量句与建议句同样在往后预测。

结果是：用户完成了目标，产品给的反馈却是「你还差」。这比不报更糟——它把成就说成了欠账。

## 做法：把「达成」变成一个可查的事实，一处判定、四处阅读

### 1. 唯一判定口径：`TargetAchievementService`（派生视图，不新增迁移）

`GoodNewsRingApiServer/internal/services/target_achievement.go`

```go
type TargetAchievement struct {
    Target       float64
    Reached      bool
    ReachedAt    *time.Time
    ReachedValue *float64
}
```

判定规则只有两条查询：

1. **现在达成吗**——取该指标 `created_at DESC, id DESC` 的最新一条 `MetricReport`，`value >= TargetValue` 即达成。
2. **什么时候、到多少**——取 `value >= TargetValue` 里 `created_at ASC, id ASC` 的**第一条**，它的时刻就是达成时刻，它的值就是达成值。

为什么这与提醒的条件「同一口径」：`存在一条 value >= 目标` 等价于 `存在一次 old < 目标 && new >= 目标` 的向上跨越（第一条达标上报的前一条一定小于目标）。两条路的定位点都是同一条上报，所以提醒响的那条就是达成时刻的那条。

为什么「重复上报不重复判定」：达成时刻取首条，后续任何同值/更高值上报都改不了它。同一天刷 20 次，达成日仍是第一次跨过的那天。

为什么「派生自 MetricReport、不新增表」：`MetricReport` 是唯一跨环境可靠的信号——T1 的历史导入接进来的曲线也能自然算出达成时刻，不需要额外的写入链路去补历史。另一个直接好处是：没有「记录没写进去」这种半态——数据库里有什么，判定就是什么。

**回落语义（刻意如此）**：最新值掉回目标以下时 `Reached=false`。卡片与战报说的是「当下事实」，值掉回去了还挂「已达成」就是骗人。历史达成日期仍然在库里（首条达标上报），只是对外不说「已达成」。

### 2. 动量卡：达成后不再给 remaining / ETA

`momentum_service.go` 的 `MomentumMetric` 新增三个字段：

| 字段 | 语义 |
| --- | --- |
| `target_reached` | 当下是否已达成 |
| `target_reached_at` | 首条达标上报的 RFC3339 时刻（本地时区） |
| `target_reached_value` | 首条达标上报的值 |

达成后 `remaining` 与 `eta_days` / `on_track` 全部为 null——**契约上就不存在「还差」了**，前端不需要自己猜。

`MomentumSentence`（日报动量段与 AI 上下文共用同一句）新增达成分支，说「已达成目标 N（2026 年 12 月 20 日 达成），当前 X 单」，不再说「照这个速度约 N 天后达成目标」。

### 3. 建议层：`target_near` / `target_off_track` → `target_reached` 完成态

`advice_service.go` 的 `adviceFromMomentum` 把达成分支放在「临门一脚」之前：

- 新 code `target_reached`，新优先级 `advicePriorityReached = 5`（排在所有预测类之后——完成的不是待办）；
- `params` 带 `target` / `reached_at` / `reached_value`；
- 仍然带 `path`，因为达成后的下一步是「定下一个目标」，用户要能点进指标页去改目标值；
- 文案（`AdviceSentence` 与前端 `adviceTargetReached`）：「已于 X 月 X 日达成目标 N——可以定下一个目标了」。

### 4. 战报高光：带达成日与达成值

`today_story_service.go` 的 `target_reached` 高光改为不只看「今天跨过了没有」，而是取同一个 `TargetAchievementService` 的结果：`at` 是首条达标上报时刻，`to` 是那一刻实际到的值。三处（动量卡、建议卡、战报）说的达成时刻来自同一次查询口径。

日报摘要不需要另写一段：`digestMomentumSection` 用的就是 `MomentumSentence`，`digestAdviceSection` 用的就是 `AdviceSentence`，改一处三处同源。

### 5. 前端

- `MomentumCard.tsx`：`target_reached` 为真时显示「已达成目标 N（日期）」，`momentumEtaTarget` 与 `momentumRemaining` 两条文案都被 `!reached` 挡住——达成后物理上显示不出「还差」。
- `AdviceCard.tsx`：新增 `target_reached` 分支与 `formatReachedDate`（解析失败或缺失时不编日期，退回不带日期的模板）。
- `DashboardStoryCard.tsx`：达成高光带达成日（`storyTargetReachedWithDate`），无 `at` 时退回原模板。
- i18n：zh-CN / en-US 各加 5 个键（momentum 2 个、advice 2 个、story 1 个）。

## 验收与证据

| 验收点 | 证据 |
| --- | --- |
| 跨过目标的上报判定为达成、与 target 条件同口径 | `target_achievement.go` 两条查询；`target_achievement_test.go` 的 `TestTargetAchievementReachedKeepsFirstCrossing`（1900 → 2050 → 2600，达成时刻锁在 2050 那条） |
| 重复上报不重复判定 | `TestTargetAchievementDuplicateReportDoesNotMoveReachedAt`（同值重复两条 +48h，达成时刻不变） |
| 达成信息可查、派生自 MetricReport、无迁移 | 接口 `/workbench/overview` 的 `momentum.metrics[]` 新增三个字段；`workbench_momentum_test.go` 的 `TestH1WorkbenchMomentumTargetReached` 断言 `target_reached`/`target_reached_at`/`target_reached_value` 且 `remaining`/`eta_days` 为 null；`git status` 中无 migration 文件 |
| 战报高光带达成日与达成值 | `today_story_service_test.go` 的 `TestTodayStoryHighlightsTargetReached`（`at` = 首条达标时刻、`to` = 2100） |
| 日报摘要说「达成目标」且与工位同源 | `ai_reads_momentum_advice_test.go` 的 `TestDigestSaysTargetReachedNotRemaining`（摘要含「已达成目标 200」，且不含「还差 」/「天后达成目标」，动量句逐字等于 `MomentumSentence`） |
| 建议层改为完成态 | `advice_service_test.go` 的 `TestAdviceTargetReachedReplacesTargetNear`（不出 `target_near`、只出 `target_reached`，priority=5，带 path） |
| 前端不再显示「还差」 | `Dashboard.momentum.test.tsx`（达成时不出现 `/照此 .* 天后达目标/` 与 `/还差 /`）、`Dashboard.advice.test.tsx`（完成态文案不含量「还差」）、`Dashboard.story.test.tsx`（达成日来自后端 `at`） |
| 构建/测试 | `go build ./...` + `go test ./internal/services ./internal/handlers -count=1` 全绿；`npx tsc --noEmit -p .` 无输出；4 个 Dashboard 测试文件 33 条全过 |

## 边界与遗留

- **回落不记为达成**：值掉回目标以下时 `Reached=false`。这是「当下事实」的取舍；历史达成时刻仍可查（首条达标上报还在库里）。若产品后续需要「本月达成过」的历史式结论，应该另开一个按时间窗的查询，而不是改这个判定。
- **目标值被改小**：把目标从 2000 改成 500、而历史早已超过 500，会判定为「达成」，达成时刻是首条 ≥500 的上报。这与「跨过的那条上报」口径一致（改目标本身是新决定，产品不追溯旧判定）。这是刻意行为，不是 bug。
- **建议卡 5 条上限**：`target_reached` 优先级 5，排在最末，指标很多的产品里可能落在「另有 N 条」里不展示。达成是完成态而非待办，这个排序符合它的语义；但如果用户在真实使用里反馈「达成都看不见」，再单独调优先级。
