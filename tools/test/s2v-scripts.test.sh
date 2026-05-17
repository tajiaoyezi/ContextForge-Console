#!/usr/bin/env bash
# tools/test/s2v-scripts.test.sh
# S2V task-1.1 `tooling` 自测 — 验证 tools/s2v-{install,typecheck,unit-test}.sh 的 AC1-AC5。
# TEST-ID 约定（adapter §TEST-ID 落地约定）：每条 it 描述以 `TEST-1.1.N:` 开头，可 grep。
# 由 tools/s2v-unit-test.sh 的 self-test leg 调用（带 S2V_SELFTEST_GUARD=1 防递归）。
#
# 沙箱策略：每个用例建临时 repo（含/不含 console-api/console-web 及 go.mod/package.json）
# + 在 PATH 前置 fake `go`/`pnpm`（记录调用 + 可经 GO_RC/PNPM_RC 注入失败码），
# 不触碰真实仓库、不依赖真实 Go/pnpm。
set -u

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TOOLS_DIR="$REPO_ROOT/tools"
PASS=0
FAIL=0

_pass() { echo "ok   - $1"; PASS=$((PASS + 1)); }
_fail() { echo "FAIL - $1"; FAIL=$((FAIL + 1)); }

# 建沙箱：$SB = 临时 repo 根；$SB/bin 含 fake go/pnpm；GO_LOG/PNPM_LOG 记录调用
_mk_sandbox() {
  SB="$(mktemp -d)"
  mkdir -p "$SB/bin"
  cat > "$SB/bin/go" <<'FAKE'
#!/usr/bin/env bash
echo "go $*" >> "$GO_LOG"
exit "${GO_RC:-0}"
FAKE
  cat > "$SB/bin/pnpm" <<'FAKE'
#!/usr/bin/env bash
echo "pnpm $*" >> "$PNPM_LOG"
exit "${PNPM_RC:-0}"
FAKE
  chmod +x "$SB/bin/go" "$SB/bin/pnpm"
  export GO_LOG="$SB/go.log" PNPM_LOG="$SB/pnpm.log"
  : > "$GO_LOG"
  : > "$PNPM_LOG"
}

# 在沙箱 CWD 跑被测脚本；echo 其退出码；stdout+stderr 落 $SB/out.txt
# 透传 GO_RC/PNPM_RC（失败注入）；带 S2V_SELFTEST_GUARD=1 防 s2v-unit-test.sh self-test 递归
_run() {
  (
    cd "$SB" || exit 99
    PATH="$SB/bin:$PATH" \
      GO_RC="${GO_RC:-0}" PNPM_RC="${PNPM_RC:-0}" \
      S2V_SELFTEST_GUARD=1 \
      bash "$TOOLS_DIR/$1" > "$SB/out.txt" 2>&1
  )
  echo $?
}

# ---- SCEN-1.1.1 / AC1 — s2v-install.sh 目录判定与执行 ----
_mk_sandbox
mkdir -p "$SB/console-api" "$SB/console-web"
echo "module example.com/console-api" > "$SB/console-api/go.mod"
echo '{"name":"console-web"}' > "$SB/console-web/package.json"
rc=$(_run s2v-install.sh)
if [ "$rc" = 0 ] && grep -q "go mod download" "$GO_LOG" && grep -q -- "pnpm -C console-web install" "$PNPM_LOG"; then
  _pass "TEST-1.1.1: s2v-install.sh 两模块齐备 → go mod download + pnpm -C console-web install"
else
  _fail "TEST-1.1.1: s2v-install.sh 未按 AC1 调用 (rc=$rc go.log='$(cat "$GO_LOG")' pnpm.log='$(cat "$PNPM_LOG")')"
fi
_mk_sandbox  # 两模块目录均不存在
rc=$(_run s2v-install.sh)
if [ "$rc" = 0 ] && [ ! -s "$GO_LOG" ] && [ ! -s "$PNPM_LOG" ]; then
  _pass "TEST-1.1.1b: s2v-install.sh 目录不存在 → 跳过且 rc=0"
else
  _fail "TEST-1.1.1b: s2v-install.sh 缺目录未正确跳过 (rc=$rc)"
fi

# ---- SCEN-1.1.2 / AC2 — s2v-typecheck.sh ----
_mk_sandbox
mkdir -p "$SB/console-api" "$SB/console-web"
echo "module example.com/console-api" > "$SB/console-api/go.mod"
echo '{"name":"console-web"}' > "$SB/console-web/package.json"
rc=$(_run s2v-typecheck.sh)
if [ "$rc" = 0 ] && grep -q "go vet ./..." "$GO_LOG" && grep -q -- "pnpm -C console-web tsc --noEmit" "$PNPM_LOG"; then
  _pass "TEST-1.1.2: s2v-typecheck.sh → go vet ./... + pnpm -C console-web tsc --noEmit"
else
  _fail "TEST-1.1.2: s2v-typecheck.sh 未按 AC2 (rc=$rc go.log='$(cat "$GO_LOG")' pnpm.log='$(cat "$PNPM_LOG")')"
fi

# ---- SCEN-1.1.3 / AC3 — s2v-unit-test.sh ----
_mk_sandbox
mkdir -p "$SB/console-api" "$SB/console-web"
echo "module example.com/console-api" > "$SB/console-api/go.mod"
echo '{"name":"console-web"}' > "$SB/console-web/package.json"
rc=$(_run s2v-unit-test.sh)
if [ "$rc" = 0 ] && grep -q "go test ./..." "$GO_LOG" && grep -q -- "pnpm -C console-web test" "$PNPM_LOG"; then
  _pass "TEST-1.1.3: s2v-unit-test.sh → go test ./... + pnpm -C console-web test"
else
  _fail "TEST-1.1.3: s2v-unit-test.sh 未按 AC3 (rc=$rc go.log='$(cat "$GO_LOG")' pnpm.log='$(cat "$PNPM_LOG")')"
fi

# ---- SCEN-1.1.4 / AC4 — 已存在模块子命令非零 → 聚合脚本非零（不吞错）----
_mk_sandbox
mkdir -p "$SB/console-api"
echo "module example.com/console-api" > "$SB/console-api/go.mod"
rc=$(GO_RC=1 _run s2v-unit-test.sh)
if [ "$rc" != 0 ]; then
  _pass "TEST-1.1.4: 已存在模块子命令非零 → 聚合脚本整体非零 (rc=$rc)"
else
  _fail "TEST-1.1.4: 子命令失败被吞 (rc=$rc，应 ≠ 0)"
fi

# ---- SCEN-1.1.5 / AC5 — 纯 greenfield：rc=0 + 打印"已跳过" ----
_mk_sandbox  # 无任何模块目录
rc=$(_run s2v-unit-test.sh)
if [ "$rc" = 0 ] && grep -qiE "skip|跳过" "$SB/out.txt"; then
  _pass "TEST-1.1.5: 纯 greenfield → rc=0 且打印已跳过提示"
else
  _fail "TEST-1.1.5: greenfield 行为不符 (rc=$rc out='$(cat "$SB/out.txt")')"
fi

echo "---- s2v-scripts.test.sh: ${PASS} passed / ${FAIL} failed ----"
[ "$FAIL" -eq 0 ]
