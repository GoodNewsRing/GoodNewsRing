# GitHub 登录 redirect_uri 修改教程

> 适用范围：本仓库（捷音坊 / GoodNewsRing）的 GitHub OAuth 登录。
> 线上实例：前端 `https://gnr.myaigchub.cn`，后端 `https://gnr-api.myaigchub.cn`。
> 最后核对：2026-12-16，按现有代码与线上配置实测。

## 0. 先搞清楚：redirect_uri 是谁发出去的

前端点击「GitHub 登录」时**不拼任何 OAuth 参数**，只跳后端：

```
浏览器 ──GET──▶ https://gnr-api.myaigchub.cn/api/auth/github/login
                 │  后端生成 state、写 gnr_gh_state cookie
                 │  按下面的优先级算出 redirect_uri
                 └─302──▶ https://github.com/login/oauth/authorize?client_id=...&redirect_uri=...&scope=user:email&state=...
```

所以**只改前端没有任何用**，甚至找不到可以改的地方（`GoodNewsRingWebPage/src/pages/Login.tsx:84` 只写死了
`${API_BASE_URL}/api/auth/github/login`）。

redirect_uri 的唯一生成点：`GoodNewsRingApiServer/internal/handlers/user_handler_github_login.go:65-70`

```go
callbackURL := strings.TrimSpace(config.AppConfig.GithubOAuthCallbackURL) // ① 显式覆盖
if callbackURL == "" {
    callbackURL = githubBaseURL(c) + "/api/auth/github/callback"          // ② 基址 + 默认路径
}
values.Set("redirect_uri", callbackURL)
```

基址 `githubBaseURL(c)` 的优先级（同文件 22-35 行，`sso_handler.go:27` 的 `requestBaseURL` 同构）：

| 优先级 | 来源 | 说明 |
|---|---|---|
| ① | `GITHUB_OAUTH_CALLBACK_URL` | 显式写死整个回调地址，**优先级最高** |
| ② | `PUBLIC_BASE_URL` + `/api/auth/github/callback` | 显式写死基址（协议 + 域名 + 端口） |
| ③ | 请求头推断 | `X-Forwarded-Proto` / `X-Forwarded-Host`，没有则用 `Host`，默认 `http` |

配置读取：`GoodNewsRingApiServer/config/config.go:86`。

**铁律（GitHub 的规则）**：GitHub 发回来的授权码只认与 OAuth App 网页里登记的
**Authorization callback URL 完全一致**的 redirect_uri（scheme、host、端口、路径都要一致）。
对不上就报：

```
The redirect_uri is not associated with this application.
```

所以你改 redirect_uri 时，**必须同时改两个地方**：GitHub OAuth App 网页设置 + 后端配置，让两边一模一样。

---

**GitHub 实际的匹配规则（2026-12-16 用 token 交换端点实测）**：

- 登记的 `https://gnr-api.myaigchub.cn/api/auth/github/callback` 能匹配
  同地址、末尾多斜杠、以及**在其后追加子路径**（`.../callback/extra/path`）和带查询串的形式；
- **scheme / host / 端口不同、或路径不是登记值的前缀**（如 `.../callbackZZZ`、`.../github/other`）一律
  `redirect_uri_mismatch`；
- 完全不传 `redirect_uri` 时回落到登记的地址，也放行。

所以「前缀匹配」是成立的，但依赖它没有好处——**让后端发出去的值与登记值逐字相同**最稳，
换地址时两边一起改。

> 实测方法（可复用于任何部署，不会产生有效凭证，只会拿到 `bad_verification_code`）：
> 用 client_id + client_secret + 假 code 请求 `https://github.com/login/oauth/access_token`，
> 看返回是 `redirect_uri_mismatch`（白名单没有）还是 `bad_verification_code`（白名单有）。
> 注意 callback 的匿名 GET/probe 在登录前一律 302 到 GitHub 登录页，**不能**用来判断白名单。

---

## 1. 要同步修改的 3 个位置

| # | 位置 | 改什么 | 谁生效 |
|---|---|---|---|
| A | GitHub OAuth App 设置页 | Authorization callback URL | 决定 GitHub 是否放行 |
| B | 后端 `.env`（`GITHUB_OAUTH_CALLBACK_URL` 或 `PUBLIC_BASE_URL`） | 决定后端发出去的 redirect_uri | 决定实际发出的值 |
| C | （不用改）前端 | — | 前端只跳 `/api/auth/github/login` |

---

## 2. 场景 A：修改**线上** `gnr-api.myaigchub.cn` 的回调地址

### 2.1 打开 OAuth App 设置页

1. 浏览器登录 GitHub，打开 <https://github.com/settings/developers>。
2. 点 **OAuth Apps** 标签页 → 找到 client_id 为 `Ov23liUcRVge2EzA50Je` 的那个应用
   （名字可能是“捷音坊”或类似，列表里逐条点开核对 client_id）。
3. 在 **General** 表单里找 **Authorization callback URL**（中文界面叫「授权回调 URL」）。
4. 改成（一个 App 只能填一个 URL）：

   ```
   https://gnr-api.myaigchub.cn/api/auth/github/callback
   ```

5. 页面底部点 **Update application** 保存。

> 注意：GitHub OAuth App 的 callback URL **只有这一个输入框**，不能填多个、不支持通配。
> 想要线上 + 本地同时能登录，见第 3 节（另建一个开发用 App）。

### 2.2 后端配置（线上服务器 landui-001）

线上 `systemd` 单元 `gnr-api` 读 `/data/gnr/.env`（`EnvironmentFile=/data/gnr/.env`），改的是这个文件：

```bash
ssh landui-001
sudo -n vim /data/gnr/.env      # 或 nano，需要 sudo（文件属主 gnrapp）
```

在文件里加（或改成）一行：

```ini
GITHUB_OAUTH_CALLBACK_URL=https://gnr-api.myaigchub.cn/api/auth/github/callback
```

同时确认已有的基址是对的（当前线上就是对的，不动即可）：

```ini
PUBLIC_BASE_URL=https://gnr-api.myaigchub.cn
```

> 两者同时存在时，`GITHUB_OAUTH_CALLBACK_URL` 优先；但它只影响 GitHub 登录的回调，
> **OIDC 登录（`/api/auth/oidc/...`）仍然用 `PUBLIC_BASE_URL`**。所以推荐两个都写对，
> 不要只删 `PUBLIC_BASE_URL` 来“曲线救国”。

重启生效：

```bash
sudo -n systemctl restart gnr-api
systemctl is-active gnr-api        # 期望 active
```

### 2.3 验证后端发出去的 redirect_uri 已变

在本机或任意能访问该域名的机器上：

```bash
curl -sI https://gnr-api.myaigchub.cn/api/auth/github/login | grep -i '^location:'
```

输出里 `redirect_uri=` 后面应**完全等于**你填进 GitHub 的那串（URL 编码后的形式）：

```
...&redirect_uri=https%3A%2F%2Fgnr-api.myaigchub.cn%2Fapi%2Fauth%2Fgithub%2Fcallback&scope=user%3Aemail&state=...
```

（`state=` 每次不同，`gnr_gh_state` cookie 是 HttpOnly + Secure，不影响验证。）

### 2.4 端到端验证一次

浏览器无痕窗口打开 <https://gnr.myaigchub.cn> → 点 GitHub 登录：

- 看到 GitHub 的「Authorize 捷音坊」授权页并带上正确的 `redirect_uri` 参数 → 白名单通了；
- 授权后回到 `https://gnr-api.myaigchub.cn/api/auth/github/callback?code=...&state=...`
  再 302 到 `https://gnr.myaigchub.cn/login?token=...` → 全链路通了；
- 若回调页报 `Invalid or missing OAuth state` → 见第 5 节第 2 条（cookie 路径）。

---

## 3. 场景 B：让**本地开发**也能用 GitHub 登录

GitHub OAuth App 只能登记一个 callback，线上已经占了 `https://gnr-api.myaigchub.cn/...`，
本地想登录就必须**另建一个只给开发用的 OAuth App**（GitHub 允许一个账号建多个 OAuth App）。

### 3.1 新建开发用 OAuth App

1. <https://github.com/settings/developers> → **OAuth Apps** → **New OAuth App**。
2. 填写：

   | 字段 | 值 |
   |---|---|
   | Application name | `捷音坊-本地开发`（随便起） |
   | Homepage URL | `http://localhost:58307` |
   | Authorization callback URL | `http://localhost:58306/api/auth/github/callback` |

3. 创建后在应用详情页拿到 **Client ID** 与 **Client secrets**（点 *Generate a new client secret*）。

### 3.2 本地 `.env`

仓库根的 `.env`（本地演示环境）里加上你自己的开发用凭据：

```ini
GITHUB_CLIENT_ID=<开发用 App 的 Client ID>
GITHUB_CLIENT_SECRET=<开发用 App 的 Client Secret>
GITHUB_OAUTH_CALLBACK_URL=http://localhost:58306/api/auth/github/callback
PUBLIC_BASE_URL=http://localhost:58306
COOKIE_SECURE=false
```

> 仓库根 `.env` 里已配 `COOKIE_SECURE=false`；**不要把线上那对 ID/Secret 拿到本地用**
> ——线上 App 的 callback 只允许 `https://gnr-api.myaigchub.cn/...`，本地发出去的 redirect_uri
> 对不上，GitHub 会直接拒绝。

### 3.3 局域网/其他机器访问时

如果从 `http://192.168.1.83:58307` 打开前端、后端是 `http://192.168.1.83:58306`，
那 redirect_uri 就是 `http://192.168.1.83:58306/api/auth/github/callback`。此时要注意两点：

1. GitHub 的 callback URL 是按**字符完全一致**比对的，内网 IP 与 `localhost` 是两个不同地址，
   只登记了 `localhost` 的话，用 IP 打开前端时登录必然报 redirect_uri 不匹配；
2. 授权完成后 GitHub 会把浏览器重定向到这个回调地址——如果这个地址对打开浏览器的机器不可达
   （比如在别人电脑或手机上点登录），流程就断在那里。

所以局域网演示建议登记 **实际会用的那个内网 IP 回调**（GitHub 允许 http 回调，不强制 https），
或者干脆避开 GitHub 登录、用游客模式 / OIDC。

---

## 4. 场景 C：换后端域名/端口（迁移时）

按顺序改，三处必须一致：

1. 新域名解析 + nginx + 证书就绪（参考 `config/nginx-goodnewsring.conf` 与线上
   `/etc/nginx/sites-enabled/gnr-api.myaigchub.cn.conf`）。
2. GitHub OAuth App → Authorization callback URL 改成 `https://<新域名>/api/auth/github/callback`。
3. 服务器 `/data/gnr/.env`：

   ```ini
   PUBLIC_BASE_URL=https://<新域名>
   GITHUB_OAUTH_CALLBACK_URL=https://<新域名>/api/auth/github/callback
   FRONTEND_URL=https://<前端域名>
   CORS_ORIGIN=https://<前端域名>
   ```

4. `sudo -n systemctl restart gnr-api` → 用 2.3 的命令确认 `Location` 头里的 redirect_uri 已变。

> 前端构建期还有 `GoodNewsRingWebPage/.env.production` 的 `VITE_API_BASE_URL`，
> 那是前端访问 API 的地址，**不是 OAuth 回调**，但换后端域名时要一起改并重新构建。

---

## 5. 常见报错对照表

| 现象 | 原因 | 处理 |
|---|---|---|
| `The redirect_uri is not associated with this application.` | GitHub 网页里登记的 callback 与后端发出的 redirect_uri 不一致（多/少了端口、http/https、末尾斜杠、路径不同） | 用 2.3 的命令取后端实际值，逐字符对照 GitHub 设置页；两处改成完全一致 |
| `Invalid or missing OAuth state` | ① 回调路径被改到不是 `/api/auth/github` 之下了（state cookie 的 Path 写死为 `/api/auth/github`，见 `user_handler_github_login.go:59`）；② cookie 丢失（`COOKIE_SECURE=true` 却在 http 上跑，或跨站） | 改 redirect_uri 时保持路径仍在 `/api/auth/github` 下；http 环境把 `COOKIE_SECURE` 设为 `false`；确认前端/后端同一站点（同 host 或同 registrable domain） |
| 点登录没反应 / 直接 302 到登录失败页 | `GITHUB_CLIENT_ID` 为空（`github_not_configured`） | 检查线上 `.env` 是否设置（只检查键存在，不要打印值） |
| 授权后停在 `callback` 页不回前端 | `FRONTEND_URL` 不对 | 设为 `https://gnr.myaigchub.cn`（线上已配） |
| 改了 `.env` 无变化 | 没重启 / 改的不是 systemd 读的那个文件 | `sudo -n systemctl restart gnr-api`；确认 `EnvironmentFile=/data/gnr/.env` |

---

## 6. 本仓库里的旧文档（地址已过时，别再照抄）

以下文档写于旧环境，里面的 `localhost:58306`、`api.goodnewsring.online` 等地址已不适用，
**以本文为准**：

- `docs/QUICK_FIX_OAUTH.md`
- `docs/OAUTH_CORRECT_SETUP.md`
- `docs/OAUTH_MULTI_ENV.md`（其中「subpath 也允许」经实测确实成立，但 scheme/host/端口必须一致，见第 0 节）
- `docs/GITHUB_OAUTH_SETUP.md`
- `scripts/fix_oauth.sh`、`scripts/setup_dev_oauth.sh`、`scripts/quick_setup_oauth.sh`

---

## 7. 当前线上实测结论（2026-12-16）

- `https://gnr-api.myaigchub.cn/api/auth/github/login` 实际 302 到：

  ```
  redirect_uri=https://gnr-api.myaigchub.cn/api/auth/github/callback
  ```

  与你贴出来的授权链接**完全一致**。
- 线上 `/data/gnr/.env` 已设置 `GITHUB_CLIENT_ID`、`GITHUB_CLIENT_SECRET`、
  `PUBLIC_BASE_URL`、`FRONTEND_URL`，**未设置** `GITHUB_OAUTH_CALLBACK_URL`
  （此时由 `PUBLIC_BASE_URL` + 默认路径生成，值一样）。
- 也就是说：**后端已经发出正确的 redirect_uri**。若浏览器里仍报
  `redirect_uri is not associated with this application`，问题只在 GitHub 网页的设置项
  ——按第 2.1 节把 Authorization callback URL 设为
  `https://gnr-api.myaigchub.cn/api/auth/github/callback` 即可，后端无需改动。

### 7.1 用户改完后的复核结果（2026-12-16 15:xx，用户反馈“已修改”）

用 token 交换端点对线上 client_id 做白名单判定：

| redirect_uri | 判定 |
|---|---|
| `https://gnr-api.myaigchub.cn/api/auth/github/callback` | ✅ 已登记（返回 `bad_verification_code`） |
| `…/callbackZZZ`、`…/github/other`、`http://gnr-api…` | ❌ `redirect_uri_mismatch` |
| `http://localhost:58306/api/auth/github/callback` | ❌ 未登记（本地仍不能登录，需另建开发用 App） |
| `http://localhost:58307/…/callback` | ❌ 未登记 |

配套检查：后端 `login` 302 的 `redirect_uri` 与登记值逐字一致；
`gnr_gh_state` cookie 为 `HttpOnly; Secure; SameSite=Lax`、`Path=/api/auth/github`；
回调端点无 `code` 时返回 400；`/api/auth/providers` 正常下发 GitHub；
线上 `PUBLIC_BASE_URL=https://gnr-api.myaigchub.cn`、`FRONTEND_URL=https://gnr.myaigchub.cn`、
`COOKIE_SECURE=true`、`GUEST_MODE_ENABLED=false`；`gnr-api` 自 2026-12-16 13:38 起 `active`。

结论：**GitHub 侧修改成功，整条链路配置自洽**；剩余只有「真人点一次授权」这一步需要浏览器完成。
