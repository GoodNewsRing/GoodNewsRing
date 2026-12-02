# 🚨 快速修复 GitHub OAuth 错误

## 错误原因

你看到的错误信息：
```
The redirect_uri is not associated with this application.
```

**原因**: GitHub OAuth应用的回调地址配置不正确。

---

## ⚡ 快速修复（3步搞定）

### 方法1: 使用自动修复脚本 (推荐)

```bash
./fix_oauth.sh
```

脚本会：
1. 自动打开GitHub设置页面
2. 提示你需要填写的内容
3. 自动重启后端服务

### 方法2: 手动修复

#### 第1步：打开GitHub设置

访问：https://github.com/settings/developers

或者点击你的头像 → Settings → Developer settings → OAuth Apps

#### 第2步：编辑你的应用

找到 Client ID 为 `Ov23liUcRVge2EzA50Je` 的应用，点击编辑

#### 第3步：更新回调地址

在 **Authorization callback URL** 字段中填写：

```
http://localhost:58306/api/auth/github/callback
```

**重要提示**：
- ✅ 必须是 `localhost:58306`（后端端口）
- ✅ 必须包含 `/api/auth/github/callback` 路径
- ❌ 不要填成 58307（那是前端端口）

#### 第4步：保存并重启

点击 **Update application**，然后重启后端：

```bash
./stop.sh
./start.sh
```

---

## 🎯 正确的配置示例

### GitHub OAuth 应用配置

```
Application name: 捷音坊 - GoodNewsRing
Homepage URL: http://localhost:58307
Authorization callback URL: http://localhost:58306/api/auth/github/callback
                            ^^^^^^^^^^^^^^^^ 注意是58306，不是58307
```

### 配置说明

| 配置项 | 值 | 说明 |
|--------|-----|------|
| 前端地址 | http://localhost:58307 | 用户访问的页面 |
| 后端地址 | http://localhost:58306 | API服务地址 |
| OAuth回调 | http://localhost:58306/api/auth/github/callback | GitHub授权后跳转地址 |

**流程说明**：
1. 用户在前端（58307）点击"GitHub登录"
2. 跳转到GitHub授权页面
3. 用户授权后，GitHub跳转到后端回调地址（58306）
4. 后端处理后，返回token给前端
5. 前端完成登录

---

## 🔍 验证配置

配置完成后，测试登录流程：

### 1. 访问应用
```bash
open http://localhost:58307
```

### 2. 点击"使用 GitHub 登录"

### 3. 应该看到GitHub授权页面
而不是错误提示

### 4. 授权后应该自动跳转回应用

---

## 🆘 如果还有问题

### 问题1: 点击登录后没反应

**检查**：
```bash
# 查看前端配置
cat GoodNewsRingWebPage/.env

# 应该包含：
# VITE_API_BASE_URL=http://localhost:58306
# VITE_GITHUB_CLIENT_ID=Ov23liUcRVge2EzA50Je
```

### 问题2: 授权后显示404

**检查后端是否运行**：
```bash
curl http://localhost:58306/health

# 应该返回:
# {"service":"GoodNewsRingApiServer","status":"ok","timestamp":...}
```

### 问题3: 仍然显示 redirect_uri 错误

**清除缓存后重试**：
```bash
# 1. 清除浏览器缓存（或使用无痕模式）
# 2. 重启服务
./stop.sh && ./start.sh

# 3. 再次尝试登录
```

---

## 📞 需要详细教程？

查看完整配置文档：
```bash
cat GITHUB_OAUTH_SETUP.md
```

或者在浏览器中打开：
```bash
open GITHUB_OAUTH_SETUP.md
```

---

## ✅ 检查清单

配置前请确认：

- [ ] GitHub OAuth应用的 **Authorization callback URL** 是 `http://localhost:58306/api/auth/github/callback`
- [ ] `.env` 文件中的 `GITHUB_CLIENT_ID` 正确
- [ ] `.env` 文件中的 `GITHUB_CLIENT_SECRET` 正确
- [ ] 后端服务运行在 58306 端口
- [ ] 前端服务运行在 58307 端口

全部确认后，重启服务即可。
