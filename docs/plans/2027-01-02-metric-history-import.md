# 历史数据导入：把已有曲线接进来（T1）

日期：2027-01-02 · 状态：已实现 · 分支：main

## 痛点

产品的价值全在「结论」上：周对比、月趋势、动量、异常基线、日报、战报、建议——
这些全部只消费 `metric_reports` 历史。对一个刚迁徙过来的用户，这些页面全是空的：
不是没做，而是**没有基准**。而现有接入通道（GitHub 仓库、`http_api` 拉取、手动 `/report`）
都只是从「现在」开始往下写，没有任何办法把过去半年的曲线搬进来。

对称的导出早就有了（`GET /api/metrics/:id/history.csv`），导入却没有。

## 为什么不能简单地「循环调用 ReportMetric」

`MetricService.ReportMetric`（`GoodNewsRingApiServer/internal/services/metric_service.go:334`）
在指标级分片锁内做三件事：查上一条 → 算 `Change` → `Create`，然后**立即**走
`dispatchReport`：建 `screen_event`、WebSocket 广播、扇出外部通知。

如果导入也走这条路，用户一次导入 500 条半年历史，就会：

1. 在事件页里刷出几百条「增长了 X」——那些变化六个月前就发生过；
2. 给所有已配渠道发几百条通知（深夜勿扰也挡不住，因为它们是「新」的）；
3. 让「静默期 / 冷却窗口」被这批假增长吃满，之后真正的增长反而被压掉。

所以只有**晚于库内最新值的那几条**才是「真实的新增长」，才该走真实分发；
其余历史行必须静默落库。

## 实现

### 后端

新增 `GoodNewsRingApiServer/internal/services/metric_import_service.go`：

- `MetricImportService.ImportReports(metric, productID, userID, rows)`：
  - 同一把 `metricReportKeyMutex`（复用既有锁，不引入第二套并发控制）；
  - 逐行校验：缺值 / 时间无法识别 / 时间在未来（+1 分钟容差）→ 该行进 `invalid` 并附
    `index`（提交数组里的下标，前端据此标行）与 `reason`；**不整单失败**；
  - 空批次与超过 `MaxMetricImportRows`（5000）→ 整单拒绝，用哨兵错误
    `ErrMetricImportEmpty` / `ErrMetricImportTooLarge` 让 handler 回 400；
  - 时间按秒截断（MySQL `DATETIME` 也是秒级，否则「导出再导入」会因毫秒插重）；
  - 按 `reported_at` **升序**处理（`sort.SliceStable`，同时间保持提交顺序），
    每行 change = 值 − 库里严格早于它的最新报告的值；没有更早行时按 0 起算；
  - 幂等键 `(metric_id, 秒级时间, value)`：库内已有 → `skipped`；批内重复也 → `skipped`；
  - **错序修正在先、分发在后**：本行插入后，若后面已躺着更晚的既有报告，
    把那条的 `Change` 重算为 `后行.value - 本行.value`（只改差分、不重分发）；
  - 分发条件：`库内原本就已有报告` **且** `本行时间晚于库内最新报告` → 才调
    `dispatchReport` 并计入 `dispatched`。
    「库内一条都没有」时整批静默：空产品一导入就把半年数据刷成一声锣，正是要避免的事；
    实时增长本来就有 `/report` 单条通道。
  - 返回 `MetricImportResult{Total, Inserted, Skipped, Dispatched, Invalid}`。

新增 handler `MetricHandler.ImportMetricReports`
（`GoodNewsRingApiServer/internal/handlers/metric_handler.go`）：
鉴权与 `ReportMetric` **完全同构**——`RequireMetricAccess()` 中间件 + handler 内
JWT / API Token 双模式（`metric` / `product` / `user` 三种 token 分别校验归属，越权 403），
避免出现「能逐条上报却不能批量导入」或反过来的越权缺口。
body 两种形态都收：`{"reports":[...]}` 与裸数组 `[...]`
（先 `io.ReadAll` 再按首字符判断——gin 的 body 只读一次，连着两次 `ShouldBindJSON` 必然失败）。

路由：`GoodNewsRingApiServer/internal/handlers/routes.go`
`POST /api/metrics/:metric_id/reports/import`，就在 `history.csv` 旁边。

### 前端

新增 `GoodNewsRingWebPage/src/components/MetricHistoryImport.tsx` + `.css`：

- `parseHistoryImportText`：每行 `时间,值` 或 `时间,值,说明`，逗号 / 制表符 / 分号分隔
  （从 Excel 复制出来是制表符）；自动跳过 CSV 表头；容忍「值,时间」反序；
  第三列是纯数字（导出 CSV 的 `change`）时按导出形态处理，说明从第 5 列起；
- `normalizeImportTime`：`2027-7-1 9:05` → `2027-07-01 09:05:00`，带时区的 ISO 原样放行；
- 弹窗明说「历史数据只补曲线，不会触发提醒」，结果展示 inserted / skipped / dispatched / invalid
  分桶与逐行原因；有成功写入就刷新详情与曲线。
- `MetricDetail.tsx` 在「导出 CSV」旁加「导入历史」按钮（`UploadOutlined`）。

## 边界

| 情形 | 行为 |
| --- | --- |
| 空批次 / 超过 5000 条 | 400，整单拒绝 |
| 缺 `value`（`null`） | 该行 invalid「缺少值」 |
| 时间认不出 | 该行 invalid「时间格式无法识别」 |
| 时间在未来（>1 分钟） | 该行 invalid「时间在未来」（防伪造增长刷提醒） |
| 时间早于指标创建时间 | **照收**：迁徙场景本来就是补工具建成之前的历史 |
| 重复行（库内已有 / 批内重复） | skipped，不插重 |
| 错序提交 | 按时间排序后落库；后方既有行的 change 被修正 |
| 库内无任何报告 | 整批静默，`dispatched = 0` |
| 库内已有报告 | 只有时间晚于最新值的那几条分发 |

## 测试

后端（`go test ./internal/services -count=1`、`go test ./internal/handlers -run TestImportMetricReports`）：

- `MetricImport_AscendsAndKeepsChangeContinuous`：乱序提交四条，断言 `200` 行 change=100
  证明按时间而非提交顺序；只有尾巴那条产生事件（事件数 = 1）。
- `MetricImport_BackfillsSuccessorChange`：补录夹在中间的行，后方既有行 change 200→100。
- `MetricImport_SecondSubmitAllSkipped` / `DuplicatesWithinBatchSkipped`：幂等。
- `MetricImport_InvalidRowsDoNotKillTheBatch`：缺值/格式错/未来时间三行 invalid，其余两行落库。
- `MetricImport_AcceptsRowsBeforeMetricCreation`：早于创建时间照收。
- `MetricImport_RejectsEmptyAndOversized`：两个哨兵错误。
- `MetricImport_OnlyTailDispatches`：纯历史批次零广播；尾巴行才广播。
- `TestImportMetricReports_OwnerImportsHistory` / `NonMemberForbidden`（JWT 越权 403）/
  `ProductTokenCannotCrossProducts`（产品级 token 跨产品 403）/
  `MetricTokenSameMetricAllowed` / `EmptyAndOversizedBadRequest` / `AcceptsBareArray`。

前端（`npx vitest --run src/components/MetricHistoryImport.test.tsx`）：解析函数 9 条 + 弹窗提交分桶 1 条。

## 风险与回滚

- 风险：大批量导入在锁内逐行写（5000 条上限下，MySQL 单指标约 5000 次小查询，
  实测 sqlite 单测 < 0.2s；生产 MySQL 应在秒级）。
- 回滚：删 `metric_import_service.go`、handler 方法、`routes.go` 一行路由、前端组件与按钮即可。
  `ReportMetric` 的签名与默认行为**零改动**（回归用例
  `TestMetricImport_DoesNotChangeReportMetricSemantics` 守住）。
