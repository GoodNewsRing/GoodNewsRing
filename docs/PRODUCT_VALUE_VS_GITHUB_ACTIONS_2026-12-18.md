# 产品价值辨析：GitHub Actions 能监听 Star，为什么还需要捷音坊

2026-12-18。本文回答一个真实的质疑：**GitHub 的增长用 GitHub Actions 就能监听，这个产品的价值在哪？**

先给结论，再给依据。所有「我们有什么」都是对着代码核过的；所有「Actions 做不到什么」只讲
能由本项目代码与公开协议常识确认的部分，不引用没核实的外部数据。

---

## 一、结论

**如果产品唯一的卖点是「GitHub Star 涨了通知我」，那它确实没有价值——Actions 免费、免部署、
开箱即用，比任何 SaaS 都好。** 这个前提必须承认，不能辩解。

产品的真价值是三件事，Actions 一件都做不到：

1. **不止 GitHub**：同一套看板、同一套提醒、同一套通知，同时管 npm / PyPI / RubyGems 下载量、
   B 站粉丝、Gitee / GitLab Star、任意 HTTP JSON 接口、团队自己的业务指标（订单、注册、营收）。
   Actions 只在 GitHub 仓库里能用。
2. **面向团队、面向现场**：给会议室大屏做的「免登录」页面，指标一跳现场就响；给产品/运营/老板用的
   界面，而不是给开发者看的工作流日志。Actions 的产出是 workflow run，不是团队看得懂的东西。
3. **「接进来」这件事本身**：一个不懂 YAML 的产品经理，也能在 3 分钟内把「公众号粉丝数」接上，
   并配好「涨了就发企业微信」。Actions 要求他会写 workflow、会配 secrets、会处理 cron 时区。
   这把「开发者能力」翻译成了「产品团队能力」。

反过来说，产品**不应该**继续往「GitHub 监控」方向加重投入——那是 Actions 的主场，
我们在那儿的边际价值最低。这也是本文后半部分的取舍建议。

---

## 二、逐条对照：Actions 能做到什么、我们做到什么

### 2.1 「监听 Star」这件事，双方都做得到，但成本结构不同

| 维度 | GitHub Actions（仓库内 workflow） | 捷音坊 |
| --- | --- | --- |
| 定时频率 | 由 GitHub 调度，粒度是分钟级 cron，且高峰期可能延迟/跳过 | 自建调度器，GitHub 同步固定每 5 分钟（`scheduled_task_service.go:331`），HTTP Pull 可配到秒级（`ParsePullInterval` 支持 `s`/`min`/`hour`） |
| 实时性 | 可以调 GitHub API 轮询，也可以由 webhook 触发 | **已实现 GitHub webhook**：`star` / `fork` / `issues` / `pull_request` 事件直接走 `recordWebhookMetric` → `ReportMetric`（`github_webhook_handler.go:93-99`），是真正的推送而非轮询 |
| 谁来维护 | 每个仓库各写一份 workflow，逻辑重复；改阈值要改仓库代码 | 平台里点几下；提醒阈值、静默期、通知渠道都在界面上（`metric_alert.go` 的 `cooldown_minutes`） |
| 谁能用 | 仓库有写权限的开发者 | 产品成员即可（`IsUserProductMember`），不需要仓库权限 |
| 凭据 | 每个仓库配一次 secrets | 平台统一存（GitHub Token 加密落库） |

**所以「GitHub 增长」这一项，我们和 Actions 是重复的**。重复的部分不该拿来当卖点。

### 2.2 我们覆盖、Actions 覆盖不到的数据源

代码里 12 个预置场景（`scenario_service.go`），其中只有 4 个是 GitHub：

| 场景 key | 数据从哪来 | Actions 能替代吗 |
| --- | --- | --- |
| `github_star_celebrate` / `github_launch_watch` / `github_star_wechat` / `github_issue_sentry` | GitHub API / webhook | **能**（这是重合区） |
| `npm_package_watch` | `api.npmjs.org` 周下载量 | 不能——要监控「别人的包」或「自己的包在各包管理器的表现」，与仓库无关 |
| `pypi_package_watch` | `pypistats.org` 近一日下载量 | 同上 |
| `rubygem_watch` | RubyGems 官方累计下载量 | 同上 |
| `bilibili_fans_watch` | B 站开放接口粉丝数 | 完全超出 GitHub 范围 |
| `gitee_repo_watch` / `gitlab_repo_watch` | Gitee / GitLab OpenAPI | Actions 只管 GitHub，GitLab 有自己的 CI，但「统一看板」做不到 |
| `custom_push_celebrate` | 任何系统 `POST` 上报（自动生成 webhook 地址与鉴权 token） | 不能——Actions 要往我们的 webhook 打，仍需我们在 |
| `http_pull_celebrate` | 任意 JSON 接口，按点号路径取值 | 不能——Actions 能做 HTTP 请求，但「取值、绘图、阈值、通知」这条链路要自己写 |

这就是第一个不可替代点：**多源统一**。一个团队同时看 GitHub Star、npm 下载、B 站粉丝、订单量，
在一个看板上比较、用同一套规则提醒——Actions 天生只能看见自己的仓库。

### 2.3 我们覆盖、Actions 没有的「现场」与「受众」

- **免登录大屏**：`/api/products/:id/dashboard-metrics` 是公开接口（`routes.go` 公开路由块），
  会议室电视直接打开就播。事件动作是 `sound` / `speech` / `visual` / `browser_ping` / `toast`
  五类（`alert_plan.go`），前端 `runActions` 串行播放（`audioPlayback.ts:180`），
  下降告警还会按方向闪红而不是庆祝。**Actions 的产出是绿色的 run 记录，不是现场的锣声。**
- **136 个内置音效 + 上传音效 + 语音合成**（`metric_alert.go` 内置音效表，语音走 Web Speech）
- **38 个通知渠道**（`product_notification.go` 的类型常量），从企业微信到 PagerDuty 值班告警；
  每个渠道都有可用性判定（`NotificationStats.DetermineAvailability`：verified/ok/degraded/broken/unknown）
- **面向非开发者**：产品经理、运营、老板不需要理解 workflow

### 2.4 我们覆盖、Actions 没有的「协作与治理」

- 租户隔离（`sameTenant`）、产品成员/所有者两级权限、邀请流程
- 三级 API Token（用户级/产品级/指标级，`api_token.go`）——**指标级 token 只能写一个指标**，
  这在「给外部脚本/CI 最小权限」上比仓库 secrets 更细
- 完整的事件可追溯：每次变化落 `screen_events`，带 `trigger_detail`，能回答「这次为什么响 / 为什么没响」
  （`TriggerOutcome`：fired / not_matched / cooldown / fallback / config_error）
- **AI 助手（本轮刚补强）**：用自然语言配接入、解释某次为什么没响、看用量账

### 2.5 Actions 明显更强、我们不该硬拼的地方

诚实地说，下面这些 Actions 远比我们强，产品不该往这里投入：

- **构建/发布流水线**、测试、镜像推送——这是 CI 的主场，不是指标平台的事
- **GitHub 自身的事件覆盖面**：Actions 能拿到 GitHub 的全部事件类型与完整 payload；
  我们只解析了 4 类（star/fork/issues/pull_request）
- **免费**：公开仓库的 Actions 分钟数不用自己出（具体额度以 GitHub 计费页为准）
- **零运维**：不用有人给我们的服务器续命

---

## 三、所以价值到底在哪：一句话定位

> **捷音坊不是「GitHub 监控工具」，而是「产品团队的增长数字 → 现场反馈」这一段的接线盒。**
> 它把分散在 GitHub、包管理器、社交平台、自家业务接口里的数字，用一套规则、一种声音，
> 送到团队看得见、听得见的地方。

判断标准很实用：**如果某个需求能在 GitHub 仓库里用一个 workflow 解决，我们就不该卖它。**
按这个标准过一遍现有功能：

| 功能 | 该不该当卖点 |
| --- | --- |
| GitHub 五类指标同步 | ❌ 重合区，最多作为「顺手支持」 |
| GitHub webhook 实时触发 | ✅ 可提，但要在「统一 + 现场」的语境里提，不能单独提 |
| npm/PyPI/RubyGems/B站/Gitee/GitLab 场景 | ✅ **主卖点** |
| 任意 JSON 拉取 + Push 上报 | ✅ **主卖点**（这是「任何系统都能接」的入口） |
| 免登录大屏 + 音效/语音/视觉动作 | ✅ **主卖点**（最不可替代的体验） |
| 38 个通知渠道 + 可用性判定 | ✅ **主卖点** |
| 三级 Token / 租户 / 成员权限 | ✅ 面向企业采购时的加分项 |
| AI 助手 | ✅ 差异化，但要说清「它能解释为什么没响」而不是「它能聊天」 |

---

## 四、对产品的具体建议（按价值密度排序）

1. **把定位从「GitHub 监控」改成「增长数字的现场反馈」**。官网首屏目前第一句就是 GitHub Stars
   （`Hero.tsx`），这会把人直接拉到和 Actions 比价的战场。改成先讲「任意数字接进来、现场就响」，
   GitHub 作为其中一个入口。
2. **主推 3 个非 GitHub 场景**：npm 下载量、B 站粉丝、自有业务指标（Push 上报）。
   这三个 Actions 一个都替代不了，而且都有现成的场景模板与 cURL 示例。
3. **埋一个「迁移路径」**：给用 Actions 的人一个 10 行 workflow，把 Star 推到我们的 webhook
   （`POST /api/webhooks/metrics/<token>`）。等于把 Actions 用户变成我们的数据源，而不是和他们抢。
4. **别再扩 GitHub 的事件类型**（除非为了体验一致）。投入产出比最低。
5. **AI 的方向也已经写在 `docs/AI_CAPABILITY_ROADMAP_2026-12-18.md`**：优先做「解释为什么没响」、
   「通知渠道故障诊断」、「文案生成」、「配置体检」——全是只有平台侧数据才做得了的事。

---

## 五、如果你要一句更有攻击性的回应

> 「GitHub Actions 能监听你的仓库；但你的增长不只在仓库里。npm 下载量、B 站粉丝、订单流水、
> 公众号关注——Actions 一个都看不见。我们把这些接到同一块屏上，涨了就敲锣，跌了就报警。」

这句话的每个名词，都能在上面的代码里找到出处。
