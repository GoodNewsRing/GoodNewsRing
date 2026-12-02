# SSL证书配置说明

## 概述

本项目已配置CloudFlare Origin SSL证书，支持HTTPS访问域名 `goodnewsring.online`。

## 文件结构

```
├── ssl/
│   ├── cloudflare.pem      # SSL证书文件
│   └── cloudflare.key      # SSL私钥文件
├── temp_goodnewsring.conf  # Nginx配置文件
└── deploy.sh               # 部署脚本（已更新支持SSL）
```

## 证书信息

- **证书类型**: CloudFlare Origin SSL证书
- **支持域名**: 
  - `goodnewsring.online`
  - `*.goodnewsring.online`
- **有效期**: 2025-08-16 至 2040-08-12
- **证书路径**: `/etc/nginx/ssl/cloudflare.pem`
- **私钥路径**: `/etc/nginx/ssl/cloudflare.key`

## 部署说明

### 自动部署

运行部署脚本即可自动配置SSL：

```bash
./deploy.sh
```

部署脚本会自动执行以下操作：

1. **构建和推送Docker镜像**
2. **部署SSL证书**
   - 创建 `/etc/nginx/ssl/` 目录
   - 上传证书文件到服务器
   - 设置正确的文件权限 (644 for .pem, 600 for .key)
3. **配置Nginx**
   - 安装Nginx（如果未安装）
   - 部署Nginx配置文件
   - 启用HTTPS站点
   - 配置HTTP到HTTPS的重定向
4. **部署应用容器**
5. **健康检查**

### 访问地址

部署完成后，可通过以下地址访问：

- **HTTPS**: https://goodnewsring.online （推荐）
- **HTTP**: http://goodnewsring.online （自动重定向到HTTPS）
- **直接访问**: http://服务器IP:58306

## Nginx配置特性

- **HTTP到HTTPS重定向**: 所有HTTP请求自动重定向到HTTPS
- **安全头设置**: 包含HSTS、X-Frame-Options等安全头
- **WebSocket支持**: 支持WebSocket连接
- **静态文件缓存**: 优化静态资源加载
- **反向代理**: 将请求代理到后端应用（端口58306）

## 故障排除

### 检查SSL证书状态

```bash
# 在服务器上检查证书文件
ssh root@服务器IP "ls -la /etc/nginx/ssl/"

# 检查证书有效期
ssh root@服务器IP "openssl x509 -in /etc/nginx/ssl/cloudflare.pem -text -noout | grep -A2 Validity"
```

### 检查Nginx状态

```bash
# 检查Nginx配置
ssh root@服务器IP "nginx -t"

# 检查Nginx服务状态
ssh root@服务器IP "systemctl status nginx"

# 查看Nginx错误日志
ssh root@服务器IP "tail -f /var/log/nginx/goodnewsring_error.log"
```

### 检查应用状态

```bash
# 检查Docker容器状态
ssh root@服务器IP "docker ps | grep goodnewsring"

# 查看应用日志
ssh root@服务器IP "docker logs goodnewsring-app"
```

## 安全注意事项

1. **私钥保护**: SSL私钥文件权限设置为600，仅root用户可读
2. **证书更新**: CloudFlare Origin证书有效期至2040年，无需频繁更新
3. **HSTS**: 启用了HTTP严格传输安全，强制使用HTTPS
4. **安全头**: 配置了多种安全头防止XSS、点击劫持等攻击

## 更新证书

如需更新SSL证书：

1. 替换 `ssl/cloudflare.pem` 和 `ssl/cloudflare.key` 文件
2. 重新运行部署脚本：`./deploy.sh`

或手动更新：

```bash
# 上传新证书
scp ssl/cloudflare.pem root@服务器IP:/etc/nginx/ssl/
scp ssl/cloudflare.key root@服务器IP:/etc/nginx/ssl/

# 重新加载Nginx配置
ssh root@服务器IP "nginx -t && systemctl reload nginx"
```
