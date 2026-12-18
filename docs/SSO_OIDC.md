# OIDC SSO 接入指南

捷音坊支持企业用**自己的身份提供方（IdP）**登录：Okta、Azure AD / Entra ID、Google Workspace、
Keycloak、Authing、飞书 / 钉钉（OIDC 模式）等，只要对方支持标准 **OpenID Connect**。

## 1. 在 IdP 侧登记一个应用

| 字段 | 值 |
|---|---|
| Application type | Web application（授权码模式） |
| Redirect URI | `https://<你的后端域名>/api/auth/oidc/<provider-id>/callback` |
| Allowed grant | Authorization Code + PKCE |
| Scopes | `openid profile email`（需要组信息时追加 IdP 对应的 groups scope） |

`<provider-id>` 由你自定义（如 `okta`、`azure`），必须与下面的配置里 `id` 一致。

## 2. 在后端配置 provider

通过环境变量 `OIDC_PROVIDERS` 声明（JSON 数组，支持多个 IdP）。**不要**把 client_secret 写进仓库。

```json
[
  {
    "id": "okta",
    "display_name": "公司 Okta",
    "issuer": "https://acme.okta.com",
    "client_id": "0oa123",
    "client_secret": "<从 IdP 拿到的 secret>",
    "scopes": "openid profile email groups"
  }
]
```

部署时用 `deploy.sh` 的环境变量传入：

```bash
export GNR_OIDC_PROVIDERS='[...上文的 JSON...]'
export GNR_OIDC_ADMIN_GROUPS='gnr-admins,sre'   # 命中任一组的用户自动成为管理员
export GNR_PUBLIC_BASE_URL='https://api.goodnewsring.online'
./deploy.sh
```

| 环境变量 | 说明 | 默认 |
|---|---|---|
| `OIDC_PROVIDERS` | provider 列表 JSON，见上文 | 空（仅 GitHub 登录） |
| `OIDC_ADMIN_GROUPS` | 逗号分隔的组名，登录时命中即授予管理员 | 空 |
| `OIDC_ALLOW_EMAIL_LINKING` | 是否允许把 SSO 身份绑定到「同邮箱的既有账号」 | `false` |
| `PUBLIC_BASE_URL` | 后端对外地址，用于拼 redirect_uri | 按请求推断 |
| `FRONTEND_URL` | 登录成功后回跳的前端地址 | 按请求推断 |
| `COOKIE_SECURE` | state/nonce cookie 是否带 Secure | `true` |

## 3. 登录流程

```
浏览器                     捷音坊后端                      企业 IdP
  |  GET /login                |                              |
  |--------------------------->|                              |
  |  GET /api/auth/providers   |                              |
  |<---------------------------|  {github, okta, ...}         |
  |                            |                              |
  |  GET /api/auth/oidc/okta/login                              |
  |--------------------------->|  discovery + 生成 state/nonce |
  |                            |------------------------------>
  |       302 到 IdP 授权页（带 state/nonce/PKCE）               |
  |<---------------------------|                              |
  |                                  用户在这里完成企业登录       |
  |  GET /api/auth/oidc/okta/callback?code=...&state=...        |
  |--------------------------->|                              |
  |                            |  换 token、验 ID Token        |
  |                            |------------------------------>
  |                            |  (iss/aud/exp/签名/nonce)     |
  |                            |  按 (oidc:okta, sub) 建/查用户 |
  |  302 /login?token=<本地JWT> |                              |
  |<---------------------------|                              |
```

## 4. 认人与账号绑定规则（安全约束）

- 唯一身份键是 **`(provider, subject)`**：provider 形如 `oidc:<id>`，subject 是 OIDC 的 `sub`。
  同一个 `sub` 在不同 IdP 之间不会互相撞车。
- **绝不按邮箱或用户名自动合并账号**。旧版本按 `email` 合并，任何 IdP 声称某邮箱就能接管
  对应账号；该行为已删除。
- 只有显式设置 `OIDC_ALLOW_EMAIL_LINKING=true` **且** IdP 返回 `email_verified=true` 时，才允许
  把首次登录的 SSO 身份绑定到一个**尚未绑定任何 provider**、邮箱相同的既有账号。企业环境
  建议保持关闭，改为由管理员在用户管理页把账号预先按邮箱建好再走 `OIDC_ALLOW_EMAIL_LINKING`
  一次性开启。
- 组映射（`OIDC_ADMIN_GROUPS`）只**提升**权限，不会因为组消失而自动降级，避免误伤手工设置的管理员。

## 5. 本地联调

后端：

```bash
export JWT_SECRET=$(openssl rand -hex 32)
export OIDC_PROVIDERS='[{"id":"dev","display_name":"本地测试 IdP","issuer":"https://your-idp.test","client_id":"cid","client_secret":"sec"}]'
export GUEST_MODE_ENABLED=true
go run ./cmd/server
```

浏览器打开 `http://localhost:58307/login`，按钮会随 `/api/auth/providers` 动态出现。

## 6. 常见问题

| 现象 | 原因 |
|---|---|
| 只看到 GitHub 按钮 | `OIDC_PROVIDERS` 为空或 JSON 解析失败，看后端日志 `SSO: OIDC_PROVIDERS 解析失败` |
| 回跳 `/login?error=provider_unavailable` | discovery 拉不到（issuer 写错 / 网络不通 / HTTPS 证书问题） |
| `error=invalid_assertion` | ID Token 验签或 `aud` 不匹配，检查 `client_id` 是否与 IdP 登记一致 |
| `error=state_missing` | cookie 没有送达：检查 `PUBLIC_BASE_URL`、`COOKIE_SECURE`、反向代理是否吞了 cookie |
| 用户登录后没有管理员 | 组 claim 名不对（默认读 `groups`），或 `OIDC_ADMIN_GROUPS` 未配置 |
