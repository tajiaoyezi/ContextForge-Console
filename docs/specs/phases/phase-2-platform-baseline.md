# Phase 2: platform-baseline

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> Ready Gate 通过日期：2026-05-22（主 agent 推 Draft→Ready；§6 端到端 smoke 已填实可执行命令，参照 phase-1 §6 同款 `set -euo pipefail` + 跨平台 stdout grep 方案；task-2.1 / 2.2 已同步 Ready）。
> 完成日期：2026-05-23。task-2.1 (PR #22, merge 8d8aa8d) + task-2.2 (PR #27, merge <TBD-Gate5>) 全 Done；§6 端到端 smoke 主 agent 在主 repo Gate 3 跑全过（AC-P2-1 / -2 / -6 / -7 实测验；AC-P2-3 / -4 / -5 单测覆盖）；3 chore PR 闭环（#25 RHF+Zod / #24 CI workflow / #26 task-2.1 nit follow-up）。解锁 Phase 3-6 并行。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 2)
**Depends on**: Phase 1
**Parallel**: 否（横切基础设施，被 Phase 3-6 依赖）

## 1. 阶段目标

安全默认收敛（secure-by-default）全开 + 实时通道 + Core 健康检查就绪：Console API 默认绑定 `127.0.0.1`、local access token 生效、CORS 默认收敛、read-only mode 可配置、source/memory/log preview 开关可配置、SSE 连接可建立并接收 mock event、Core health 页面能展示连接状态/最近成功连接时间/错误原因。

## 2. 业务价值

兑现反指标"不能为易用性牺牲本地安全默认收敛"，是 D5 决策（secure-by-default）的落地。SSE 推送基础设施是后续所有实时进度/日志/状态（Phase 3 任务进度、Phase 7 可观测聚合）的地基。Core 健康检查是 R1/R5 异常流的前置依赖。

## 3. 涉及模块

- `console-api/internal/security`：localhost bind、local token（启动时生成、首次启动输出一次性访问链接）、redaction 继承钩子、readonly 模式、CORS 收敛、workspace allowlist、破坏性操作二次确认框架
- `console-api/internal/observability`：SSE 推送基础设施（连接建立/事件分发）+ Core 健康检查 / 连接状态 / 最近成功连接时间 / 错误原因

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 2.1 | security | `../tasks/task-2.1-security.md` |
| 2.2 | observability | `../tasks/task-2.2-observability.md` |

## 5. 依赖关系

- **Depends on**: Phase 1（需 console-api 骨架 + coreadapter 接口 + store）
- **Parallel**: 否——横切基础设施，必须先于 Phase 3/4/5/6（它们的 feature 都跑在本 phase 建立的安全收敛 + SSE 通道之上）

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ task-2.2 merge 前主 agent 在主 repo 内手动跑全过；任一步失败 → BLOCK，不 merge。`s2v_preflight_phase` 通过条件 = §6 不含 `<TBD>` + Status ∈ {Ready, In Progress, Done}。

**阶段级验收清单**（每项 unchecked = phase 未收尾；对应 PRD §Implementation Phases · Phase 2 验收标准）：

- [x] **AC-P2-1** Console API 默认绑定 `127.0.0.1`（task-2.1 / `main.go` 启动日志 grep "listening on 127.0.0.1"）— 主 agent Gate 3 smoke 实测 `listening on 127.0.0.1:8080` stdout grep OK
- [x] **AC-P2-2** local access token 生效（task-2.1 / `/api/v1/*` 未带 token 401，带 Bearer 200）— 实测 `GET /api/v1/health/core` 无 token 401 / Bearer 200
- [x] **AC-P2-3** CORS 默认收敛（task-2.1 / 跨源请求无 `Access-Control-Allow-Origin`，除非命中白名单）— task-2.1 TEST-2.1.3 单测覆盖 (`security/cors_test.go` 3 子用例 全 PASS)
- [x] **AC-P2-4** read-only mode 可配置（task-2.1 / `CONSOLE_API_READONLY=true` 拦 POST/PUT/PATCH/DELETE → 403）— task-2.1 TEST-2.1.3 readonly 子用例覆盖
- [x] **AC-P2-5** source/memory/log preview 开关可配置（task-2.1 / `CONSOLE_API_PREVIEW=false` 默认清空 preview 字段，redaction fail-closed — 单测覆盖）— task-2.1 TEST-2.1.4 `preview_toggle_test.go` 8 子用例覆盖
- [x] **AC-P2-6** SSE 连接可建立并接收 mock event（task-2.2 / `GET /api/v1/events` 收到 ≥1 `mock-heartbeat` event 在 15s 内）— 实测 SSE 抓到 2 个 mock-heartbeat event 10s ticker 间隔
- [x] **AC-P2-7** Core health 页 BFF 端点就绪（task-2.2 / `GET /api/v1/health/core` 返回 status/last_success/last_error/updated_at；**UI 后置 task-3.2**，phase-2 兑现 BFF 数据契约）— 实测 Bearer token GET 200

**端到端 smoke 可执行命令**（按序跑，set -euo pipefail，任一失败即 BLOCK）：

```bash
set -euo pipefail

# Step 1: 全 phase 单测绿 — 覆盖 task-2.1/2.2 全部 deliverable（AC-P2-1..7 单测部分）
bash tools/s2v-unit-test.sh

# Step 2: console-api server 起得起来 + 验证绑定 127.0.0.1 + token 校验 + SSE 通道
# ⚠️ 用 127.0.0.1 而非 localhost（phase-1 §6 同款理由：Windows + SOCKS 代理环境下绕代理）
# ⚠️ 绑定地址检查走 stdout grep（跨平台）— main.go 启动时打印 "listening on <addr>"
( cd console-api && CONSOLE_API_PREVIEW=false go run ./cmd/console-api 2>&1 | tee /tmp/console-api.log & )
CONSOLE_API_PID=$!
trap 'kill $CONSOLE_API_PID 2>/dev/null || true' EXIT INT TERM
sleep 5

# AC-P2-1: 绑定地址（grep stdout，跨平台无差异）
grep -qE "listening on 127\.0\.0\.1:8080" /tmp/console-api.log \
  || { echo "BLOCKED AC-P2-1: console-api 未绑定 127.0.0.1:8080（stdout 无 'listening on' 日志）"; exit 1; }

# 拿首启 token（从 TokenPath 文件读，默认 $XDG_CONFIG_HOME/contextforge-console/token fallback ~/.contextforge-console/token）
TOKEN_PATH="${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token"
[ -f "$TOKEN_PATH" ] || TOKEN_PATH="$HOME/.contextforge-console/token"
[ -f "$TOKEN_PATH" ] || { echo "BLOCKED AC-P2-2: token 文件不存在于预期路径 $TOKEN_PATH"; exit 1; }
TOKEN=$(cat "$TOKEN_PATH")

# AC-P2-2: 未带 token /api/v1/* → 401
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/api/v1/health/core)
[ "$HTTP_CODE" = "401" ] || { echo "BLOCKED AC-P2-2: 未带 token /api/v1/health/core 应返 401，实际 $HTTP_CODE"; exit 1; }

# AC-P2-2 + AC-P2-7: 带 token → 200
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8080/api/v1/health/core)
[ "$HTTP_CODE" = "200" ] || { echo "BLOCKED AC-P2-2/AC-P2-7: Bearer token /api/v1/health/core 应返 200，实际 $HTTP_CODE"; exit 1; }

# /healthz 不需 token（task-1.3 行为保留 + AuthMiddleware 白名单兜底）
curl -fsS http://127.0.0.1:8080/healthz | grep -qE '"(ok|healthy|status)"' \
  || { echo "BLOCKED: /healthz 仍应不需 token 并返健康状态"; exit 1; }

# AC-P2-6: SSE 端点 15s 内收到 ≥1 mock-heartbeat event
curl -fsS -N -H "Authorization: Bearer $TOKEN" --max-time 25 http://127.0.0.1:8080/api/v1/events \
  | head -40 | grep -q "mock-heartbeat" \
  || { echo "BLOCKED AC-P2-6: SSE /api/v1/events 15s 内未收到 mock-heartbeat event"; exit 1; }

kill $CONSOLE_API_PID 2>/dev/null || true
trap - EXIT INT TERM

echo "✅ Phase 2 端到端 smoke 全过"
```

> **说明**：
> - AC-P2-3 / AC-P2-4 / AC-P2-5 由 task-2.1 单测覆盖（CORS / Readonly / Preview filter 单元层验更精确），smoke 不重复
> - AC-P2-3 跨源 smoke 需要伪造 `Origin` header 跑两遍 + 校验响应 header，逻辑复杂且 v1.0 单用户场景误报多，单测层更稳
> - "Core 不可达离线展示"（task-2.2 AC3）+ "redaction fail-closed"（task-2.1 AC4）由单测覆盖（Mock CoreAdapter 返 error + Mock redaction 抛 error），不进 smoke
> - 前端 Core health 页 UI（task-2.2 AC2）后置到 task-3.2 跟 workspace 页一起做；phase-2 smoke 只验 BFF 端点 `/api/v1/health/core`
> - `main.go` 必须在 `http.Server.ListenAndServe` 前打印 `listening on <bind addr>` 到 stdout（跨平台绑定检查依赖该日志）

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R3**（敏感数据泄露面，概率中·影响高）：本 phase 是 R3 的主要缓解载体——redaction 继承须 fail-closed、preview 默认可关、只读模式、localhost bind、不外发遥测须作为验收 checklist。
- **R8**（最小认证/local token UX 过重，概率中·影响中）：首次启动须输出一次性访问链接；basic auth 作配置项可选；token 不进遥测；不退回无认证方案。

## 8. Phase Definition of Done

- [ ] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [ ] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [ ] 涉及模块 §9 Verification 全绿（unit-test 强制）
- [ ] 安全默认收敛项（localhost/token/CORS/redaction/preview/readonly/二次确认）均有测试覆盖且默认开启
- [ ] 关联 ADR（D5）无未决冲突；R3/R8 缓解策略落地
- [ ] PR 已按 team R6 PR-only 合入主干
