# GitHub OAuth 配置教程

## 问题说明

如果你看到这个错误：
```
The redirect_uri is not associated with this application.
```

说明你的GitHub OAuth应用配置中的**Authorization callback URL**与应用实际使用的不匹配。

---

## 🔧 完整配置步骤

### 步骤1: 访问GitHub OAuth Apps设置

1. 登录GitHub账号
2. 访问：https://github.com/settings/developers
3. 或者点击：
   - 右上角头像 → **Settings**
   - 左侧菜单 → **Developer settings**
   - 左侧菜单 → **OAuth Apps**

### 步骤2: 创建或编辑OAuth应用

#### 如果是创建新应用：

点击 **New OAuth App** 按钮

#### 如果是编辑现有应用：

找到你的应用（Client ID: `Ov23liUcRVge2EzA50Je`），点击应用名称进入编辑页面

### 步骤3: 填写应用信息

填写以下信息：

| 字段 | 值 | 说明 |
|------|-----|------|
| **Application name** | `捷音坊 - GoodNewsRing` | 应用名称（可自定义） |
| **Homepage URL** | `http://localhost:58307` | 应用主页地址 |
| **Application description** | `产品增长指标管理平台` | 应用描述（可选） |
| **Authorization callback URL** | `http://localhost:58306/api/auth/github/callback` | ⚠️ **最关键的配置** |

#### ⚠️ 重点说明

**Authorization callback URL** 必须精确填写为：

```
http://localhost:58306/api/auth/github/callback
```

**注意事项**：
- ✅ 必须是 `http://localhost:58306`（后端端口）
- ✅ 必须包含完整路径 `/api/auth/github/callback`
- ❌ 不要用 `127.0.0.1`（除非前端也用127.0.0.1）
- ❌ 不要用 `58307`（那是前端端口）
- ❌ 路径末尾不要加 `/`

### 步骤4: 保存并获取凭证

1. 点击 **Register application** (新建) 或 **Update application** (更新)
2. 保存后会看到：
   - **Client ID**: 已经有了 `Ov23liUcRVge2EzA50Je`
   - **Client Secret**: 需要点击 **Generate a new client secret** 生成新的

3. **重要**：立即复制 Client Secret，它只显示一次！

### 步骤5: 更新本地配置

编辑 `.env` 文件（已经配置好，确认一下）：

```bash
# GitHub OAuth配置
GITHUB_CLIENT_ID=Ov23liUcRVge2EzA50Je
GITHUB_CLIENT_SECRET=REDACTED_GITHUB_CLIENT_SECRET
```

如果生成了新的 Client Secret，请更新 `GITHUB_CLIENT_SECRET` 的值。

### 步骤6: 重启应用

```bash
# 停止当前服务
./stop.sh

# 重新启动
./start.sh
```

或者只重启后端：

```bash
# 杀死后端进程
kill $(cat backend.pid)

# 重新启动后端
cd GoodNewsRingApiServer
nohup go run cmd/server/main.go > ../backend.log 2>&1 &
echo $! > ../backend.pid
cd ..
```

---

## 🌍 生产环境配置

如果部署到生产环境（例如：https://goodnewsring.online），需要：

### 1. 创建生产环境的OAuth应用

在GitHub上创建另一个OAuth应用，配置：

```
Application name: 捷音坊 (生产环境)
Homepage URL: https://goodnewsring.online
Authorization callback URL: https://goodnewsring.online/api/auth/github/callback
```

### 2. 配置多个回调URL

GitHub OAuth现在支持多个回调URL，可以同时配置：

```
http://localhost:58306/api/auth/github/callback
https://goodnewsring.online/api/auth/github/callback
```

这样开发和生产环境可以共用一个OAuth应用。

---

## ✅ 验证配置

### 1. 检查GitHub OAuth应用设置

访问：https://github.com/settings/applications/2550949

确认 **Authorization callback URL** 显示为：
```
http://localhost:58306/api/auth/github/callback
```

### 2. 测试OAuth流程

1. 访问：http://localhost:58307
2. 点击 **使用 GitHub 登录**
3. 应该跳转到GitHub授权页面（不再显示错误）
4. 点击 **Authorize** 授权
5. 自动跳转回应用并完成登录

### 3. 检查后端日志

```bash
tail -f backend.log
```

成功的日志应该包含：
```
[GIN] GET /api/auth/github/callback
```

---

## 🐛 常见问题

### 问题1：仍然显示 redirect_uri 错误

**解决方案**：
1. 确认GitHub OAuth应用的回调URL完全正确
2. 清除浏览器缓存
3. 重启后端服务
4. 尝试使用无痕模式访问

### 问题2：Client Secret 忘记了

**解决方案**：
1. 在GitHub OAuth应用设置页面
2. 点击 **Generate a new client secret**
3. 复制新的Secret
4. 更新 `.env` 文件中的 `GITHUB_CLIENT_SECRET`
5. 重启后端

### 问题3：授权后跳转到错误的地址

**检查**：
- 前端 `.env` 中的 `VITE_API_BASE_URL` 是否正确
- 应该是：`VITE_API_BASE_URL=http://localhost:58306`

### 问题4：本地开发用 localhost，但有时用 127.0.0.1

**建议**：统一使用 `localhost`

如果必须同时支持，在GitHub OAuth应用中配置多个回调URL：
```
http://localhost:58306/api/auth/github/callback
http://127.0.0.1:58306/api/auth/github/callback
```

---

## 📝 快速修复命令

如果你已经有OAuth应用，只需要更新回调URL：

```bash
# 1. 访问GitHub设置
open https://github.com/settings/developers

# 2. 找到你的应用，编辑 Authorization callback URL 为：
# http://localhost:58306/api/auth/github/callback

# 3. 保存后重启后端
./stop.sh && ./start.sh
```

---

## 🔗 相关链接

- **GitHub OAuth文档**: https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps
- **你的OAuth应用**: https://github.com/settings/developers
- **本地前端**: http://localhost:58307
- **本地后端**: http://localhost:58306

---

## 📞 需要帮助？

如果按照以上步骤操作后仍有问题，请检查：

1. ✅ GitHub OAuth应用的回调URL是否完全正确
2. ✅ `.env` 文件中的 Client ID 和 Secret 是否正确
3. ✅ 后端服务是否在 58306 端口运行
4. ✅ 前端配置的 API_BASE_URL 是否正确

运行测试命令：
```bash
# 检查后端健康状态
curl http://localhost:58306/health

# 检查OAuth配置（查看.env）
cat GoodNewsRingApiServer/.env | grep GITHUB

# 查看后端日志
tail -f backend.log
```
