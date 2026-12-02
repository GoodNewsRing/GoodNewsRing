.PHONY: all build test clean install run help
.PHONY: scan scan-sql scan-xss scan-authz scan-api scan-all
.PHONY: report deps fmt lint

# 配置
BINARY_NAME=gnr-security-scanner
BUILD_DIR=.
CMD_DIR=cmd/scanner
OUTPUT_DIR=reports

# Go 配置
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# 默认目标
all: deps build

# 构建
build:
	@echo "🔨 构建 $(BINARY_NAME)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/main.go
	@echo "✅ 构建完成"

# 清理
clean:
	@echo "🧹 清理构建文件..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf $(OUTPUT_DIR)/*
	@echo "✅ 清理完成"

# 安装依赖
deps:
	@echo "📦 安装依赖..."
	$(GOMOD) tidy
	@echo "✅ 依赖安装完成"

# 格式化代码
fmt:
	@echo "📝 格式化代码..."
	$(GOCMD) fmt ./...
	@echo "✅ 格式化完成"

# 运行测试
test:
	@echo "🧪 运行测试..."
	$(GOTEST) -v ./...
	@echo "✅ 测试完成"

# 运行完整扫描
run: build
	@echo "🔍 运行完整安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -all

# 扫描命令
scan: scan-all

scan-all: build
	@echo "🔍 运行完整安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -all -output $(OUTPUT_DIR)

scan-sql: build
	@echo "🔍 运行 SQL 注入扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -sql -output $(OUTPUT_DIR)

scan-xss: build
	@echo "🔍 运行 XSS 扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -xss -output $(OUTPUT_DIR)

scan-authz: build
	@echo "🔍 运行越权扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -authz -output $(OUTPUT_DIR)

scan-api: build
	@echo "🔍 运行 API 安全扫描..."
	./$(BINARY_NAME) -target http://localhost:58306 -api -output $(OUTPUT_DIR)

# 使用脚本运行
scan-script:
	@echo "🔍 使用脚本运行安全扫描..."
	./scripts/run-security-tests.sh

# 查看报告
report:
	@if [ -f $(OUTPUT_DIR)/security-report.html ]; then \
		echo "📊 打开报告..."; \
		open $(OUTPUT_DIR)/security-report.html || xdg-open $(OUTPUT_DIR)/security-report.html || echo "请手动打开: $(OUTPUT_DIR)/security-report.html"; \
	else \
		echo "❌ 报告不存在，请先运行扫描"; \
	fi

# 查看 JSON 报告
cat-report:
	@if [ -f $(OUTPUT_DIR)/security-report.json ]; then \
		cat $(OUTPUT_DIR)/security-report.json | jq '.'; \
	else \
		echo "❌ JSON 报告不存在"; \
	fi

# 安装到系统
install: build
	@echo "📥 安装到 /usr/local/bin..."
	cp $(BINARY_NAME) /usr/local/bin/
	@echo "✅ 安装完成"

# 卸载
uninstall:
	@echo "🗑️  卸载..."
	rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "✅ 卸载完成"

# 帮助
help:
	@echo "GoodNewsRing Security Tests - Makefile 帮助"
	@echo ""
	@echo "构建命令:"
	@echo "  make build       - 构建扫描器"
	@echo "  make deps        - 安装依赖"
	@echo "  make clean       - 清理构建文件"
	@echo "  make fmt         - 格式化代码"
	@echo ""
	@echo "扫描命令:"
	@echo "  make scan        - 运行完整扫描"
	@echo "  make scan-sql    - 仅运行 SQL 注入扫描"
	@echo "  make scan-xss    - 仅运行 XSS 扫描"
	@echo "  make scan-authz  - 仅运行越权扫描"
	@echo "  make scan-api    - 仅运行 API 安全扫描"
	@echo ""
	@echo "报告命令:"
	@echo "  make report      - 打开 HTML 报告"
	@echo "  make cat-report  - 查看 JSON 报告"
	@echo ""
	@echo "其他命令:"
	@echo "  make test        - 运行测试"
	@echo "  make install     - 安装到系统"
	@echo "  make uninstall   - 从系统卸载"
	@echo "  make help        - 显示此帮助"
