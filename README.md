# 捷音坊 (GoodNewsRing)

一个现代化的产品增长指标管理平台，支持团队协作、实时监控和音频提醒功能。

## 项目概述

捷音坊是一个专为产品团队设计的增长指标管理平台，帮助团队跟踪产品增长指标，并在指标增长时播放音频提醒，让团队能够及时庆祝每一个小胜利。

### 核心功能

- 🔐 **GitHub OAuth登录** - 使用GitHub账号快速登录
- 📊 **产品增长指标管理** - 创建和管理产品指标
- 👥 **团队协作** - 支持多成员协作管理产品
- 📈 **实时数据监控** - 实时跟踪指标变化
- 🔊 **音频提醒** - 指标增长时播放自定义音频
- 🔗 **GitHub集成** - 自动同步GitHub仓库数据
- 🔌 **API接口** - 提供完整的RESTful API
- 📱 **响应式设计** - 支持多设备访问

## 技术架构

### 后端 (GoodNewsRingApiServer)
- **语言**: Golang
- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **认证**: JWT
- **端口**: 58306

### 前端 (GoodNewsRingWebPage)
- **框架**: React 18 + TypeScript
- **UI库**: Ant Design 5
- **路由**: React Router 6
- **构建工具**: Vite
- **端口**: 58307

### 靶场服务

#### PullGoat (HTTP拉取指标数据提供器)
- **语言**: Golang
- **功能**: 提供HTTP接口供外部系统拉取指标数据
- **端口**: 服务默认监听 `62571`（容器/部署脚本映射到宿主 `58308`）
- **域名**: https://pullgoat.goodnewsring.online
- **API端点**:
  - `GET /api/metrics/{id}` - 获取指定指标数据
  - `GET /api/metrics` - 获取所有指标列表
  - `GET /api/health` - 健康检查

#### PushGoat (HTTP推送指标模拟器)
- **语言**: Golang
- **功能**: 模拟向外部系统推送指标数据
- **端口**: 服务默认监听 `62570`（容器/部署脚本映射到宿主 `58309`）
- **域名**: https://pushgoat.goodnewsring.online
- **API端点**:
  - `GET /api/health` - 健康检查
  - 支持配置多个指标进行定时推送

## 项目目录结构

```
GoodNewsRing/
├── GoodNewsRingApiServer/     # 后端API服务
├── GoodNewsRingWebPage/        # 前端Web应用
├── GoodNewsRingHttpPullGoat/   # HTTP拉取靶机服务
├── GoodNewsRingHttpPushGoat/   # HTTP推送靶机服务
├── GoodNewsRingWebsite/        # 官网（React + TS + AntD + Redux Toolkit）
├── docs/                       # 项目文档
│   ├── DOCKER_DEPLOYMENT.md    # Docker部署文档
│   ├── GITHUB_OAUTH_REDIRECT_URI.md # GitHub登录redirect_uri修改教程（现行，以此为准）
│   ├── GITHUB_OAUTH_SETUP.md   # GitHub OAuth配置文档（旧）
│   ├── OAUTH_CORRECT_SETUP.md  # OAuth正确配置指南（旧）
│   ├── OAUTH_MULTI_ENV.md      # 多环境OAuth配置（旧）
│   ├── QUICK_FIX_OAUTH.md      # OAuth快速修复指南（旧）
│   ├── SSL_SETUP.md            # SSL配置文档
│   └── TEST_REPORT.md          # 测试报告
├── scripts/                    # 工具脚本
│   ├── apply_db_fix.sh         # 数据库修复脚本
│   ├── create_real_events.sh   # 创建真实事件数据
│   ├── create_sample_products.sh # 创建示例产品
│   ├── fix_hardcoded_urls.sh   # 修复硬编码URL
│   ├── fix_oauth.sh            # 修复OAuth配置
│   ├── sync_db_structure.sh    # 同步数据库结构
│   ├── sync_github_data.sh     # 同步GitHub数据
│   ├── test_app.sh             # 应用测试脚本
│   └── *.sql                   # SQL脚本文件
├── config/                     # 配置文件
│   └── nginx-goodnewsring.conf # Nginx配置
├── start.sh                    # 启动脚本
├── stop.sh                     # 停止脚本
├── deploy.sh                   # 部署脚本
├── README.md                   # 项目说明
└── LICENSE                     # 许可证
```

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 16+
- MySQL 8.0+
- Git

### 1. 克隆项目

```bash
git clone https://github.com/GoodNewsRing/GoodNewsRing.git
cd GoodNewsRing

# 初始化子模块（必需）
git submodule update --init --recursive
```

### 2. 配置环境变量

```bash
# 配置后端环境变量
cp GoodNewsRingApiServer/.env.example GoodNewsRingApiServer/.env
# 编辑 GoodNewsRingApiServer/.env 文件，配置数据库和GitHub OAuth

# 配置前端环境变量
cp GoodNewsRingWebPage/.env.example GoodNewsRingWebPage/.env
# 编辑 GoodNewsRingWebPage/.env 文件，配置GitHub OAuth
```

如果后端目录下不存在 `GoodNewsRingApiServer/.env`，服务会进入首次启动引导模式：

1. 启动服务后访问 `http://localhost:58307/setup`
2. 填写数据库/JWT/OAuth 配置并保存
3. 系统自动重启后端并跳转登录页（建议使用 PM2 启动）

### 3. 一键启动服务

```bash
# 一键启动前端和后端
./start.sh

# 停止所有服务
./stop.sh
```

### 3. 启动前端服务

```bash
cd GoodNewsRingWebPage

# 安装依赖
npm install

# 配置环境变量
echo "VITE_API_BASE_URL=http://localhost:58306" > .env
echo "VITE_GITHUB_CLIENT_ID=your-github-client-id" >> .env

# 使用 PM2 启动前端（推荐，避免会话退出导致服务中断）
PM2_HOME=../.pm2 pm2 start npm --name gnr-frontend -- run dev -- --host 0.0.0.0 --port 58307

# 查看状态
PM2_HOME=../.pm2 pm2 ls
```

### 4. 访问应用

- 前端: http://localhost:58307
- 后端API: http://localhost:58306
- PullGoat靶场: http://localhost:58308 (线上: https://pullgoat.goodnewsring.online)
- PushGoat靶场: http://localhost:58309 (线上: https://pushgoat.goodnewsring.online)

## 官网

`GoodNewsRingWebsite/` 是对外的产品介绍站点（React 18 + TypeScript + Ant Design 5 +
Redux Toolkit），用可交互的指标演示讲清「指标一动、锣鼓就响」这件事。

```bash
cd GoodNewsRingWebsite
npm install
npm run dev      # http://localhost:58310
npm run build    # 纯静态产物，交给任意静态托管
npm run lint     # eslint，max-warnings 0
```

## Docker 镜像与发布（GHCR）

镜像托管在 GitHub Container Registry（仓库公开，**包仍为 private**）：

| 组件 | 镜像 | 构建 workflow |
| --- | --- | --- |
| 前端 | `ghcr.io/goodnewsring/goodnewsring-frontend` | `GoodNewsRingWebPage/.github/workflows/ghcr.yml` |
| 后端 | `ghcr.io/goodnewsring/goodnewsring-backend` | `GoodNewsRingApiServer/.github/workflows/ghcr.yml` |
| PullGoat | `ghcr.io/goodnewsring/goodnewsring-pullgoat` | `GoodNewsRingHttpPullGoat/.github/workflows/ghcr.yml` |
| PushGoat | `ghcr.io/goodnewsring/goodnewsring-pushgoat` | `GoodNewsRingHttpPushGoat/.github/workflows/ghcr.yml` |

- 只有打 `v*` tag 才发布；`main` 与 PR 上只做不推送的校验构建。
- 每个包保留最近 **3** 个版本，更早的版本在发布时自动删除。
- 本机不再构建镜像（本机 gh token 推不了包）；`deploy.sh` 只负责让服务器从 GHCR 拉取并滚动重启。

发布：

```bash
cd GoodNewsRingApiServer
git tag v1.2.3 && git push origin v1.2.3
```

部署需要这三类环境变量（仓库里不存任何凭据）：

```bash
export GNR_SSH_SERVER='ssh -J root@jump-host root@app-host'
export GNR_SCP_SERVER='root@app-host'
export GNR_DB_PASSWORD=... GNR_JWT_SECRET=... GNR_GITHUB_CLIENT_SECRET=...
./deploy.sh
```

详细说明见 `docs/DOCKER_DEPLOYMENT.md`。

## 配置说明

### GitHub OAuth配置

1. 在GitHub上创建OAuth应用
2. 设置回调URL为: `http://localhost:58307/login`
3. 获取Client ID和Client Secret
4. 配置到环境变量中

### 数据库配置

确保MySQL服务运行，并创建数据库：

```sql
CREATE DATABASE goodnewsring CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### JWT认证配置

JWT配置位于 `GoodNewsRingApiServer/.env` 文件中：

```bash
# JWT配置
JWT_SECRET=your-secret-key-here-change-in-production
JWT_EXPIRE_HOURS=720  # JWT过期时间（小时），720小时=30天，用户可根据需要调整
```

**重要说明：**
- `JWT_EXPIRE_HOURS`: JWT token的过期时间，默认设置为720小时（30天）
- 系统支持自动token刷新，用户只要不退出登录，会话就会一直保持
- 生产环境请务必修改 `JWT_SECRET` 为强密码
- 用户可根据安全需求调整过期时间

## 项目结构

```
GoodNewsRing/
├── GoodNewsRingApiServer/     # 后端服务
│   ├── cmd/server/           # 服务器入口
│   ├── config/               # 配置管理
│   ├── internal/             # 内部包
│   │   ├── models/          # 数据模型
│   │   ├── handlers/        # 请求处理器
│   │   ├── services/        # 业务逻辑
│   │   ├── middleware/      # 中间件
│   │   └── database/        # 数据库连接
│   ├── pkg/                 # 公共包
│   │   ├── auth/           # 认证工具
│   │   └── github/         # GitHub集成
│   └── README.md
├── GoodNewsRingWebPage/       # 前端应用
│   ├── src/
│   │   ├── components/      # 组件
│   │   ├── pages/          # 页面
│   │   ├── services/       # API服务
│   │   ├── contexts/       # React上下文
│   │   └── types/          # 类型定义
│   └── README.md
├── GoodNewsRingHttpPullGoat/  # HTTP拉取指标数据提供器
│   ├── cmd/server/           # 服务器入口
│   ├── internal/             # 内部包
│   │   ├── handlers/        # 请求处理器
│   │   ├── models/          # 数据模型
│   │   └── services/        # 业务逻辑
│   └── README.md
├── GoodNewsRingHttpPushGoat/  # HTTP推送指标模拟器
│   ├── cmd/server/           # 服务器入口
│   ├── internal/             # 内部包
│   │   ├── handlers/        # 请求处理器
│   │   ├── models/          # 数据模型
│   │   └── services/        # 业务逻辑
│   └── README.md
├── deploy.sh                  # 部署脚本
├── start.sh                   # 启动脚本
├── stop.sh                    # 停止脚本
└── README.md
```

## API文档

### 认证相关

- `GET /api/auth/github/callback` - GitHub OAuth回调
- `POST /api/auth/refresh` - 刷新JWT Token
- `GET /api/user` - 获取当前用户信息
- `POST /api/user/renew-token` - 续期API Token

### 产品管理

- `POST /api/products` - 创建产品
- `GET /api/products` - 获取用户产品列表
- `GET /api/products/:id` - 获取产品详情
- `POST /api/products/:id/members` - 添加产品成员
- `DELETE /api/products/:id/members/:member_id` - 移除产品成员

### 指标管理

- `POST /api/products/:product_id/metrics` - 创建指标
- `GET /api/products/:product_id/metrics` - 获取产品指标列表
- `POST /api/metrics/:metric_id/report` - 上报指标数据
- `GET /api/metrics/:metric_id/history` - 获取指标历史数据

### API Token接口

- `POST /api-token/metrics/:metric_id/report` - 使用API Token上报指标

## 开发指南

### 后端开发

1. 遵循Go项目结构规范
2. 使用GORM进行数据库操作
3. 实现完整的错误处理
4. 添加适当的日志记录

### 前端开发

1. 使用TypeScript进行类型安全开发
2. 遵循React Hooks最佳实践
3. 使用Ant Design组件库
4. 实现响应式设计

### 数据库设计

主要数据表：
- `users` - 用户信息
- `products` - 产品信息
- `product_members` - 产品成员关系
- `metrics` - 指标定义
- `metric_reports` - 指标报告数据

## 部署

正式镜像走 GHCR，发布方式见上文「Docker 镜像与发布（GHCR）」。下面仅是本地手工构建镜像的调试方式。

### 本地手工构建 Docker 镜像

```bash
# 构建后端镜像
cd GoodNewsRingApiServer
docker build -t goodnewsring-api .

# 构建前端镜像
cd ../GoodNewsRingWebPage
docker build -t goodnewsring-web .
```

仓库里没有 `docker-compose.yml`。本地跑前后端用 `./start.sh`（PM2 拉起前端与后端），
靶场按各自 README 单独启动；服务器部署走上文 GHCR 一节的 `deploy.sh`。

### 生产环境配置

1. 配置HTTPS
2. 设置环境变量
3. 配置数据库连接池
4. 设置日志级别
5. 配置监控和告警

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交代码
4. 创建Pull Request

## 许可证

Apache License 2.0（见仓库根目录 `LICENSE`）

## 联系方式

- 项目地址: https://github.com/GoodNewsRing/GoodNewsRing
- 问题反馈: https://github.com/GoodNewsRing/GoodNewsRing/issues

---

让每一个产品增长都值得庆祝！🎉 
