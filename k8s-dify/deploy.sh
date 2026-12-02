#!/bin/bash

set -e

echo "=========================================="
echo "Dify Kubernetes Deployment Script"
echo "=========================================="
echo ""

# 1. Create namespace
echo "Step 1: Creating namespace..."
kubectl apply -f namespace.yaml

# 2. Install cert-manager if not installed
echo ""
echo "Step 2: Checking cert-manager..."
if ! kubectl get namespace cert-manager &> /dev/null; then
    echo "Installing cert-manager..."
    kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.2/cert-manager.yaml
    echo "Waiting for cert-manager to be ready..."
    kubectl wait --for=condition=ready pod -l app.kubernetes.io/instance=cert-manager -n cert-manager --timeout=300s
else
    echo "cert-manager already installed"
fi

# 3. Create ClusterIssuer
echo ""
echo "Step 3: Creating ClusterIssuer..."
kubectl apply -f cert-issuer.yaml

# 4. Create ConfigMap and Secret
echo ""
echo "Step 4: Creating ConfigMap and Secret..."
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

# 5. Deploy PostgreSQL
echo ""
echo "Step 5: Deploying PostgreSQL..."
kubectl apply -f postgres.yaml
echo "Waiting for PostgreSQL to be ready..."
kubectl wait --for=condition=ready pod -l app=dify-postgres -n dify --timeout=300s

# 6. Deploy Redis
echo ""
echo "Step 6: Deploying Redis..."
kubectl apply -f redis.yaml
echo "Waiting for Redis to be ready..."
kubectl wait --for=condition=ready pod -l app=dify-redis -n dify --timeout=300s

# 7. Deploy API
echo ""
echo "Step 7: Deploying Dify API..."
kubectl apply -f api.yaml

# 8. Deploy Worker
echo ""
echo "Step 8: Deploying Dify Worker..."
kubectl apply -f worker.yaml

# 9. Deploy Web
echo ""
echo "Step 9: Deploying Dify Web..."
kubectl apply -f web.yaml

# 10. Deploy Ingress
echo ""
echo "Step 10: Deploying Ingress..."
kubectl apply -f ingress.yaml

echo ""
echo "=========================================="
echo "Deployment Complete!"
echo "=========================================="
echo ""
echo "Checking status..."
kubectl get pods -n dify
echo ""
echo "Checking ingress..."
kubectl get ingress -n dify
echo ""
echo "To check certificate status:"
echo "  kubectl get certificate -n dify"
echo ""
echo "To view logs:"
echo "  kubectl logs -f -l app=dify-api -n dify"
echo "  kubectl logs -f -l app=dify-worker -n dify"
echo "  kubectl logs -f -l app=dify-web -n dify"
echo ""
echo "Access URL: https://dify.zhaixingren.cn"
echo ""
