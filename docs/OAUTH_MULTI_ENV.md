# ⚠️ 此文档已过期，请勿使用！

## ❌ 错误信息

此文档包含**错误信息**：GitHub OAuth Apps **不支持**配置多个回调URL！

根据GitHub官方文档：
> OAuth apps cannot have multiple callback URLs, unlike GitHub Apps.

---

## ✅ 请查看正确的配置文档

**正确的配置指南**: `OAUTH_CORRECT_SETUP.md`

```bash
cat OAUTH_CORRECT_SETUP.md
```

**快速配置脚本**:
```bash
chmod +x setup_dev_oauth.sh
./setup_dev_oauth.sh
```

---

## 📋 以下内容已过期，请忽略

~~你的OAuth应用配置了线上回调地址：
```
https://api.goodnewsring.online/api/auth/github/callback
```

现在需要在本地开发时也能使用GitHub登录。~~

---

## ~~❌ 错误方案：配置多个回调URL~~

~~GitHub OAuth 支持配置多个回调地址，可以同时支持线上和本地环境！~~

**此方案不适用于OAuth Apps，仅适用于GitHub Apps！**

### 配置步骤

#### 1. 打开GitHub OAuth应用设置

访问：https://github.com/settings/developers

或运行：
```bash
open https://github.com/settings/developers
```

#### 2. 编辑你的OAuth应用

找到 Client ID 为 `Ov23liUcRVge2EzA50Je` 的应用，点击编辑

#### 3. 配置多个回调URL

在 **Authorization callback URL** 字段中，每行添加一个URL：

```
https://api.goodnewsring.online/api/auth/github/callback
http://localhost:58306/api/auth/github/callback
```

**截图示例**：
```
┌─────────────────────────────────────────────────────────────┐
│ Authorization callback URL *                                │
│ ┌─────────────────────────────────────────────────────────┐ │
│ │ https://api.goodnewsring.online/api/auth/github/callba │ │
│ │ http://localhost:58306/api/auth/github/callback        │ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

#### 4. 保存配置

点击 **Update application** 保存

#### 5. 无需修改代码

配置完成后，应用会自动根据访问来源使用对应的回调地址：
- 从 `https://goodnewsring.online` 访问 → 使用线上回调
- 从 `http://localhost:58307` 访问 → 使用本地回调

---

## 🔄 工作原理

### OAuth授权流程

```
┌─────────────┐         ┌─────────────┐         ┌──────────────┐
│   用户访问   │ ------> │   GitHub    │ ------> │  回调后端    │
│  前端页面   │         │   授权页面   │         │  处理登录    │
└─────────────┘         └─────────────┘         └──────────────┘

线上环境：
前端: https://goodnewsring.online
回调: https://api.goodnewsring.online/api/auth/github/callback

本地环境：
前端: http://localhost:58307
回调: http://localhost:58306/api/auth/github/callback
```

### 应用如何选择回调地址

前端代码会根据当前环境自动使用正确的API地址：

```typescript
// GoodNewsRingWebPage/src/config/api.ts
export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:58306';

// Login.tsx 中
const redirectUri = encodeURIComponent(`${API_BASE_URL}/api/auth/github/callback`);
```

---

## 🔧 环境配置

### 本地开发环境

确保前端 `.env` 配置正确：

```bash
# GoodNewsRingWebPage/.env
VITE_API_BASE_URL=http://localhost:58306
VITE_GITHUB_CLIENT_ID=Ov23liUcRVge2EzA50Je
```

### 生产环境

生产环境的 `.env` 配置：

```bash
# GoodNewsRingWebPage/.env.production
VITE_API_BASE_URL=https://api.goodnewsring.online
VITE_GITHUB_CLIENT_ID=Ov23liUcRVge2EzA50Je
```

---

## ✅ 验证配置

### 1. 验证本地环境

```bash
# 确保服务运行
./start.sh

# 访问本地应用
open http://localhost:58307

# 点击"使用 GitHub 登录"
# 应该能正常跳转到GitHub授权页面
```

### 2. 检查回调URL

登录时查看浏览器地址栏，应该看到：

**本地环境**：
```
https://github.com/login/oauth/authorize?client_id=Ov23liUcRVge2EzA50Je&redirect_uri=http%3A%2F%2Flocalhost%3A58306%2Fapi%2Fauth%2Fgithub%2Fcallback&scope=user:email
```

**线上环境**：
```
https://github.com/login/oauth/authorize?client_id=Ov23liUcRVge2EzA50Je&redirect_uri=https%3A%2F%2Fapi.goodnewsring.online%2Fapi%2Fauth%2Fgithub%2Fcallback&scope=user:email
```

### 3. 测试登录流程

- [ ] 本地环境能正常登录
- [ ] 线上环境能正常登录
- [ ] 两个环境互不干扰

---

## 🐛 常见问题

### 问题1: 本地登录还是显示 redirect_uri 错误

**检查**：
1. GitHub OAuth应用是否添加了本地回调URL
2. 前端 `.env` 中的 `VITE_API_BASE_URL` 是否正确
3. 清除浏览器缓存或使用无痕模式

**快速修复**：
```bash
# 重启服务
./stop.sh && ./start.sh

# 使用无痕模式访问
open -na "Google Chrome" --args --incognito http://localhost:58307
```

### 问题2: 线上环境突然不能登录了

**检查**：
确保GitHub OAuth应用中保留了线上回调URL：
```
https://api.goodnewsring.online/api/auth/github/callback
```

### 问题3: 需要支持 127.0.0.1

如果有时用 `127.0.0.1` 访问，再添加一个回调：
```
https://api.goodnewsring.online/api/auth/github/callback
http://localhost:58306/api/auth/github/callback
http://127.0.0.1:58306/api/auth/github/callback
```

### 问题4: 不同开发者的本地端口不同

如果团队成员使用不同端口（如58306、8080等），可以添加多个：
```
https://api.goodnewsring.online/api/auth/github/callback
http://localhost:58306/api/auth/github/callback
http://localhost:8080/api/auth/github/callback
```

---

## 🌍 部署检查清单

### 本地开发

- [ ] GitHub OAuth配置了 `http://localhost:58306/api/auth/github/callback`
- [ ] `.env` 配置 `VITE_API_BASE_URL=http://localhost:58306`
- [ ] 后端运行在 58306 端口
- [ ] 前端运行在 58307 端口

### 生产环境

- [ ] GitHub OAuth配置了 `https://api.goodnewsring.online/api/auth/github/callback`
- [ ] `.env.production` 配置 `VITE_API_BASE_URL=https://api.goodnewsring.online`
- [ ] 域名DNS正确解析
- [ ] HTTPS证书配置正确

---

## 📝 快速配置命令

```bash
# 1. 打开GitHub OAuth设置
open https://github.com/settings/developers

# 2. 在 Authorization callback URL 中添加（每行一个）：
#    https://api.goodnewsring.online/api/auth/github/callback
#    http://localhost:58306/api/auth/github/callback

# 3. 保存后重启本地服务
./stop.sh && ./start.sh

# 4. 测试登录
open http://localhost:58307
```

---

## 💡 最佳实践

### 推荐配置

1. **使用环境变量**
   - 本地开发使用 `.env`
   - 生产环境使用 `.env.production`
   
2. **配置完整的回调URL列表**
   ```
   https://api.goodnewsring.online/api/auth/github/callback  # 生产
   http://localhost:58306/api/auth/github/callback           # 本地
   http://127.0.0.1:58306/api/auth/github/callback           # 备用
   ```

3. **使用版本控制**
   - `.env.example` 提交到git
   - `.env` 和 `.env.production` 添加到 `.gitignore`

### 团队协作

为团队成员准备环境配置模板：

```bash
# .env.example
VITE_API_BASE_URL=http://localhost:58306
VITE_GITHUB_CLIENT_ID=Ov23liUcRVge2EzA50Je
# VITE_GITHUB_CLIENT_SECRET 仅在后端需要
```

---

## 🔗 相关资源

- **GitHub OAuth文档**: https://docs.github.com/en/apps/oauth-apps/building-oauth-apps
- **你的OAuth应用**: https://github.com/settings/developers
- **本地前端**: http://localhost:58307
- **本地后端**: http://localhost:58306
- **线上前端**: https://goodnewsring.online
- **线上后端**: https://api.goodnewsring.online

---

需要帮助？运行测试检查配置：

```bash
# 检查环境配置
cat GoodNewsRingWebPage/.env

# 检查后端状态
curl http://localhost:58306/health

# 查看OAuth配置
cat GoodNewsRingApiServer/.env | grep GITHUB
```
