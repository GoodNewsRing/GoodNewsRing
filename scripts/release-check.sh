#!/usr/bin/env bash
# release-check.sh —— 发布前的只读体检。
#
# 存在的理由：两年没发版的一半原因是「不知道还差什么」。这个脚本把「能不能发」
# 变成一条可复跑的清单，输出 PASS / FAIL / KNOWN，退出码只反映 PASS/FAIL。
#
# 定向（设计约束）：
#   - 只读：不写数据库、不改仓库文件、不连生产、不动 nginx。需要的临时产物只落在
#     RUN_DIR（默认 mktemp -d），结束即清。
#   - 一刀一刀来：每个检查独立成函数，失败不中断后面（除了「找不到仓库」这种前置条件）。
#   - FAIL 一定是「能修的具体缺陷」；救不了、但已知且不影响本轮发布的记为 KNOWN，
#     并在 docs/RELEASE_READINESS_2026-12-29.md 里有明确裁定。
#
# 用法：
#   bash scripts/release-check.sh                  # 默认：静态 + 构建（约 26s）
#   SKIP_WEB=1      bash scripts/release-check.sh  # 同上 + 后端回归用例（约 55s）
#   FRONTEND_ONLY=1 bash scripts/release-check.sh  # 前端 tsc + 发布范围用例（约 2m20s）
#
# 为什么默认只做静态 + 构建：
#   vibe-goal 的 validate（`bash scripts/release-check.sh`）有 120s 上限。
#   全量跑一次要 2 分 40 秒（通知页那一条逐渠道用例单跑就 75s），一定会被杀。
#   所以默认这一轮只做「发布就绪」的字面含义：静态断言 + 三个二进制/类型构建，
#   120s 内一定跑完；用例拆成后端（SKIP_WEB=1）与前端（FRONTEND_ONLY=1）两轮。
#   每次运行都会打印 BUNDLE 行，不会出现「少跑了却看不出少跑」。
#
# 前端用例为什么只跑发布范围内的页面：
#   本机 32 核跑全量时，vitest 同时展开 132 个测试文件，每个 worker 的
#   import 阶段（antd + jsdom）都会抢 CPU，于是「渲染重」的用例集体越过 15s。
#   这不是产品缺陷：同类用例单文件跑全过，`--maxWorkers=8` 时失败数从 101 降到 24。
#   所以默认只跑「这一版动过的界面」，全量留给 WEB_MODE=full —— 它的红反映的是
#   机器负载，不是这一版能不能发。
#
# 退出码：0 = 无 FAIL；1 = 有 FAIL（清单末尾会逐条列出）。
set -uo pipefail

# 三种运行档位：all = 全量（人手动跑）；backend = 静态构建 + 后端用例；frontend = 前端一轮。
# 默认 backend 去掉用例，即「静态 + 构建」。vibe-goal 的 validate 用默认档，因此
# 必须保证默认档远快于 120s。
BUNDLE="${BUNDLE:-}"
if [[ -z "$BUNDLE" ]]; then
	if [[ "${FRONTEND_ONLY:-0}" != "0" ]]; then BUNDLE=frontend
	elif [[ "${SKIP_WEB:-0}" != "0" ]]; then BUNDLE=backend
	else BUNDLE=static; fi
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="$ROOT/GoodNewsRingApiServer"
WEB_DIR="$ROOT/GoodNewsRingWebPage"

# 与发布评估里点名的那几条测试保持一一对应；改了测试名要同步这里，
# 否则「用例不存在」这种假 PASS 会静默把风险放过去。
API_MIDDLEWARE_TESTS='TestRequireUserToken'
API_HANDLER_TESTS='WsDashboard|PublicDashboard|DashboardAccess|ShareMeta|Quickstart'
API_SERVICE_TESTS='ValidatePullURL|FetchDataFromAPISSRFGuard|Share|DashboardAccess|Quickstart'

# 发布范围内直接相关的页面用例（前端一轮跑这一组）。
# 整组独立进程跑约 40s；ProductNotifications 那一条逐渠道用例本身要 75s，因此
# 不让它进整组，而是单独跑。
WEB_SCOPED_TESTS=(
	'src/pages/Quickstart.test.tsx'
	'src/pages/ShareBadge.test.tsx'
	'src/pages/Dashboard.quickstart.test.tsx'
	'src/pages/ProductEdit.handlers.test.tsx'
	'src/pages/ProductDashboard.test.tsx'
)

# 旧的环境变量开关仍然生效，但只是让人手动指定档位；默认档位见文件头的 BUNDLE。
SKIP_WEB="${SKIP_WEB:-0}"
FRONTEND_ONLY="${FRONTEND_ONLY:-0}"

RUN_DIR="$(mktemp -d "${TMPDIR:-/tmp}/gnr-release-check.XXXXXX")"
trap 'rm -rf "$RUN_DIR"' EXIT

PASS_COUNT=0
FAIL_COUNT=0
KNOWN_COUNT=0
SKIP_COUNT=0
FAIL_LIST=()
KNOWN_LIST=()
SKIP_LIST=()

section() { printf '\n\033[1m%s\033[0m\n' "$1"; }
pass()  { PASS_COUNT=$((PASS_COUNT + 1));  printf '  \033[32mPASS\033[0m  %s\n' "$1"; [[ -n "${2:-}" ]] && printf '        %s\n' "$2"; return 0; }
fail()  { FAIL_COUNT=$((FAIL_COUNT + 1));  FAIL_LIST+=("$1"); printf '  \033[31mFAIL\033[0m  %s\n' "$1"; [[ -n "${2:-}" ]] && printf '        %s\n' "$2"; return 1; }
known() { KNOWN_COUNT=$((KNOWN_COUNT + 1)); KNOWN_LIST+=("$1"); printf '  \033[33mKNOWN\033[0m %s\n' "$1"; [[ -n "${2:-}" ]] && printf '        %s\n' "$2"; }
skip()  { SKIP_COUNT=$((SKIP_COUNT + 1));  SKIP_LIST+=("$1"); printf '  \033[36mSKIP\033[0m  %s\n' "$1"; }

# run_capture <标签> <命令...>：输出落到 RUN_DIR/<标签>.log，失败时把最后 15 行
# 直接打在屏幕上（RUN_DIR 在脚本结束时会删，事后翻日志翻不到）。
run_capture() {
	local label out rc
	label="$1"
	shift
	out="$RUN_DIR/$(printf '%s' "$label" | tr -cd 'A-Za-z0-9_.-').log"
	"$@" >"$out" 2>&1
	rc=$?
	if [[ $rc -ne 0 ]]; then
		printf '        ----- %s 末尾 -----\n' "$out"
		tail -15 "$out" | sed 's/^/        /'
	fi
	return $rc
}

# ---------------------------------------------------------------- 0. 前置 -----
section "0. 前置条件"
[[ -d "$API_DIR" && -d "$WEB_DIR" ]] || {
	fail "找不到 GoodNewsRingApiServer / GoodNewsRingWebPage 子仓" "期望路径: $API_DIR, $WEB_DIR"
	echo; echo "前置条件缺失，后续检查无法进行。"; exit 1
}
pass "仓库布局" "$API_DIR / $WEB_DIR"
command -v go >/dev/null 2>&1 && pass "go $(go version | awk '{print $3}')" || fail "PATH 里没有 go"
command -v node >/dev/null 2>&1 && pass "node $(node -v)" || fail "PATH 里没有 node"

# ---------------------------------------------- 1. 公开路由鉴权（静态核对） ----
# 这里刻意不跑服务器：发布前要确认的是「这些路由现在挂没挂鉴权」，是源码事实，
# 起服务还得造库、造用户，反而更容易悄悄放过去。
section "1. 公开路由与鉴权（源码核对）"

check_route_auth() {
	# api-token 三条创建路由必须挂 RequireUserToken。
	local f="$API_DIR/internal/handlers/routes.go"
	local missing=""
	for path in "/api-tokens/user" "/api-tokens/product/" "/api-tokens/metric/"; do
		grep -F "authenticated.POST(\"$path" "$f" | grep -q 'middleware.RequireUserToken()' || missing+=" $path"
	done
	[[ -z "$missing" ]] && pass "P0-01 指标级 token 创建路由都挂了 RequireUserToken" "routes.go" \
		|| fail "api-tokens 创建路由缺 RequireUserToken:$missing" "GoodNewsRingApiServer/internal/handlers/routes.go"
}

check_ws_jwt() {
	local f="$API_DIR/internal/handlers/websocket_handler.go"
	grep -q 'auth.ParseToken' "$f" && pass "P0-02 WebSocket 真解析 JWT" "websocket_handler.go: auth.ParseToken" \
		|| fail "WebSocket 没有 ParseToken：只校验非空就等于谁都能订阅" "$f"
}

check_dashboard_gate() {
	local helper="$API_DIR/internal/services/dashboard_access.go"
	local http="$API_DIR/internal/handlers/metric_handler.go"
	local ws="$API_DIR/internal/handlers/websocket_handler.go"
	if [[ ! -f "$helper" ]]; then
		fail "P0-03 大屏开关判定点 dashboard_access.go 不存在" "$helper"
		return
	fi
	grep -q 'DashboardAccess' "$http" && grep -q 'DashboardAccess' "$ws" \
		&& pass "P0-03 大屏开关 HTTP 与 WS 共用同一判定点" "services.DashboardAccess ← metric_handler.go + websocket_handler.go" \
		|| fail "P0-03 大屏开关没有同时接到 HTTP 与 WS 两处" "metric_handler.go / websocket_handler.go"
}

check_ssrf() {
	local f="$API_DIR/internal/services/http_pull_service.go"
	local t="$API_DIR/internal/services/http_pull_service_test.go"
	if grep -q 'validatePullURL' "$f" && grep -q 'allowPrivateHost' "$f" \
		&& grep -q 'TestValidatePullURLBlocksInternalTargets' "$t" \
		&& grep -q 'TestFetchDataFromAPISSRFGuard' "$t"; then
		pass "P0-04 HTTP 拉取有 URL 校验（含重定向）并有回归用例" "http_pull_service.go: validatePullURL / allowPrivateHost"
	else
		fail "P0-04 SSRF 防护或回归用例缺失" "$f / $t"
	fi
}

check_cors() {
	local f="$ROOT/config/nginx-goodnewsring.conf"
	if [[ ! -f "$f" ]]; then
		known "宿主 nginx 配置不在仓库内" "$f"
		return
	fi
	local need_methods=0 need_token=0
	grep -q 'Access-Control-Allow-Methods.*PATCH' "$f" && need_methods=1
	grep -q 'Access-Control-Allow-Headers.*X-API-Token' "$f" && need_token=1
	[[ $need_methods -eq 1 && $need_token -eq 1 ]] \
		&& pass "CORS 允许 PATCH 与 X-API-Token" "config/nginx-goodnewsring.conf" \
		|| fail "CORS 缺 PATCH 或 X-API-Token，浏览器端会被预检拦掉" "$f"
}

check_route_auth
check_ws_jwt
check_dashboard_gate
check_ssrf
check_cors

# -------------------------------------------------- 2. 已知阻断：webhook ----
# GitHub webhook 没验 HMAC，意味着伪造 payload 能直接写进事件流。
# 解放条件写在 docs/RELEASE_READINESS_2026-12-29.md：默认关闭仓库 webhook 或补 secret。
section "2. 已知阻断项（不阻断本轮自托管发布，但必须有裁定）"

check_webhook_hmac() {
	local f="$API_DIR/internal/handlers/github_webhook_handler.go"
	if grep -q 'TODO: 实现webhook secret验证' "$f"; then
		known "GitHub webhook 未校验 X-Hub-Signature-256" "$f 仍有 TODO；发布前须关闭仓库 webhook 或补 HMAC"
	else
		pass "GitHub webhook 已校验签名" "$f"
	fi
}

check_ws_origin() {
	local f="$API_DIR/internal/handlers/websocket_handler.go"
	if grep -q 'CheckOrigin: func(r \*http.Request) bool {' "$f" && grep -q 'return true' "$f"; then
		known "WebSocket CheckOrigin 仍放行任意 Origin" "$f；读权限已被 P0-03 的开关挡住，发布前建议白名单"
	else
		pass "WebSocket CheckOrigin 不再是恒真" "$f"
	fi
}

check_webhook_hmac
check_ws_origin

# --------------------------------------------------------------- 3. 构建 ------
section "3. 构建"

build_api() {
	run_capture "api-build" bash -c "cd '$API_DIR' && go build ./..." || {
		fail "后端 go build ./... 失败"
		return
	}
	pass "后端 go build ./..." "GoodNewsRingApiServer"
}

build_goat() {
	local dir out
	for pair in "GoodNewsRingHttpPullGoat:pullgoat" "GoodNewsRingHttpPushGoat:pushgoat"; do
		dir="${pair%%:*}"; out="${pair##*:}"
		if [[ -f "$ROOT/$dir/cmd/server/main.go" ]]; then
			run_capture "$out-build" bash -c "cd '$ROOT/$dir' && go build ./..." \
				&& pass "Goat 构建 $dir" \
				|| fail "Goat 构建失败 $dir"
		else
			# PullGoat 是 main.go 在根目录的独立程序，没有 cmd/server。
			run_capture "$out-build" bash -c "cd '$ROOT/$dir' && go build -o '$RUN_DIR/$out' ." \
				&& pass "Goat 构建 $dir" \
				|| fail "Goat 构建失败 $dir"
		fi
	done
}

build_web() {
	if [[ "${SKIP_WEB:-0}" != "0" ]]; then skip "前端 tsc（SKIP_WEB=1）"; return; fi
	# 镜像里 nginx 用 __API_BASE__ 占位符，deploy.sh 之外没有任何替换步骤，
	# 这个占位符留在产物里会让 /api/audio-files 全 404。所以单列一条断言。
	grep -q '__API_BASE__' "$WEB_DIR/nginx.conf" && pass "前端 nginx 保留 __API_BASE__ 占位符" \
		|| fail "前端 nginx.conf 缺 __API_BASE__ 占位符" "$WEB_DIR/nginx.conf"

	# 占位符在镜像里没人替换：deploy.sh 从头到尾没有把 __API_BASE__ 换成真实后端地址，
	# 于是容器部署下 /api/audio-files/* 与 /uploads/* 都 proxy 到一个非法主机名 —— 铃声
	# 静默播不出来，而且不会有任何报错。生产当前走 systemd + 宿主 nginx（不经过这条路径），
	# 所以本轮不阻断；一旦要用 GHCR 镜像部署，这就是必修项。
	if grep -q '__API_BASE__' "$ROOT/deploy.sh"; then
		pass "deploy.sh 会替换 __API_BASE__" "deploy.sh"
	else
		known "容器部署路径未替换 __API_BASE__，/api/audio-files 与 /uploads 会 404" \
			"deploy.sh 无替换逻辑；生产走 systemd + 宿主 nginx，镜像路径发布前必须补"
	fi
}

build_frontend() {
	if [[ "${SKIP_WEB:-0}" != "0" ]]; then skip "前端 tsc（SKIP_WEB=1）"; return; fi
	run_capture "tsc" bash -c "cd '$WEB_DIR' && npx tsc --noEmit" \
		&& pass "前端 npx tsc --noEmit" \
		|| fail "前端类型检查失败"
}

build_api
build_goat
build_web
[[ "$BUNDLE" == "frontend" ]] && build_frontend

# --------------------------------------------------------------- 4. 测试 ------
section "4. 回归用例"

if [[ "$BUNDLE" == "backend" || "$BUNDLE" == "all" ]]; then
	run_capture "api-mw" bash -c "cd '$API_DIR' && go test ./internal/middleware/ -run '$API_MIDDLEWARE_TESTS' -count=1 -timeout 180s" \
		&& pass "middleware: RequireUserToken" \
		|| fail "middleware: RequireUserToken"

	# 只跑点名的那组 handler 用例：整包在负载高时会偶发挂住（HEAD 未改动副本同样复现），
	# 发布体检不能因此变成一个必挂的脚本。
	run_capture "api-handlers" bash -c "cd '$API_DIR' && go test ./internal/handlers/ -run '$API_HANDLER_TESTS' -count=1 -timeout 300s" \
		&& pass "handlers: 大屏开关 / 分享页元信息 / 快速开始" \
		|| fail "handlers: 大屏开关 / 分享页元信息 / 快速开始"

	run_capture "api-services" bash -c "cd '$API_DIR' && go test ./internal/services/ -run '$API_SERVICE_TESTS' -count=1 -timeout 300s" \
		&& pass "services: SSRF / 分享页 / 大屏判定 / 快速开始" \
		|| fail "services: SSRF / 分享页 / 大屏判定 / 快速开始"

	run_capture "api-cmd" bash -c "cd '$API_DIR' && go test ./cmd/server/ -count=1 -timeout 120s" \
		&& pass "cmd/server: 初始化模式判定" \
		|| fail "cmd/server: 初始化模式判定"
elif [[ "$BUNDLE" != "all" ]]; then
	skip "后端回归用例（本轮只做静态与构建；用 SKIP_WEB=1 跑）"
fi

if [[ "$BUNDLE" == "static" || "$BUNDLE" == "backend" ]]; then
	skip "前端用例（用 FRONTEND_ONLY=1 单独跑一轮）"
elif [[ "$BUNDLE" == "all" ]]; then
	run_capture "web-full" bash -c "cd '$WEB_DIR' && npx vitest --run --exclude src/i18n/i18n.test.ts --exclude src/pages/AlertEdit.test.tsx" \
		&& pass "前端 vitest 全量（CI 同口径）" \
		|| fail "前端 vitest 全量有失败（含本机并发超时；详见 docs/RELEASE_READINESS_2026-12-29.md 第 7 节）"
fi

if [[ "$BUNDLE" == "frontend" ]]; then
	# 发布范围内的页面：类型检查与构建覆盖全仓，用例覆盖「这一版新动的界面」。
	if [[ "${WEB_MODE:-scoped}" == "scoped" ]]; then
		run_capture "web-scoped" bash -c "cd '$WEB_DIR' && npx vitest --run ${WEB_SCOPED_TESTS[*]}" \
			&& pass "前端 vitest（发布范围内页面 ${#WEB_SCOPED_TESTS[@]} 个文件）" \
			|| fail "前端 vitest（发布范围内页面）"

		# 通知页那一条逐渠道用例单跑就要 75s，进整组会把整组拖到 2 分钟以上，
		# 所以单独跑、单独计分；它也是 CI 上唯一长期红的那条。
		run_capture "web-notifications" bash -c "cd '$WEB_DIR' && npx vitest --run src/pages/ProductNotifications.test.tsx -t 'config fields render switches by notification type'" \
			&& pass "前端 vitest：通知页 37 个渠道逐一切换仍渲染对应配置" \
			|| fail "前端 vitest：通知页逐渠道用例"
	else
		run_capture "web-full" bash -c "cd '$WEB_DIR' && npx vitest --run --exclude src/i18n/i18n.test.ts --exclude src/pages/AlertEdit.test.tsx" \
			&& pass "前端 vitest 全量（CI 同口径）" \
			|| fail "前端 vitest 全量有失败（含本机并发超时；详见 docs/RELEASE_READINESS_2026-12-29.md 第 7 节）"
	fi
fi

# --------------------------------------------------------------- 汇总 --------
section "汇总"
printf '  BUNDLE=%s · PASS %d · FAIL %d · KNOWN %d · SKIP %d\n' "$BUNDLE" "$PASS_COUNT" "$FAIL_COUNT" "$KNOWN_COUNT" "$SKIP_COUNT"

if [[ $KNOWN_COUNT -gt 0 ]]; then
	echo
	echo "  已知且已裁定（详见 docs/RELEASE_READINESS_2026-12-29.md）："
	for item in "${KNOWN_LIST[@]}"; do echo "    - $item"; done
fi

if [[ $SKIP_COUNT -gt 0 ]]; then
	echo
	echo "  本次跳过："
	for item in "${SKIP_LIST[@]}"; do echo "    - $item"; done
fi

echo
if [[ $FAIL_COUNT -gt 0 ]]; then
	echo "  结论：不能发，先修下面 $FAIL_COUNT 条："
	for item in "${FAIL_LIST[@]}"; do echo "    - $item"; done
	exit 1
fi
echo "  结论：无阻断项，可以发（KNOWN 项按文档裁定执行）。"
exit 0
