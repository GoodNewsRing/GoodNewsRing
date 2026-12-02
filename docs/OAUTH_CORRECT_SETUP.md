# GitHub OAuth 正确配置指南（更正版）

## ⚠️ 重要更正

**GitHub OAuth Apps 不支持多个回调URL！**

根据GitHub官方文档：
> OAuth apps cannot have multiple callback URLs, unlike GitHub Apps.

之前的多行配置方案是错误的，请按照以下正确方案配置。

---

## ✅ 解决方案

### 方案1：创建两个OAuth应用（推荐）

为开发和生产环境分别创建独立的OAuth应用。

#### 步骤1：创建开发环境OAuth应用

1. 访问：https://github.com/settings/developers
2. 点击 **New OAuth App**
3. 填写信息：

```
Application name: 捷音坊 - 开发环境 (Dev)
Homepage URL: http://localhost:58307
Authorization callback URL: http://localhost:58306/api/auth/github/callback
Application description: 本地开发环境
```

4. 点击 **Register application**
5. 记录 **Client ID** 和生成 **Client Secret**

#### 步骤2：配置本地环境

编辑 `GoodNewsRingApiServer/.env`：

```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=REDACTED_DB_PASSWORD
DB_NAME=goodnewsring

# JWT配置
JWT_SECRET=your-secret-key-here-change-in-production
JWT_EXPIRE_HOURS=720

# GitHub OAuth配置 - 开发环境
GITHUB_CLIENT_ID=你的开发环境Client_ID
GITHUB_CLIENT_SECRET=你的开发环境Client_Secret

# 服务器配置
SERVER_PORT=58306
CORS_ORIGIN=http://localhost:58307

# 音频文件路径
AUDIO_FILES_PATH=./audio

# 日志保留期配置
LOG_RETENTION_DAYS=30
```

编辑 `GoodNewsRingWebPage/.env`：

```bash
# API配置 - 开发环境
VITE_API_BASE_URL=http://localhost:58306

# GitHub OAuth配置 - 开发环境
VITE_GITHUB_CLIENT_ID=你的开发环境Client_ID
```

#### 步骤3：生产环境保持现有配置

生产环境继续使用当前的OAuth应用：

```
Application name: 捷音坊
Homepage URL: https://goodnewsring.online
Authorization callback URL: https://api.goodnewsring.online/api/auth/github/callback
Client ID: Ov23liUcRVge2EzA50Je
```

---

### 方案2：使用通配符路径（有限支持）

GitHub OAuth允许回调URL的**路径部分**使用子目录，但**不能更改域名和端口**。

例如，如果设置回调URL为：
```
http://localhost:58306/api/auth/github/callback
```

则以下redirect_uri都是允许的：
```
http://localhost:58306/api/auth/github/callback
http://localhost:58306/api/auth/github/callback/extra/path
```

但以下是**不允许的**：
```
https://api.goodnewsring.online/api/auth/github/callback  # 域名不同
http://localhost:58307/api/auth/github/callback           # 端口不同
```

**结论**：此方案**不适用**于你的情况，因为本地和生产环境域名/端口不同。

---

### 方案3：使用GitHub App（更强大但更复杂）

GitHub App支持多个回调URL，但配置更复杂。

#### 优点：
- ✅ 支持多个回调URL
- ✅ 更细粒度的权限控制
- ✅ 更好的API访问限制

#### 缺点：
- ❌ 配置更复杂
- ❌ 需要修改代码逻辑
- ❌ 学习曲线较陡

**不推荐**，除非你需要GitHub App的特殊功能。

---

### 方案4：临时切换回调URL（不推荐）

在GitHub OAuth应用中手动切换回调URL：

**本地开发时**：
```
Authorization callback URL: http://localhost:58306/api/auth/github/callback
```

**部署生产前**：
```
Authorization callback URL: https://api.goodnewsring.online/api/auth/github/callback
```

**缺点**：
- ❌ 频繁手动切换容易出错
- ❌ 团队协作困难
- ❌ 可能影响生产环境

---

## 🎯 推荐方案总结

**强烈推荐使用方案1：创建两个OAuth应用**

### 优点

✅ **完全隔离**：开发和生产环境完全独立
✅ **安全性高**：开发环境泄露不影响生产
✅ **团队友好**：每个开发者可以用自己的OAuth应用
✅ **无需切换**：一次配置，永久使用
✅ **易于管理**：清晰的环境区分

### 对比

| 方案 | 复杂度 | 安全性 | 推荐度 |
|------|--------|--------|--------|
| 两个OAuth应用 | ⭐ 简单 | ⭐⭐⭐ 高 | ⭐⭐⭐⭐⭐ |
| 通配符路径 | ⭐ 简单 | ⭐⭐ 中 | ❌ 不适用 |
| GitHub App | ⭐⭐⭐ 复杂 | ⭐⭐⭐ 高 | ⭐⭐ 有特殊需求时 |
| 手动切换 | ⭐ 简单 | ⭐ 低 | ❌ 不推荐 |

---

## 📝 快速配置脚本（方案1）

我将为你创建一个新的OAuth应用并配置：

### 步骤1：创建开发环境OAuth应用

```bash
# 1. 打开GitHub
open https://github.com/settings/applications/new

# 2. 填写信息（复制粘贴）：
# Application name: 捷音坊 - 开发环境
# Homepage URL: http://localhost:58307
# Authorization callback URL: http://localhost:58306/api/auth/github/callback

# 3. 点击 Register application

# 4. 记录新的 Client ID 和 Client Secret
```

### 步骤2：更新本地配置

创建配置更新脚本：

```bash
#!/bin/bash

echo "请输入开发环境的 GitHub Client ID:"
read DEV_CLIENT_ID

echo "请输入开发环境的 GitHub Client Secret:"
read DEV_CLIENT_SECRET

# 更新后端配置
sed -i '' "s/^GITHUB_CLIENT_ID=.*/GITHUB_CLIENT_ID=$DEV_CLIENT_ID/" GoodNewsRingApiServer/.env
sed -i '' "s/^GITHUB_CLIENT_SECRET=.*/GITHUB_CLIENT_SECRET=$DEV_CLIENT_SECRET/" GoodNewsRingApiServer/.env

# 更新前端配置
sed -i '' "s/^VITE_GITHUB_CLIENT_ID=.*/VITE_GITHUB_CLIENT_ID=$DEV_CLIENT_ID/" GoodNewsRingWebPage/.env

echo "✅ 配置已更新！"
echo "🔄 重启服务..."
./stop.sh && ./start.sh
```

---

## 🔍 验证配置

### 检查当前配置

```bash
# 查看后端配置
echo "后端 Client ID:"
grep GITHUB_CLIENT_ID GoodNewsRingApiServer/.env

# 查看前端配置
echo "前端 Client ID:"
grep VITE_GITHUB_CLIENT_ID GoodNewsRingWebPage/.env
```

### 测试登录

```bash
# 1. 启动服务
./start.sh

# 2. 访问应用
open http://localhost:58307

# 3. 点击"使用 GitHub 登录"
# 4. 应该跳转到GitHub授权页面
# 5. 授权后应该成功登录
```

---

## 🆘 常见问题

### Q1: 我已经有一个线上的OAuth应用了，还需要创建新的吗？

**A**: 是的。因为OAuth Apps不支持多个回调URL，你需要为开发环境创建一个新的OAuth应用。这是GitHub官方推荐的做法。

### Q2: 创建多个OAuth应用会有什么影响吗？

**A**: 完全没有影响。实际上这样更安全：
- 开发环境使用开发OAuth应用
- 生产环境使用生产OAuth应用
- 互不干扰，各自独立

### Q3: 我的团队成员也需要创建自己的OAuth应用吗？

**A**: 有两种选择：
1. **共享开发OAuth应用**：团队成员使用同一个开发环境的Client ID
2. **各自创建**：每个开发者创建自己的OAuth应用（更安全）

推荐方式1，在团队内部文档中记录开发环境的Client ID和Secret。

### Q4: 如果不小心泄露了Client Secret怎么办？

**A**: 立即在GitHub OAuth应用设置中：
1. 点击 **Regenerate client secret**
2. 更新 `.env` 文件
3. 重启服务

这就是为什么要区分开发和生产环境OAuth应用的原因。

---

## 📚 参考资源

- **GitHub OAuth文档**: https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app
- **官方说明**（OAuth Apps不支持多回调URL）: https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app
- **你的OAuth应用列表**: https://github.com/settings/developers

---

## 🎯 总结

1. ✅ **创建新的开发环境OAuth应用**
2. ✅ **更新本地 `.env` 配置文件**
3. ✅ **重启服务**
4. ✅ **测试登录**
5. ✅ **生产环境保持不变**

这样你就能在本地开发时使用GitHub登录，同时不影响线上环境！
