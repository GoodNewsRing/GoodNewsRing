# 构建阶段
FROM golang:1.21-alpine AS builder

# 安装构建依赖
RUN apk add --no-cache git

# 设置工作目录
WORKDIR /app

# 复制 go mod 文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gnr-security-scanner cmd/scanner/main.go

# 运行阶段
FROM alpine:latest

# 安装运行时依赖
RUN apk --no-cache add ca-certificates

# 安装 nuclei (可选)
RUN apk add --no-cache curl && \
    curl -sL https://github.com/projectdiscovery/nuclei/releases/download/v3.1.0/nuclei_3.1.0_linux_amd64.zip -o nuclei.zip && \
    unzip nuclei.zip -d /usr/local/bin && \
    rm nuclei.zip && \
    apk del curl

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/gnr-security-scanner .

# 创建报告目录
RUN mkdir -p reports

# 设置入口点
ENTRYPOINT ["./gnr-security-scanner"]
CMD ["-help"]
