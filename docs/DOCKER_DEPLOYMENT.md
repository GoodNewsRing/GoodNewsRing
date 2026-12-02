# GoodNewsRing Docker 部署指南

## 镜像信息

镜像托管在 GitHub Container Registry（GHCR）：

| 组件 | 镜像 |
| --- | --- |
| 前端 | `ghcr.io/goodnewsring/goodnewsring-frontend` |
| 后端 | `ghcr.io/goodnewsring/goodnewsring-backend` |
| PullGoat | `ghcr.io/goodnewsring/goodnewsring-pullgoat` |
| PushGoat | `ghcr.io/goodnewsring/goodnewsring-pushgoat` |

- **可用标签**：`latest`、`<版本号>`（如 `1.0.0`）、`<主.次>`（如 `1.0`）
- **包可见性**：private。拉取前需先登入（`docker login ghcr.io`），
  使用一个有 `read:packages` 权限的 token。
- **保留策略**：每个包只保留最近 **3** 个发布版本，更早的由 release workflow 自动删除。

### 发布新版本

镜像由各子仓库的 GitHub Actions（`.github/workflows/ghcr.yml`）构建，
本机不构建、不推送。发版流程：

```bash
cd GoodNewsRingApiServer          # 或 GoodNewsRingWebPage 等
git tag v1.2.3
git push origin v1.2.3            # 触发 Actions 构建、推送并自检
```

打带 `-rc` 后缀的预发布 tag（如 `v1.2.3-rc.1`）只会发布该版本，不会覆盖 `latest`。

## 🔒 安全说明

**重要：本镜像不包含任何敏感配置信息！**

- 所有敏感数据（数据库密码、JWT密钥、GitHub密钥等）必须通过环境变量在运行时传入
- `.env` 文件已被 `.dockerignore` 排除，不会打包到镜像中
- 生产环境部署时，请确保使用强密码和安全的密钥管理

## 快速部署

### 前置要求

1. 确保已安装 Docker
2. 准备好MySQL数据库服务器
3. 创建数据库和用户：

```sql
CREATE DATABASE goodnewsring CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'goodnewsring'@'%' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON goodnewsring.* TO 'goodnewsring'@'%';
FLUSH PRIVILEGES;
```

### 使用 Docker 命令

```bash
# 拉取镜像
docker pull ghcr.io/goodnewsring/goodnewsring-backend:latest

# 运行容器（需要配置MySQL连接）
docker run -d \
  --name goodnewsring-app \
  -p 58306:58306 \
  -v $(pwd)/data:/app/data \
  -v $(pwd)/logs:/app/logs \
  -e TZ=Asia/Shanghai \
  -e DB_HOST=your-mysql-host \
  -e DB_PORT=3306 \
  -e DB_USER=goodnewsring \
  -e DB_PASSWORD=your_password \
  -e DB_NAME=goodnewsring \
  -e JWT_SECRET=your-jwt-secret-key \
  -e GITHUB_CLIENT_ID=your-github-client-id \
  -e GITHUB_CLIENT_SECRET=your-github-client-secret \
  --restart unless-stopped \
  ghcr.io/goodnewsring/goodnewsring-backend:latest
```

## 配置说明

### 端口
- **58306**: 应用主端口

### 环境变量

#### 必需的环境变量
- `DB_HOST`: MySQL服务器地址
- `DB_PORT`: MySQL端口（默认3306）
- `DB_USER`: MySQL用户名
- `DB_PASSWORD`: MySQL密码
- `DB_NAME`: 数据库名称

#### 可选的环境变量
- `TZ`: 时区设置，默认为 Asia/Shanghai
- `JWT_SECRET`: JWT密钥（生产环境必须设置）
- `GITHUB_CLIENT_ID`: GitHub OAuth客户端ID
- `GITHUB_CLIENT_SECRET`: GitHub OAuth客户端密钥
- `SERVER_PORT`: 服务端口（默认58306）
- `CORS_ORIGIN`: CORS允许的源（默认http://localhost:58307）

## 🔐 生产环境安全配置示例

```bash
# 生产环境部署示例
docker run -d \
  --name goodnewsring-app \
  -p 58306:58306 \
  -v /app/data:/app/data \
  -v /app/logs:/app/logs \
  -e TZ=Asia/Shanghai \
  -e DB_HOST=your-mysql-server.com \
  -e DB_PORT=3306 \
  -e DB_USER=goodnewsring_prod \
  -e DB_PASSWORD="$(cat /secure/mysql_password.txt)" \
  -e DB_NAME=goodnewsring_prod \
  -e JWT_SECRET="$(openssl rand -base64 32)" \
  -e GITHUB_CLIENT_ID=your_production_client_id \
  -e GITHUB_CLIENT_SECRET="$(cat /secure/github_secret.txt)" \
  -e CORS_ORIGIN=https://yourdomain.com \
  --restart unless-stopped \
  ghcr.io/goodnewsring/goodnewsring-backend:latest
```

### 安全建议

1. **密码管理**: 使用密码管理工具或密钥管理服务
2. **JWT密钥**: 使用强随机密钥，定期轮换
3. **数据库安全**: 使用专用数据库用户，限制权限
4. **网络安全**: 配置防火墙，限制数据库访问
5. **HTTPS**: 生产环境必须使用HTTPS
6. **监控**: 配置日志监控和告警

### 数据卷
- `/app/data`: 应用数据目录
- `/app/logs`: 日志目录

## 健康检查

容器包含内置的健康检查，会定期检查应用状态：
- 检查间隔: 30秒
- 超时时间: 10秒
- 重试次数: 3次
- 启动等待: 40秒

## 访问应用

部署成功后，可以通过以下地址访问应用：
- http://localhost:58306

## 故障排除

### 查看容器状态
```bash
docker ps
```

### 查看容器日志
```bash
docker logs goodnewsring-app
```

### 进入容器调试
```bash
docker exec -it goodnewsring-app sh
```

## 镜像构建信息

- **基础镜像**: alpine:latest
- **Go版本**: 1.23
- **Node.js版本**: 18
- **架构**: 多阶段构建，包含前端和后端
- **用户**: 非root用户运行 (appuser:1001)

## 更新镜像

```bash
# 停止当前容器
docker-compose down

# 拉取最新镜像
docker-compose pull

# 重新启动
docker-compose up -d
```

## 安全说明

- 容器以非root用户运行
- 使用最小化的Alpine Linux基础镜像
- 包含安全头设置
- 支持HTTPS配置
