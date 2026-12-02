# Dify Kubernetes 部署指南

## 📋 前提条件

- Kubernetes 集群 (已确认: k3s v1.33.6)
- kubectl 配置正确
- Traefik Ingress Controller (已安装)
- 域名: dify.zhaixingren.cn 已解析到集群IP

## 🚀 快速部署

### 方式一: 使用部署脚本 (推荐)

```bash
cd k8s-dify
chmod +x deploy.sh
./deploy.sh
```

### 方式二: 手动部署

```bash
# 1. 创建命名空间
kubectl apply -f namespace.yaml

# 2. 安装 cert-manager (如果未安装)
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.2/cert-manager.yaml
kubectl wait --for=condition=ready pod -l app.kubernetes.io/instance=cert-manager -n cert-manager --timeout=300s

# 3. 创建证书颁发者
kubectl apply -f cert-issuer.yaml

# 4. 创建配置
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

# 5. 部署数据库和缓存
kubectl apply -f postgres.yaml
kubectl apply -f redis.yaml

# 等待数据库就绪
kubectl wait --for=condition=ready pod -l app=dify-postgres -n dify --timeout=300s
kubectl wait --for=condition=ready pod -l app=dify-redis -n dify --timeout=300s

# 6. 部署应用
kubectl apply -f api.yaml
kubectl apply -f worker.yaml
kubectl apply -f web.yaml

# 7. 创建 Ingress
kubectl apply -f ingress.yaml
```

## 📊 检查部署状态

```bash
# 查看所有 Pod 状态
kubectl get pods -n dify

# 查看服务
kubectl get svc -n dify

# 查看 Ingress
kubectl get ingress -n dify

# 查看证书状态
kubectl get certificate -n dify

# 查看证书详情
kubectl describe certificate dify-tls-cert -n dify
```

## 📝 查看日志

```bash
# API 日志
kubectl logs -f -l app=dify-api -n dify

# Worker 日志
kubectl logs -f -l app=dify-worker -n dify

# Web 日志
kubectl logs -f -l app=dify-web -n dify

# PostgreSQL 日志
kubectl logs -f -l app=dify-postgres -n dify

# Redis 日志
kubectl logs -f -l app=dify-redis -n dify
```

## 🔧 数据迁移

### 从旧部署迁移数据

如果需要从 `/opt/dify` 的旧部署迁移数据:

```bash
# 1. 备份旧数据
ssh root@192.168.3.42 "cd /opt/dify && tar -czf /tmp/dify-backup.tar.gz volumes/"

# 2. 等待 PostgreSQL Pod 就绪
kubectl wait --for=condition=ready pod -l app=dify-postgres -n dify --timeout=300s

# 3. 获取 Pod 名称
POSTGRES_POD=$(kubectl get pod -n dify -l app=dify-postgres -o jsonpath="{.items[0].metadata.name}")

# 4. 复制备份到 Pod
kubectl cp /tmp/dify-backup.tar.gz dify/$POSTGRES_POD:/tmp/

# 5. 在 Pod 中恢复数据
kubectl exec -n dify $POSTGRES_POD -- bash -c "cd /tmp && tar -xzf dify-backup.tar.gz && pg_restore ..."
```

或者使用 pg_dump 进行逻辑备份:

```bash
# 1. 从旧数据库导出
ssh root@192.168.3.42 "docker exec dify-db pg_dump -U postgres dify > /tmp/dify-dump.sql"

# 2. 复制到本地
scp root@192.168.3.42:/tmp/dify-dump.sql /tmp/

# 3. 导入到新数据库
POSTGRES_POD=$(kubectl get pod -n dify -l app=dify-postgres -o jsonpath="{.items[0].metadata.name}")
kubectl cp /tmp/dify-dump.sql dify/$POSTGRES_POD:/tmp/
kubectl exec -n dify $POSTGRES_POD -- psql -U postgres -d dify -f /tmp/dify-dump.sql
```

## 🔒 SSL 证书

部署使用 Let's Encrypt 自动获取 SSL 证书。证书会在以下情况下自动颁发:

1. cert-manager 正确安装
2. ClusterIssuer 创建成功
3. DNS 记录正确指向集群 IP
4. 80 端口可以访问（用于 HTTP-01 验证）

证书颁发可能需要几分钟时间。检查进度:

```bash
# 查看证书请求
kubectl get certificaterequest -n dify

# 查看挑战状态
kubectl get challenge -n dify

# 查看 cert-manager 日志
kubectl logs -n cert-manager -l app=cert-manager
```

## 🎯 访问应用

部署完成后，通过以下 URL 访问:

- **主页**: https://dify.zhaixingren.cn
- **API**: https://dify.zhaixingren.cn/api
- **控制台**: https://dify.zhaixingren.cn/console

## ⚙️ 配置调整

### 修改副本数

```bash
# API
kubectl scale deployment dify-api -n dify --replicas=3

# Worker
kubectl scale deployment dify-worker -n dify --replicas=3

# Web
kubectl scale deployment dify-web -n dify --replicas=3
```

### 修改资源限制

编辑对应的 YAML 文件中的 `resources` 部分，然后重新应用:

```bash
kubectl apply -f api.yaml
```

### 更新配置

```bash
# 修改 configmap.yaml 或 secret.yaml
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

# 重启 Pods 以应用新配置
kubectl rollout restart deployment dify-api -n dify
kubectl rollout restart deployment dify-worker -n dify
kubectl rollout restart deployment dify-web -n dify
```

## 🗑️ 卸载

```bash
# 删除所有资源
kubectl delete namespace dify

# 删除 ClusterIssuer (如果不再需要)
kubectl delete clusterissuer letsencrypt-prod

# 卸载 cert-manager (如果不再需要)
kubectl delete -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.2/cert-manager.yaml
```

## 🐛 故障排查

### Pod 一直处于 Pending 状态

```bash
kubectl describe pod <pod-name> -n dify
```

可能原因:
- 资源不足
- PVC 挂载问题
- 节点选择器问题

### Pod 启动失败

```bash
kubectl logs <pod-name> -n dify
kubectl describe pod <pod-name> -n dify
```

### 证书未颁发

```bash
kubectl describe certificate dify-tls-cert -n dify
kubectl get certificaterequest -n dify
kubectl describe challenge -n dify
```

常见问题:
- DNS 未正确解析
- 80 端口无法访问
- cert-manager 未正确安装

### 无法访问服务

```bash
# 检查 Ingress
kubectl get ingress -n dify
kubectl describe ingress dify-ingress -n dify

# 检查服务
kubectl get svc -n dify

# 检查 Pod
kubectl get pods -n dify
```

## 📚 架构说明

```
                    Internet
                       |
                       v
                  [Traefik Ingress]
                       |
           +-----------+-----------+
           |                       |
           v                       v
    [dify-web:3000]         [dify-api:5001]
           |                       |
           |          +------------+------------+
           |          |                         |
           |          v                         v
           |   [dify-worker]              [dify-worker]
           |          |                         |
           +----------+------------+------------+
                      |            |
              +-------+            +--------+
              |                             |
              v                             v
       [PostgreSQL:5432]              [Redis:6379]
              |                             |
              v                             v
         [PVC 10Gi]                    [PVC 5Gi]
```

## 📝 注意事项

1. **邮箱配置**: 请修改 `cert-issuer.yaml` 中的邮箱地址
2. **密码安全**: 生产环境请修改 `secret.yaml` 中的默认密码
3. **资源配置**: 根据实际负载调整各组件的资源限制
4. **数据持久化**: PVC 使用默认 StorageClass，确保集群有可用的存储
5. **备份**: 定期备份 PostgreSQL 数据
6. **监控**: 建议添加 Prometheus 监控和告警

## 🔗 相关链接

- [Dify 官方文档](https://docs.dify.ai/)
- [Kubernetes 文档](https://kubernetes.io/docs/)
- [cert-manager 文档](https://cert-manager.io/docs/)
- [Traefik 文档](https://doc.traefik.io/traefik/)
