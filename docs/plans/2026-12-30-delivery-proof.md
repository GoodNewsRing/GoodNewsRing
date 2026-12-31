# T9 通知页给出一句话送达证明

## 一、要解决的真实处境

通知页现在每行一个可用性标签（已验证可用 / 最近可达 / 时好时坏 / 发送失败 / 未验证 / 浏览器内提醒），
信息是**渠道级**的。可用户真正站在这里时，脑子里的问题是**产品级**的：

> 指标涨了那一刻，这个产品到底会不会通过某个渠道通知到我？

现在没有答案：要一行一行数「绿的几条、红的两条」，还得自己判断「红的是不是被禁用的」、
「灰色的算不算能用」、「浏览器推送那条到底算不算数」。产品 37 现在的真实状态是
「一条 ok + 一条 broken」——用户看到的是一行绿一行红，看不到「你现在至少还收得到，
但最近一次真实送达是 X 小时前，另外那个坏掉的要修」。

## 二、现状事实（调研结论）

| 事实 | 位置 |
| --- | --- |
| `GET /api/products/:id/notifications` 已返回每条渠道的 `availability` 对象 | `internal/handlers/product_notification_handler.go:32-64` |
| 可用性六态：`verified / ok / degraded / broken / unknown / local`，判定以「最晚一次证据」为准 | `internal/models/notification_record.go:96-160` |
| `NotificationStats.LastSuccessAt` 是**真实发送成功**的时间（手动测试不算送达） | `internal/services/notification_record_service.go:150-156` |
| 本地执行型渠道（`browser_push`）服务端没有送达证据，判 `local` | `notification_record_service.go:491-510` |
| 首页已经有渠道健康计数（verified/ok/degraded/broken/unknown） | `internal/handlers/workbench_handler.go:230-260` |
| 通知页渲染入口：表头区 `product-notifications-header` 之后是 `Card` 包 `Table` | `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx:1687-1730` |
| 前端只在 `fetchNotifications` 里消费 `data.availability` | `ProductNotifications.tsx:333-334` |
| 现有前端测试用 `stubFetch` + `renderPage` 假数据驱动 | `src/pages/ProductNotifications.test.tsx:130-210` |

## 三、方案

### 3.1 后端：新增纯聚合 `DeliveryProof`（不改任何判定逻辑）

新文件 `internal/services/delivery_proof.go`：

```go
type DeliveryProof struct {
    Trigger        string     // all_good | partial | all_bad | unconfigured
    Total          int        // 渠道总数
    Enabled        int        // 启用的渠道数
    Usable         int        // enabled 且 availability ∈ {verified, ok}
    Degraded       int        // enabled 且 degraded
    Failed         int        // enabled 且 broken
    Unverified     int        // enabled 且 unknown
    LocalOnly      int        // enabled 且 local（浏览器内送达，服务端无证据）
    LastDeliveryAt *time.Time // enabled 渠道里真实发送成功的最大值（不含手动测试）
    LastDeliveryChannel string
    FailingNames   []string
    UnverifiedNames []string
}

func BuildDeliveryProof(notifications []models.ProductNotification,
    availability map[uint]*models.NotificationStats) *DeliveryProof
```

判定口径（只用**启用**的渠道，禁用渠道不参与——用户没打开它，不该算进「会不会收到」）：

- `unconfigured`：没有任何启用渠道。
- `usable = verified + ok`，**手动测试成功也算可用**（它验证的是渠道本身能发出去）。
- `all_good`：`Failed == 0 && Degraded == 0 && Unverified == 0`（可用 + 本地执行 = 全部启用渠道）。
- `all_bad`：`Usable == 0 && LocalOnly == 0 && (Failed > 0 || Degraded > 0)`——一个服务端渠道都送达不了，
  也没有浏览器内兜底。
- `partial`：其余（至少一个可用，或者只剩本地/未验证）。这样「只有 browser_push」和
  「全都没测过」都落在 partial，不会谎报全好或全坏。

`LastDeliveryAt` 只取 `LastSuccessAt` 最大值：手动测试成功是「配置能连通」的证据，
不是「你在某个时刻真的收到过」的证据，混进来会让这句话失真。

### 3.2 接口：随通知列表一起返回，不新增请求

`GET /api/products/:id/notifications` 响应加一个 `delivery_proof` 字段。
理由：页面本来就要请求这一个接口，多一次请求只会让顶部结论晚到一步；
聚合是纯内存计算（渠道通常个位数），没有性能顾虑。

### 3.3 前端：表头下一条横幅

`ProductNotifications.tsx` 在 header 与表格 Card 之间插一个 `Alert`（`data-testid="delivery-proof"`）：

- `all_good`（success）：`这个产品现在有 N 个渠道能把你叫醒：最近一次真实送达 3 小时前（飞书研发群）。`
- `partial`（warning）：`还能收到，但不稳：N 个能用、M 个时好时坏、K 个失败、U 个还没验证。最近一次真实送达 昨天 21:00（飞书研发群）。`
  并点名需要修的渠道：`要修一下：坏通道 A、坏通道 B`。
- `all_bad`（error）：`现在一个渠道都送达不了：N 个渠道都在失败。最近一次真实送达 …。修一下再谈「会不会收到」。`
- `unconfigured`（info）：`还没有启用的通知渠道，指标涨了不会有人告诉你。`

最近送达时间为空时只显示「还没有一次真实送达记录」，不编造时间。

## 四、验收

1. `BuildDeliveryProof` 单测覆盖：全好 / 部分好（失败 + 可用）/ 全坏（全 broken）/
   只用 browser_push / 全未验证 / 全禁用 / 最近送达取真实成功最大值（手动测试不参与）。
2. 前端测试用假响应驱动，断言三档文案与最近送达时间出现在页面上。
3. validate：`go build ./...` + `npx tsc --noEmit`；相关 vitest 通过。

## 五、影响面

- 只新增字段，老字段不变，前端其余逻辑不动。
- 不改可用性判定、不发通知、不写库。

## 六、实施与验证记录（2026-12-30 ~ 2027-01-01）

### 改动

| 文件 | 改动 |
| --- | --- |
| `GoodNewsRingApiServer/internal/services/delivery_proof.go`（新建） | `DeliveryProof` 结构 + `BuildDeliveryProof` 纯函数 + `LastDeliveryText` |
| `GoodNewsRingApiServer/internal/handlers/product_notification_handler.go:58-67` | `GET /api/products/:id/notifications` 响应加 `delivery_proof` |
| `GoodNewsRingApiServer/internal/services/delivery_proof_test.go`（新建） | 9 个用例：全好 / 部分好（点名待修渠道）/ 全坏 / 只剩浏览器推送 / 全未验证 / 全禁用 / 手动测试算可用但不算送达 / 本地执行渠道不被判坏 / 名字字典序 |
| `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx:191-284` | `DeliveryProof` 类型 + `proofSentence()` 四档文案（`unconfigured` 也覆盖） |
| `GoodNewsRingWebPage/src/pages/ProductNotifications.tsx:1834-1844` | 表头与表格之间的 `Alert[data-testid=delivery-proof]` |
| `GoodNewsRingWebPage/src/pages/ProductNotifications.css` | `.delivery-proof` 外边距与圆角 |
| `GoodNewsRingWebPage/src/pages/ProductNotifications.test.tsx:209-340` | 4 个用例断言四档文案与最近送达时间 |

### 一档判定在测试里被推翻过一次

最初把「只剩浏览器推送」判成 `all_good`（可用 + 本地兜底都算「你会收到」），
`TestDeliveryProofBrowserPushOnlyIsPartial` 直接失败：弹窗依赖浏览器开着，
不能承诺「增长那一刻一定叫得醒你」。改成 `Usable > 0` 才允许 `all_good`，
只剩本地兜底的落 `partial`。这条是测试先红后改代码，不是事后补的理由。

### 真机验收（演示栈）

产品 37 两个渠道：`运营群 WebHook`（指向本地 webhook 接收端，`ok`）、
`备用告警通道`（指向 59999 故意坏端口，`degraded`）。

1. **基线**：`{"trigger":"partial","enabled":2,"usable":1,"degraded":1,"failed":0,"unverified":0,"local_only":0,"last_delivery_at":"2026-12-30T09:43:47.487+08:00","last_delivery_channel":"运营群 WebHook","failing_names":["备用告警通道"]}`
2. **真实上报把最近送达推到当下**：`POST /api/metrics/93/report {"value":5000}`（正向增长，走 `any_change` 渠道）；
   records 110（渠道 55）`success`、111（渠道 56）先 `retrying` 后 `failed`；
   proof 随之变成 `last_delivery_at=2026-12-30T11:12:30.037+08:00`，仍是 `partial`、`failing_names=["备用告警通道"]`。
   ——最近送达时间确实来自真实发送，不是测试或占位。
3. **只有浏览器推送的产品**（40，`browser_push`）：`partial` + `local_only=1` + `last_delivery_at=null`，
   与单测口径一致。
4. **无启用渠道的产品**（46，T3 收尾时已软删测试渠道）：`unconfigured`。
5. 收尾清理：删掉本次验证产生的 records 110/111、metric_reports 5395/5396、screen_events 4651/4652；
   复测 product 37 回到基线 `partial / usable=1 / degraded=1 / last=2026-12-30 09:43:47 运营群 WebHook`。

### 命令

```
go test ./internal/services -run TestDeliveryProof -count=1   # ok 0.012s
go test ./internal/services -count=1                          # ok 25.850s
go test ./internal/handlers -run Notification -count=1        # ok 77.013s
npx tsc --noEmit                                              # 无输出
npx vitest run src/pages/ProductNotifications.test.tsx        # 56 passed
```
