# Research: GoodNewsRing 外部服务依赖调研

**Question:** GoodNewsRing 产品依赖哪些外部服务？各自的角色、配置方式、风险点是什么？
**Context:** 需要全面了解产品的外部依赖，以评估可用性风险、成本和运维复杂度
**Deliverable:** 结构化调研报告（本文档）
**Time Box:** 30 分钟
**Scope:** Small

---

## 调研结论

GoodNewsRing 核心产品依赖 **12 类外部服务**，按业务角色分为 4 大类：核心存储、第三方 API、通知渠道、用户可配置目标。另有 **7 项为虚假依赖**（同集群共部署服务 4 项、内部通信 1 项、部署工具 1 项、SSL 证书 1 项）和 2 项开发安全工具，**不属于产品运行时依赖**。

---

## 一、核心存储（1 项）

| # | 服务 | 子项目 | 用途 | 配置方式 | 关键风险 |
|---|------|--------|------|---------|---------|
| 1 | **MySQL** | ApiServer | 主数据库，存储所有业务数据 | `DB_HOST/PORT/USER/PASSWORD/NAME` 环境变量 | 单点故障，无主从/集群配置 |

**关键发现：**
- MySQL 是业务核心依赖，但目前没有看到主从复制或故障转移配置

---

## 二、第三方 API（1 项）

| # | 服务 | 子项目 | 用途 | 配置方式 | 关键风险 |
|---|------|--------|------|---------|---------|
| 2 | **GitHub API (REST v3)** | ApiServer | OAuth 登录 + 仓库指标采集 | `GITHUB_CLIENT_ID/SECRET` + 用户 Personal Access Token | 未认证 60次/小时，认证 5000次/小时；用户 Token 加密存储 |

**关键发现：**
- GitHub API 是用户认证的唯一方式（无其他 OAuth Provider），属于关键路径
- GitHub API 速率限制通过 `X-RateLimit-*` 头部处理，有成熟的限流策略

---

## 三、通知渠道（8 项）

| # | 服务 | 子项目 | 用途 | 配置方式 | 关键风险 |
|---|------|--------|------|---------|---------|
| 5 | **SMTP (默认 Gmail)** | ApiServer | 邮件通知 | `SMTP_HOST/PORT/USER/PASSWORD` | Gmail 有发送限额，可能需要 App Password |
| 6 | **钉钉 Webhook** | ApiServer | 钉钉群通知 | 用户配置 Webhook URL + 可选 HMAC 签名 | 用户自行配置，平台不负责可用性 |
| 7 | **企业微信 Webhook** | ApiServer | 企微群通知 | 用户配置 Webhook URL | 同上 |
| 8 | **飞书 Webhook** | ApiServer | 飞书群通知 | 用户配置 Webhook URL + 可选 HMAC 签名 | 同上 |
| 9 | **Server酱** | ApiServer | 微信推送 | 用户配置 SendKey，调用 `sctapi.ftqq.com` | 依赖第三方服务可用性 |
| 10 | **Telegram Bot API** | ApiServer | Telegram 通知 | 用户配置 Bot Token + Chat ID | 需网络可达 `api.telegram.org` |
| 11 | **Slack Webhook** | ApiServer | Slack 通知 | 用户配置 Webhook URL | 同上 |
| 12 | **Discord Webhook** | ApiServer | Discord 通知 | 用户配置 Webhook URL | 同上 |

**关键发现：**
- 通知渠道分为两类：**平台配置**（SMTP）和**用户配置**（其他 7 种 Webhook）
- 用户配置的渠道，可用性由用户自行保障
- SMTP 是唯一由平台直接管理的通知渠道
- Telegram 在国内网络环境下可能不可达

---

## 四、用户可配置的 HTTP 目标（2 项）

| # | 服务 | 子项目 | 用途 | 配置方式 | 关键风险 |
|---|------|--------|------|---------|---------|
| 10 | **HTTP Pull 目标** | PullGoat | 从用户指定 URL 拉取指标数据 | 用户配置 URL + 可选 Bearer Token + Headers | SSRF 风险 |
| 11 | **HTTP Push 目标 / Generic Webhook** | PushGoat + ApiServer | 向用户指定 URL 推送指标/通知 | 用户配置 URL + Method + Headers + Body 模板 | SSRF 风险 |

**关键发现：**
- 这两个服务会向用户指定的 URL 发起请求，存在 SSRF（服务端请求伪造）风险
- 需要确保有 URL 白名单或内网 IP 过滤机制

---

## 五、虚假依赖澄清（7 项，非产品运行时依赖）

> **重要澄清：** 以下 7 项在初步调研中被误判为"外部服务依赖"，但经过代码级验证，均**不属于产品运行时依赖**。

### 5.1 内部通信（1 项）

| # | 服务 | 子项目 | 误判原因 | 实际情况 |
|---|------|--------|---------|---------|
| 13 | **WebSocket** | ApiServer <-> WebPage | 初看以为是外部 WebSocket 服务 | **内部通信机制**。ApiServer 使用 gorilla/websocket 库自行托管 WS 端点，WebPage 前端连接回同一台服务器（`WS_BASE_URL` 由 `API_BASE_URL` 推导）。这是组件间通信方式，不是对外部服务的依赖 |

**验证证据：**
- `GoodNewsRingApiServer/internal/websocket/` — 服务器端自行实现 WS 连接管理
- `GoodNewsRingWebPage/src/config/api.ts` — `WS_BASE_URL` = `API_BASE_URL.replace('http','ws')`，前端连回自己服务器
- `GoodNewsRingWebPage/src/contexts/WebSocketContext.tsx` — WS 连接地址指向同源服务器
- gorilla/websocket 是 Go 标准库级别的 WebSocket 实现，不是外部服务

### 5.2 部署工具（1 项）

| # | 服务 | 子项目 | 误判原因 | 实际情况 |
|---|------|--------|---------|---------|
| 14 | **远程 SSH 服务器** | Deploy 脚本 | 主机地址曾出现在代码库中 | **仅部署脚本使用**。跳板机地址 只在 `deploy/host/` 目录的部署配置中出现，运行中的应用服务（ApiServer/WebPage/PullGoat/PushGoat）从未连接此 IP |

**验证证据：**
- `deploy/host/.env` — SSH IP 仅在此部署配置文件中
- 搜索全部业务代码 — 无任何运行时代码引用此 IP 或发起 SSH 连接
- 应用部署后，SSH 连接就断开了，不属于运行时依赖

### 5.3 SSL 证书（1 项）

| # | 服务 | 子项目 | 误判原因 | 实际情况 |
|---|------|--------|---------|---------|
| 15 | **Cloudflare** | Nginx | nginx 配置中出现了 "cloudflare" | **仅使用 Cloudflare Origin 证书文件名**。nginx 配置中的 `/etc/nginx/ssl/cloudflare.crt` 和 `cloudflare.key` 只是 SSL 证书文件的命名，应用代码中零 Cloudflare API 调用。证书可来自任何 CA，Cloudflare 仅是证书签发者 |

**验证证据：**
- `config/nginx-goodnewsring.conf` — 只有 SSL 证书文件路径引用，无 API 调用
- 搜索全部业务代码 — 无任何 Cloudflare SDK/API 调用
- Cloudflare CDN 功能（如果有）是 DNS 层面的流量代理，应用层无感知

### 5.4 同集群共部署服务（4 项）

---

| # | 服务 | 子项目 | 误判原因 | 实际情况 |
|---|------|--------|---------|---------|
| 16 | **Dify AI Platform** | k8s-dify | 与 GoodNewsRing 共享 K8s 集群 | **独立子系统，零业务关联**。代码库中零引用、零 API 调用、零共享数据 |
| 17 | **PostgreSQL** | k8s-dify | 同集群存在 PG 实例 | **仅 Dify 使用**，GoodNewsRing 使用 MySQL，无任何 PG 连接 |
| 18 | **Redis** | k8s-dify | 同集群存在 Redis 实例 | **仅 Dify 使用**，GoodNewsRing 无任何 Redis 连接 |
| 19 | **OpenAI API** | k8s-dify (via Dify) | OpenAI API 调用存在于集群中 | **GoodNewsRing 不直接调用**，仅 Dify 平台内部使用 |

**关键发现：**
- Dify 是完全独立的子系统，有自己的 namespace、数据库、缓存、域名
- GoodNewsRing 的 4 个核心服务（ApiServer/WebPage/PullGoat/PushGoat）代码中**无任何 Dify 引用**
- 删除 k8s-dify 目录和相关部署，GoodNewsRing 功能完全不受影响
- PostgreSQL 和 Redis 的弱密码风险仅影响 Dify 平台，不影响核心业务

---

## 六、安全工具（2 项，非生产依赖）

| # | 服务 | 子项目 | 用途 | 配置方式 | 关键风险 |
|---|------|--------|------|---------|---------|
| 20 | **Nuclei** | SecurityTests | 漏洞扫描 | 二进制路径配置 `config.yaml` | 需本地安装 |
| 21 | **SQLMap / Nmap** | SecurityTests | SQL 注入检测 / 端口扫描 | 二进制路径配置 `config.yaml` | 需本地安装 |

**关键发现：**
- 安全工具是开发/测试时使用，非生产依赖
- 需要本地安装对应二进制文件

---

## 风险矩阵

| 风险等级 | 依赖服务 | 原因 |
|---------|---------|------|
| **高** | MySQL | 单点故障，无主从，宕机全站不可用 |
| **高** | GitHub API | 唯一 OAuth 认证方式，不可用则无法登录/注册 |
| **中** | SMTP (Gmail) | 发送限额，Gmail 安全策略可能变更 |
| **中** | Server酱 | 第三方服务，可用性不受控 |
| **中** | Telegram Bot API | 国内网络可达性问题 |
| **中** | HTTP Pull/Push 目标 | SSRF 风险 |
| **低** | 钉钉/企微/飞书/Slack/Discord Webhook | 用户自行配置，平台仅做转发 |
| **虚假** | WebSocket | 内部通信机制（gorilla/websocket 库，服务器自托管端点，前端连接回同源） |
| **虚假** | 远程 SSH 服务器 | 仅部署脚本使用，运行时零引用 |
| **虚假** | Cloudflare | 仅 SSL 证书文件名引用，零 API 调用 |
| **虚假** | Dify + PostgreSQL + Redis + OpenAI API | 共部署附属服务，与核心业务完全无关，可独立移除 |

---

## 行动建议

1. **MySQL 高可用** — 当前为单节点，建议增加主从复制或至少定期备份策略
2. **多 OAuth Provider** — GitHub 作为唯一登录方式风险较高，建议增加 Google/GitLab/Email 等备选
3. **SSRF 防护** — HTTP Pull/Push 功能应对目标 URL 做内网 IP 过滤
4. **Dify 密码加固** — PostgreSQL/Redis 的 Dify 的默认弱口令应替换为强密码（仅影响 Dify 平台，不影响核心业务）
5. **评估 Dify 独立性** — 如 Dify 未被团队使用，考虑移除以减少运维负担和资源占用
6. **SMTP 备选** — 考虑支持 SendGrid/阿里云邮件等商用邮件服务作为备选

---

## 信息源

- 代码库文件分析（go.mod, config.yaml, .env, .env.example, nginx 配置, K8s manifests）
- GitHub API 官方文档关于速率限制的说明（代码中已有实现）
- Dify 官方部署文档（K8s 配置参考）
