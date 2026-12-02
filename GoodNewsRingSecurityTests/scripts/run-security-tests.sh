#!/bin/bash

set -e

# GoodNewsRing Security Tests Runner
# 一键执行安全测试

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
REPORTS_DIR="$PROJECT_DIR/reports"

# 默认配置
TARGET_URL="${TARGET_URL:-http://localhost:58306}"
OUTPUT_DIR="${OUTPUT_DIR:-$REPORTS_DIR}"
THREADS="${THREADS:-10}"
TIMEOUT="${TIMEOUT:-30}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 打印 Banner
print_banner() {
    echo ""
    echo "╔══════════════════════════════════════════════════════════╗"
    echo "║          GoodNewsRing Security Tests Runner              ║"
    echo "╚══════════════════════════════════════════════════════════╝"
    echo ""
}

# 检查依赖
check_dependencies() {
    print_info "检查依赖..."

    # 检查 Go
    if ! command -v go &> /dev/null; then
        print_error "Go 未安装，请先安装 Go 1.21+"
        exit 1
    fi

    # 检查 jq（用于解析 JSON）
    if ! command -v jq &> /dev/null; then
        print_warning "jq 未安装，JSON 解析功能将受限"
    fi

    print_success "依赖检查完成"
}

# 编译扫描器
build_scanner() {
    print_info "编译安全扫描器..."

    cd "$PROJECT_DIR"

    if [ ! -f "go.mod" ]; then
        print_info "初始化 Go 模块..."
        go mod init github.com/GoodNewsRing/GoodNewsRingSecurityTests 2>/dev/null || true
    fi

    go mod tidy
    go build -o gnr-security-scanner cmd/scanner/main.go

    if [ ! -f "$PROJECT_DIR/gnr-security-scanner" ]; then
        print_error "编译失败"
        exit 1
    fi

    print_success "扫描器编译完成"
}

# 创建输出目录
setup_output_dir() {
    print_info "设置输出目录: $OUTPUT_DIR"
    mkdir -p "$OUTPUT_DIR"
}

# 运行扫描
run_scan() {
    local scan_type=$1
    local extra_args=$2

    print_info "运行 $scan_type 扫描..."

    cd "$PROJECT_DIR"

    ./gnr-security-scanner \
        -target "$TARGET_URL" \
        -output "$OUTPUT_DIR" \
        -threads "$THREADS" \
        -timeout "$TIMEOUT" \
        $extra_args

    if [ $? -eq 0 ]; then
        print_success "$scan_type 扫描完成"
    else
        print_warning "$scan_type 扫描可能遇到问题，但继续执行"
    fi
}

# 分析结果
analyze_results() {
    print_info "分析扫描结果..."

    local report_file="$OUTPUT_DIR/security-report.json"

    if [ ! -f "$report_file" ]; then
        print_warning "未找到报告文件: $report_file"
        return
    fi

    if command -v jq &> /dev/null; then
        local total_vulns=$(jq '.vulnerabilities | length' "$report_file")
        local critical=$(jq '[.vulnerabilities[] | select(.severity == "CRITICAL")] | length' "$report_file")
        local high=$(jq '[.vulnerabilities[] | select(.severity == "HIGH")] | length' "$report_file")
        local medium=$(jq '[.vulnerabilities[] | select(.severity == "MEDIUM")] | length' "$report_file")

        echo ""
        echo "════════════════════════════════════════════════════════════"
        echo "                    扫描结果摘要"
        echo "════════════════════════════════════════════════════════════"
        echo "  目标: $TARGET_URL"
        echo "  总漏洞数: $total_vulns"
        echo "  严重: $critical | 高危: $high | 中危: $medium"
        echo "════════════════════════════════════════════════════════════"
        echo ""

        if [ "$critical" -gt 0 ] || [ "$high" -gt 0 ]; then
            print_error "发现严重或高危漏洞，请立即修复！"
            return 1
        elif [ "$medium" -gt 0 ]; then
            print_warning "发现中危漏洞，建议尽快修复"
        else
            print_success "未发现高危漏洞"
        fi
    else
        print_info "报告已生成: $report_file"
    fi
}

# 显示报告
show_reports() {
    echo ""
    print_info "生成的报告文件:"
    ls -lh "$OUTPUT_DIR"/security-report.* 2>/dev/null || true
    echo ""
    print_info "查看 HTML 报告:"
    echo "  open $OUTPUT_DIR/security-report.html"
}

# 主函数
main() {
    print_banner

    # 解析命令行参数
    SCAN_TYPE="all"

    while [[ $# -gt 0 ]]; do
        case $1 in
            --target)
                TARGET_URL="$2"
                shift 2
                ;;
            --output)
                OUTPUT_DIR="$2"
                shift 2
                ;;
            --threads)
                THREADS="$2"
                shift 2
                ;;
            --timeout)
                TIMEOUT="$2"
                shift 2
                ;;
            --sql-only)
                SCAN_TYPE="sql"
                shift
                ;;
            --xss-only)
                SCAN_TYPE="xss"
                shift
                ;;
            --authz-only)
                SCAN_TYPE="authz"
                shift
                ;;
            --api-only)
                SCAN_TYPE="api"
                shift
                ;;
            --help)
                echo "用法: $0 [选项]"
                echo ""
                echo "选项:"
                echo "  --target <url>      目标 URL (默认: http://localhost:58306)"
                echo "  --output <dir>      输出目录 (默认: reports/)"
                echo "  --threads <num>     线程数 (默认: 10)"
                echo "  --timeout <sec>     超时时间 (默认: 30)"
                echo "  --sql-only          仅运行 SQL 注入扫描"
                echo "  --xss-only          仅运行 XSS 扫描"
                echo "  --authz-only        仅运行越权扫描"
                echo "  --api-only          仅运行 API 安全扫描"
                echo "  --help              显示此帮助"
                exit 0
                ;;
            *)
                print_error "未知选项: $1"
                exit 1
                ;;
        esac
    done

    print_info "目标: $TARGET_URL"
    print_info "输出: $OUTPUT_DIR"

    # 执行步骤
    check_dependencies
    build_scanner
    setup_output_dir

    # 根据扫描类型执行
    case $SCAN_TYPE in
        sql)
            run_scan "SQL 注入" "-sql"
            ;;
        xss)
            run_scan "XSS" "-xss"
            ;;
        authz)
            run_scan "越权访问" "-authz"
            ;;
        api)
            run_scan "API 安全" "-api"
            ;;
        all)
            run_scan "完整" "-all"
            ;;
    esac

    # 分析结果
    analyze_results

    # 显示报告
    show_reports
}

# 运行主函数
main "$@"
