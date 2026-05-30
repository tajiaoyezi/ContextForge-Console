# ContextForge 联调 checklist

> **状态**：2026-05-29 — ContextForge **v0.10.0** ship（tag `v0.10.0` + Release page live）：**ADR-022 `MemoryItem.is_pinned` add-only 字段 backend 落地** + **公开 GHCR daemon 镜像** `ghcr.io/tajiaoyezi/contextforge-daemon:v0.10.0`，闭合原 §6.6 P2 #6（is_pinned）+ P3 #8（GHCR image）。Console 端 ack：mock 落真 is_pinned + docker-compose 切 GHCR pull + visual closure AC（pin-sort util 单测，PR #104）+ 文档收口（详 §0.11 / §6.7）；**Console master HEAD `c1c4609` 已转发回 ContextForge 主仓触发 epilogue**。历史：v0.8.0 (`622155b`) 关闭 6 项 backlog（详 §0.10 / §6.6），v0.7.1/v0.7.2 Dockerfile + ADR-018 footgun fix 全 ack。**当前剩 3 项 (P3 #9 / P4 #10 #11) 留 future**：production 2-service stack / TraceStore 持久化 / long-poll honoring。
>
> **owner 标记**：
> - **ContextForge 团队** = `H:\devlopment\code\contextforge` repo 维护者；v0.7.0 evidence 在 `docs/releases/v0.7.0-evidence.md`
> - **主 Agent** = 本仓库 Claude Code agent（按本 checklist 执行验证 + 切配置 + 提 PR）
> - **用户** = 本仓库所有者（决定何时切上线 / 决定 break change 取舍 / 决定 docker image 获取方式）

---

## 0. 前置：ContextForge 团队交付确认

| # | 项 | 状态 | 值 / 备注 |
|---|---|---|---|
| 0.1 | v0.7.0 ship 信号 | ✅ | tag `748393f`，evidence `docs/releases/v0.7.0-evidence.md` |
| 0.2 | Core REST `BASE_URL` | ✅ | `http://127.0.0.1:48181`（local）/ docker compose 内服务名为 `contextforge` |
| 0.3 | Auth 模式 | ✅ | trusted-network 默认（无 token），与 Console `CONSOLE_API_CORE_AUTH_MODE` 默认一致 |
| 0.4 | Contract version | ✅ | `v1`（与 `console-api/internal/coreadapter/contractv1` 一致） |
| 0.5 | Daemon 启动形态 | ✅ | **2 进程**：`./contextforge-core 127.0.0.1:50551 <data-dir>` + `./contextforge console-api-serve --addr 127.0.0.1:48181 --grpc-addr 127.0.0.1:50551` |
| 0.6 | Docker image | ✅ | **v0.10.0 ship 公开 GHCR 镜像** `ghcr.io/tajiaoyezi/contextforge-daemon:v0.10.0`（+ `:latest`，verify-image.yml 已验证）；用户决策 = **切 GHCR pull**，docker-compose.yml contextforge service 已切 `image:` 拉取并删 `build:` 块；详 §6.7 |
| 0.7 | OpenAPI schema | ⚠️ | `docs/consoleapi/openapi.yaml` 是 v0.3 stale；**`internal/contractv1/contractv1.go` 是权威** |
| 0.8 | v0.7.1 ship 信号 | ✅ | tag `v0.7.1`（annotated）on `233ced5`；4 处 Dockerfile stale 全修 + `ENV CONSOLE_API_FALLBACK_INMEM=1` 默认让 single-image deployment out-of-box healthy；详 §6.3 |
| 0.9 | v0.7.2 ship 信号 | ✅ | tag `v0.7.2`（annotated）on `ec0a621` + GitHub Release page live；ADR-018 F1=(a) 默认改 503 强制 opt-in（删 image 默认 ENV）；详 §6.5 F1 |
| 0.10 | v0.8.0 ship 信号 | ✅ | tag `v0.8.0`（annotated）on `622155b` + GitHub Release page live；6 项 backlog 关闭（P0 #1 inmem-fallback drill-down + P0 #2 memory.* event 桥接 ADR-021 + P1 #3 chunks stats + P1 #4 list eval-runs + P1 #5 queries + P2 #7 detailed health ADR-020）；add-only contract 不破 v0.7.x 客户端；详 §6.5 |
| 0.11 | v0.10.0 ship 信号 | ✅ | tag `v0.10.0` + GitHub Release page live；**ADR-022 `MemoryItem.is_pinned` add-only 字段完整 backend 落地**（task-17.1 PR #118 + Phase 17 closeout PR #119）；`GET /v1/memory[/{id}]` 响应带真实持久化 `is_pinned`；公开 GHCR 镜像 ship（见 §0.6）；backend 现读 Console master `415ee30` 上 `MemoryItem.IsPinned` 镜像，双方 contract 对齐。v0.9.0 为 backend 内部 release，无 Console-facing contract delta（无独立 ack）。详 §6.7 |

---

## 1. 20 个 REST endpoint 实现 + 应答契约对齐

> ContextForge 已确认全 20 path 与 Console HTTPAdapter 一致（详见下表）。主 Agent 在切 http 模式前**先单独 curl 测每个 endpoint**，再跑 conformance 全量。

### 1.1 Workspace（4）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| W1 | `GET` | `/v1/workspaces` | 200 | `[]contractv1.Workspace`；空 DB 返 `[]` 不返 404 |
| W2 | `GET` | `/v1/workspaces/{id}` | 200/404 | `contractv1.Workspace` / 404 → `ErrNotFound` |
| W3 | `POST` | `/v1/workspaces` | 200 | body=`WorkspaceCreate` → `contractv1.Workspace` |
| W4 | `PATCH` | `/v1/workspaces/{id}/config` | 200/412 | body=`{allowlist:[], denylist:[]}` → `contractv1.Workspace`；**需 `X-Confirm: yes`**（不带返 412） |

### 1.2 IndexJob（4）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| J1 | `GET` | `/v1/index-jobs/{id}` | 200/404 | `contractv1.IndexJob` |
| J2 | `POST` | `/v1/index-jobs` | 200 | body=`{workspace_id: "..."}` → `contractv1.IndexJob` |
| J3 | `POST` | `/v1/index-jobs/{id}/cancel` | 204/409 | `204 No Content` / 已 terminal 返 409 → `ErrConflict`；**不需 X-Confirm**（cooperative cancel）|
| J4 | `GET` | `/v1/index-jobs?status=active` | 200/400 | `[]contractv1.IndexJob`；**仅支持 `?status=active`**，其它值（含缺省）返 400 |

### 1.3 Search（3）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| S1 | `POST` | `/v1/search` | 200 | body=`SearchRequest` → **`{result: SearchResult, trace: RetrievalTrace}` 复合对象**（注意：不是单一 `SearchResult`） |
| S2 | `GET` | `/v1/search/{queryID}/trace` | 200/404 | `RetrievalTrace` / 404 → `ErrTraceNotFound`；**TraceStore 是 in-memory LRU cap=1000**，daemon restart 即丢，超出 evict 也返 404 |
| S3 | `GET` | `/v1/source-chunks/{id}` | 200/404 | `SourceChunk` |

### 1.4 Memory（5）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| M1 | `GET` | `/v1/memory?agent_id=&scope=&namespace=&include_soft_deleted=` | 200 | `[]MemoryItem`；三 filter 可选 + `include_soft_deleted=true` 包含 soft_deleted（默认 false） |
| M2 | `GET` | `/v1/memory/{memoryID}` | 200/404 | `MemoryItem`（**v0.10+ 起暴露 `is_pinned: bool`** per ADR-022 修订 ADR-015 D5；直接读真值，取代旧 audit / updated_at 侧推；v0.9 及更早缺 key → unmarshal fallback `false`） |
| M3 | `POST` | `/v1/memory/{memoryID}/pin` | 204 | 空 body；**不需 X-Confirm**（非破坏性）；v0.10+ 持久化使后续 `GET` 的 `is_pinned=true`（ADR-022） |
| M4 | `POST` | `/v1/memory/{memoryID}/deprecate` | 204/412 | 空 body；**需 `X-Confirm: yes`**（不带返 412） |
| M5 | `POST` | `/v1/memory/{memoryID}/soft-delete` | 204/412 | 空 body；**需 `X-Confirm: yes`**（不带返 412） |

### 1.5 Eval（2）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| E1 | `GET` | `/v1/eval-runs/{id}` | 200/404 | `EvalRun`；poll 直至 `status ∈ {succeeded, failed, cancelled}`；v0.7 light-weight harness → 通常 < 100ms terminal |
| E2 | `POST` | `/v1/eval-runs` | 200 | body=`EvalRunCreate`（含 workspace_id / config_snapshot / dataset_ref；**dataset_ref v0.7 未消费**）→ `EvalRun` `status="running"` 立即返；5min hardcoded server timeout |

> **Eval cancel v0.7 不支持**（Console contract 22 endpoint 本身不含；UI 不要露 cancel 按钮）

### 1.6 Observability + Health（2）
| # | Method | Path | Status | 期望响应 |
|---|---|---|---|---|
| O1 | `GET` | `/v1/observability/events?wait=<dur>&limit=<int>` | 200 | `[]ObservabilityEvent`（即使空也 `200 + []`）；**batch long-poll，非 SSE**；`?wait=` v0.7 实际 ignored（handler 立即返 cached 最近 N 条）；`?since=<ts>` 未实现 |
| H1 | `GET` | `/v1/health` | 200/503 | `CoreHealth`：`{status, contract_version, last_connected_at, error_reason, missing_must_have_fields}`；**binary `healthy`/`degraded`**，**不分 5 链路细分**（v0.8 follow up） |

### 1.7 错误码契约（横切全 20 endpoint）

ContextForge 统一 ErrorBody：`{"error":{"code":"<CODE>","message":"..."}}`

| HTTP | ContextForge code | Console 期望 sentinel | 触发 |
|---|---|---|---|
| 200/204 | — | success | 正常路径 |
| 400 | `BAD_REQUEST` | raw `HTTP 400: {body}` | malformed JSON / 必填缺失 / 不支持的 query |
| 401 | `UNAUTHORIZED` | raw `HTTP 401: {body}` | bearer-token mode token 缺失/不匹配 |
| 404 | `NOT_FOUND` | `ErrNotFound` | workspace/job/chunk/trace/memory/eval id 不存在 |
| 409 | `CONFLICT` | `ErrConflict` | cancel 已 terminal 的 job |
| 412 | `PRECONDITION_FAILED` | `ErrConflict`（共用，UI 据 body 判别） | **X-Confirm 缺失** |
| 503 | `SERVICE_UNAVAILABLE` | `ErrCoreUnavailable` | 数据面 unreachable（ADR-016 D4） |
| 500 | `INTERNAL` | `ErrCoreUnavailable` | 其它兜底 |

> **Console HTTPAdapter callJSON 已实现**：404→`ErrNotFound` / 409→`ErrConflict` / 412→`ErrConflict` / 5xx→`ErrCoreUnavailable`。✓ 不需补。

### 1.8 X-Confirm header 完整规则

| 适用 endpoint | 不带返 |
|---|---|
| W4 `PATCH /v1/workspaces/{id}/config` | 412 + `PRECONDITION_FAILED` |
| M4 `POST /v1/memory/{id}/deprecate` | 412 |
| M5 `POST /v1/memory/{id}/soft-delete` | 412 |

**值**（OR 语义，任一满足通过）：
- Header: `X-Confirm: yes`（**必须固定字面量 "yes"**，true / 1 都不通过）
- Query: `?confirm=true`（必须固定字面量 "true"）

**Console HTTPAdapter 状态**：✅ 已自动注入 X-Confirm header —— `callJSON(ctx, ..., opts ...reqOption)` 的 `withConfirm()` reqOption 设 `X-Confirm: yes`，已接 W4 (`UpdateConfigWorkspace`) / M4 (`DeprecateMemory`) / M5 (`SoftDeleteMemory`)；非破坏性 op (PinMemory / CancelIndex) 不带。见 `http_adapter.go` + §3.1。

### 1.9 ObservabilityEvent 数据契约

```go
type ObservabilityEvent struct {
    EventID      string             // "evt-<nanos>"
    EventType    string             // 见枚举
    Severity     string             // info / warn / error
    Source       string             // "consoleapi" / "indexjob" / ...
    Message      string             // human-readable
    Timestamp    time.Time          // RFC3339Nano UTC
    TraceID      *string            // nullable
    JobID        *string            // nullable
    Availability FieldAvailability  // 优雅降级
}
```

**EventType 枚举（v0.7 实际发送）**：
- `workspace.created` / `workspace.updated`
- `indexjob.enqueued` / `indexjob.cancelled`
- `indexing.progress` / `indexing.cancelled` / `indexing.error`
- ⚠️ `memory.*` 事件 v0.7 未跨 audit→eventbus 桥接，Console UI 需从 memory updated_at 侧推

**Ring cap**：1000，超出 evict 最老。

---

## 2. 主 Agent 切换流程

### 2.1 准备阶段（不影响线上）
- [ ] 主 Agent 拉 `chore/switch-core-http` worktree（按 AGENTS.md R1.1 主 repo 禁写）
- [ ] 主 Agent 在 `.env` 改 / 加：
  ```env
  CONSOLE_API_CORE_MODE=http
  CONSOLE_API_CORE_HTTP_BASE_URL=http://127.0.0.1:48181   # docker 内用 http://contextforge:48181
  CONSOLE_API_CORE_HTTP_TIMEOUT=30s
  CONSOLE_API_CORE_AUTH_MODE=trusted-network
  ```
- [ ] 主 Agent 注释掉原 `CONSOLE_API_CORE_MODE=mock`
- [ ] 主 Agent 确保 §0.6 docker image 决策已落地（compose 起得来 contextforge）

### 2.2 端到端 smoke（curl 直打 Core）
> 在切 Console 之前直接 curl Core，先排除 Core 自身 bug。每条主 Agent 跑 + 截结果。

```bash
BASE_URL=http://127.0.0.1:48181

# Workspace
curl -sS $BASE_URL/v1/workspaces | jq '. | length'  # 空 DB 返 [] (长度 0)

# IndexJob
curl -sS "$BASE_URL/v1/index-jobs?status=active" | jq '. | length'

# Search
curl -sS -X POST $BASE_URL/v1/search -H 'Content-Type: application/json' \
  -d '{"query":"hello","workspace_id":"ws-xxx"}' | jq '{result:.result.query_id,trace:.trace.trace_id}'

# Memory
curl -sS $BASE_URL/v1/memory | jq '. | length'

# Memory deprecate (需 X-Confirm)
curl -sS -X POST $BASE_URL/v1/memory/mem-xxx/deprecate -H 'X-Confirm: yes'  # 204 空响应
curl -sS -X POST $BASE_URL/v1/memory/mem-xxx/deprecate                       # 412 (验证 PRECONDITION_FAILED)

# Eval
curl -sS $BASE_URL/v1/eval-runs/eval-xxx | jq '.status'

# Observability (返 batch, 不会 long-poll)
curl -sS $BASE_URL/v1/observability/events | jq '. | length'

# Health (binary status)
curl -sS $BASE_URL/v1/health | jq '{status,contract_version,error_reason}'
```

### 2.3 Console 容器 smoke
- [ ] 主 Agent 跑 `docker compose up -d --build console-api`（重建拿新 env）
- [ ] 主 Agent 跑 `docker compose ps` 确认 console-api healthy
- [ ] 主 Agent 跑 `curl localhost:8080/api/health` 看 BFF 透传 Core 状态
- [ ] 主 Agent 跑 console-api conformance suite：
  ```bash
  cd console-api && go test -v ./internal/coreadapter/... -run Conformance
  ```
  conformance 全过 = HTTPAdapter 与 MockAdapter 行为一致

### 2.4 Console Web 端验证（**预期与 mock 模式不同**）
- [ ] 主 Agent `docker compose up -d --build console-web`
- [ ] 主 Agent chrome --headless 截 11 张 PNG，落 `_dispatch/<切换当日>/cf-http-walkthrough/`
- [ ] 主 Agent Read 截图验证 — **注意 v0.7 实际能显的**：
  - **Topbar SsePill** 应显 **"SSE · 已连接"**（BFF 内部 batch→chan→SSE 桥接，前端 EventSource 看到的还是 SSE 流）
  - **Sidebar CoreHealthCard** 应显 **整体状态**：
    - `status=healthy` → "核心 · 正常"
    - `status=degraded` → "核心 · 降级"+ `error_reason` 文案
    - **不期望显 5 链路细分**（v0.7 不暴露；v0.8 follow up）
  - **Dashboard 5 KPI / Recent jobs / Trend** 应有真数据（不是 mock fixture；空 DB 时显空状态）
- [ ] 主 Agent 手动 walkthrough（chrome 无法触发键盘）：用户 ⌘K 弹 CmdK / 切 workspace / 触发一次 search / 看 Memory 列表
- [ ] 主 Agent **EvalRun detail 页 cancel 按钮**应已隐藏（v0.7 不支持；如未隐藏需走 chore PR）

### 2.5 Rollback 预案（一旦 2.2/2.3/2.4 有任一失败）
- [ ] 主 Agent 立刻把 `.env` 改回 `CONSOLE_API_CORE_MODE=mock`
- [ ] 主 Agent 跑 `docker compose up -d --build console-api console-web` rebuild
- [ ] 主 Agent 整理失败现象 → 写到 `_dispatch/<日期>/cf-http-rollback-NN.md` 给 ContextForge 团队
- [ ] 主 Agent **不强推切换 PR**，等 ContextForge 修复后重跑 2.2

---

## 3. 切换前 Console 侧必做改动

| # | 改动 | 状态 |
|---|---|---|
| 3.1 | HTTPAdapter callJSON 加 optional headers 参数 + W4/M4/M5 注入 `X-Confirm: yes` | ✅ 已完成（`callJSON(... opts ...reqOption)` + `withConfirm()`，接 W4/M4/M5；用 reqOption mutator 实现而非 headers map，功能等价） |
| 3.2 | CoreHealthCard 改为按 binary status + `error_reason` 显示（隐藏 5 链路细分占位） | ✅ 已完成（PR #99 ADR-020：binary 默认 + `last_error`，5 链路收进 opt-in Detail toggle，展开才拉 `/health/core/detailed`） |
| 3.3 | EvalRun detail 页 cancel 按钮隐藏 / 禁用 | ✅ 已完成（detail 页无任何 cancel 控件，仅有"已取消"状态展示标签） |
| 3.4 | docker-compose 加 contextforge service（取决于 §0.6 image 决策） | 等用户 |

3.1-3.3 ✅ 已全部落地（2026-05-30 实证核对 master）→ §2 切换流程已无 Console 侧前置阻塞；3.4 完成后 §2.2 才能真跑。

---

## 4. 已知偏差 / v1.x 留口

| 偏差 | 当前状态 | 上线策略 |
|---|---|---|
| **SSE 真实推送** | ContextForge v0.7 是 batch long-poll；`?wait=` 实际 ignored；前端 SsePill 经 BFF batch→chan→SSE 桥接 → 显"已连接"但底层是 cached 最近 N 条 | v0.8 ContextForge 实现 SSE 推送后撤桥接（cross-repo coordinate） |
| **Health 5 链路** | ContextForge v0.7 只暴露 binary healthy/degraded | v0.8 ContextForge 加 `/v1/health?detailed=true` 后 UI 升级 |
| **`?since=` cursor** | ObservabilityEvent 无增量游标，每次返"最近 N 条" | 留 v0.8；当前 UI 高频轮询 + dedupe by event_id |
| **mTLS auth** | Console HTTPAdapter `AuthMode=mtls` fail-loud；ContextForge 也未实现 | 跨主机/公网部署用 reverse proxy 加 TLS termination；mTLS 原生留 v1.x |
| **GRPC adapter** | scaffold-only，所有方法 `ErrNotImplemented` | v1.x 启用；当前永远用 http |
| **CLI adapter** | 工厂返 `ErrNotImplemented` | v2 之前不做 |
| **Contract v2 升级** | `ContractVersion = "v1"` 写死 | 若 ContextForge 提 v2 → 走 contract migration ADR 路径 |
| **`is_pinned` 字段** | ✅ **v0.10+ 暴露真实持久化 `is_pinned: bool`**（ADR-022 修订 ADR-015 D5）；v0.9 及更早缺 key → unmarshal fallback `false` | UI 直接读真值（pin 排序 / icon / 详情 badge），不再 audit/updated_at 侧推；详 §6.7 |
| **Eval cancel** | v0.7 ContextForge 不支持 | UI 隐藏 cancel 按钮（PR-3） |
| **`dataset_ref`** | v0.7 light-weight harness 未消费，固定 BuiltinGoldenQuestions | 可传可不传；UI 表单项可保留 |
| **OpenAPI doc** | `docs/consoleapi/openapi.yaml` 是 v0.3 stale | 以 ContextForge `internal/contractv1/contractv1.go` 为权威；ContextForge 后续 follow-up 补 |
| **`memory.*` event 桥接** | v0.7 audit 未跨到 EventBus | UI 从 memory updated_at 侧推；不依赖事件 |
| **ContextForge docker image** | ✅ **v0.10.0 ship 公开 GHCR 镜像** `ghcr.io/tajiaoyezi/contextforge-daemon:v0.10.0`（+ `:latest`，verify-image.yml 验证） | 用户决策已定 = **切 GHCR pull**；docker-compose.yml 已切 `image:` 拉取并删 `build:`；详 §0.6 / §6.7 |

---

## 5. 联调期间沟通约定

| 场景 | owner | 通道 |
|---|---|---|
| ContextForge ship 新版本 / drift fix | ContextForge 团队 → 用户 | 用户转达主 Agent + 给 evidence 路径 |
| 主 Agent 发现 endpoint 偏差 | 主 Agent → 用户 → ContextForge 团队 | 主 Agent 把偏差写进 `_dispatch/<日期>/cf-deviation-NN.md`，用户转发 |
| 决定是否切上线 / docker image 方式 | 用户 | 主 Agent 不自决（涉及真实流量切换 / 跨仓库 build） |
| 切换后回滚 | 主 Agent 自决（按 §2.5） | 不需等用户确认；事后告知 |

---

## 6. 切换完成证据（2026-05-24，主 Agent /goal 一气呵成）

> **状态**：✅ 切 http 模式真接 ContextForge v0.7.0 daemon 完成；console-web 真显 BFF 数据。
> 证据汇总落 `_dispatch/2026-05-24/` 目录。

### 6.1 全流程通过项

| Step | 项 | 状态 | 证据 |
|---|---|---|---|
| 0 | pre-flight 检查 | ✅ | Docker 29.4.1 / alpine:3 OK / H: 盘 1929 GB |
| 1 | .env 配 http 模式 | ✅ | CORE_MODE=http / BASE_URL=http://contextforge:48181 / CONTEXTFORGE_REPO_PATH=H:/devlopment/code/contextforge |
| 2 | docker build contextforge | ✅ (5 次 build 后) | `_dispatch/2026-05-24/cf-build.log`；详见 §6.3 ContextForge stale follow-up |
| 3 | curl 22-endpoint smoke | ✅ | `_dispatch/2026-05-24/cf-curl-smoke.txt`：全 connectivity OK，W4/M4/M5 X-Confirm 412 ✓，错误码契约一致 |
| 4 | rebuild console-api + console-web | ✅ | 全 6 容器 up + healthy |
| 5 | console-api conformance regression | ✅ | TestMockConformance + TestHTTPConformance 全 PASS（HTTPAdapter X-Confirm 注入不退化） |
| 6 | chrome --headless 截 11 PNG | ✅ | `_dispatch/2026-05-24/cf-http-walkthrough/01-dashboard.png` ~ `11-memory-detail.png` |
| 7 | 视觉验证 3 关键点 | ✅ | dashboard.png 的 Sidebar 状态点显「核心 · 在线」绿 + Topbar 状态点显「SSE · 10」绿（非 Dashboard 中部 KPI card — 后者 hard-coded mock 见 §6.4）+ workspaces.png 显 `smoke-ws /tmp/smoke ready` 真实数据 |

### 6.2 切 http 模式必备 patches（本 PR 落地）

1. **`docker-compose.yml`** contextforge service env 加 `CONSOLE_API_FALLBACK_INMEM=1`
   - 理由：ContextForge v0.7.0 Dockerfile CMD 只起 REST proxy（无 Rust gRPC core 进程）；不加此 env 则 daemon `/v1/health` 返 503 → healthcheck 永远不过
2. **`.env.example`** `CONSOLE_API_CORS_ORIGINS` 改 `;` 分隔
   - 理由：`splitListEnv` 默认 sep `:` 会把 `http://localhost:3000` 误分成 3 段；CORS middleware 拒绝跨源 → 前端 client fetch BFF 全 401
   - 源码 fix：✅ 已落 PR #89（splitListEnv 单值返单元素）；`.env.example` `;` 仍保留作多值显式样例

### 6.3 ContextForge 团队 follow-up（4 处 Dockerfile stale）— ✅ 全 ship 在 v0.7.1

ContextForge 团队 review APPROVE + merge 上游主 Agent 推的 chore PR #94，master `233ced5` 打 annotated tag `v0.7.1`。4 项全修：

| # | stale 项 | 主 Agent 临时 patch | ContextForge v0.7.1 实际修复 |
|---|---|---|---|
| 1 | 顶级缺 `.dockerignore` | 写本地 `.dockerignore` 排除 `target/` 9.3 GB | ✅ ship 新 `.dockerignore`（build context GB 级 → ~50 MB）|
| 2 | Dockerfile `golang:1.22-bullseye` < `go.mod 1.26` | 改 `golang:1.26-bookworm` | ✅ bump 到 `golang:1.26-bookworm` |
| 3 | Dockerfile `rust:1.82-bullseye` < transitive deps 要 ≥ 1.88 | 改 `rust:1.93-slim-bookworm` | ✅ bump 到 `rust:1.93-slim-bookworm` |
| 4 | Dockerfile CMD 缺 gRPC core 进程 / `--fallback-inmem` | Console 侧 docker-compose 加 `CONSOLE_API_FALLBACK_INMEM=1` 规避 | ✅ ship `ENV CONSOLE_API_FALLBACK_INMEM=1` 默认；single-image out-of-box healthy（含 F1 silent footgun 风险，详 §6.5） |

实测 v0.7.1 default + override 两路径均符合 ADR-016 §D4 契约：
- Default `docker run contextforge-daemon:v0.7.1` → `backend=inmem-fallback` / `/v1/health` 200 / docker healthcheck ✅
- Override `docker run -e CONSOLE_API_FALLBACK_INMEM=0 ...` → `backend=degraded` / 503 / 用户须另起 `contextforge-core` daemon

### 6.4 已知遗留（不阻塞，留 follow-up）

- **Dashboard hard-coded mock fixture**：`console-web/src/app/page.tsx` 第 4-5 行注释 "Mock 数据是静态 — 真接 BFF (SSE / getAggregated 等) 留下游 PR"；KPI 65,613 等数字不论 mock / http 模式都显
- **S2/S3 endpoint 在 inmem-fallback 模式返 503**：daemon 起 fallback inmem 时 TraceStore / SourceChunkStore 没 wire → 503 SERVICE_UNAVAILABLE；属 contractv1 定义合法码（Console HTTPAdapter callJSON 5xx → ErrCoreUnavailable），不影响切换
- **`console-api/internal/security/bind.go::splitListEnv` 单值 fallback `:` bug**：✅ 源码 fix 已落 PR #89（单值返单元素，URL/Windows 路径不再误切）；本 PR `.env.example` `;` workaround 仍保留作多 origin 显式样例（向前兼容 fix）

### 6.5 ContextForge v0.7.1 → v0.7.2 F1-F4 backlog（progress 2026-05-26）

ContextForge 团队 ship v0.7.1 (`233ced5`) 同时给出 4 项 follow-up backlog；v0.7.2 (`ec0a621`) 完成 F1/F2/F3。Console 端 standby PR 已 ship 同步 (本 PR)。

| # | 项 | 风险 | ContextForge 状态 | Console 端动作 |
|---|---|---|---|---|
| F1 | 默认 `CONSOLE_API_FALLBACK_INMEM=1` silent footgun — 3 选 1：(a) 默认改 503 强制 opt-in / (b) startup-banner WARN / (c) ship 2 进程 image | 中 | ✅ **v0.7.2 ship (a)** — ADR-018 默认改 503 强制 opt-in；Dockerfile 删 ENV 行；保留 env 名 `CONSOLE_API_FALLBACK_INMEM`；binary code 无变更 | ✅ **本 PR ship** — docker-compose.yml 仍显式设 `CONSOLE_API_FALLBACK_INMEM: '1'` 作 opt-in；image tag 切 `v0.7.0 → v0.7.2`；.env.example 注释 break change |
| F2 | `RELEASE_NOTES.md` 缺 v0.7.1 段 | 低 | ✅ **v0.7.2 ship** — RELEASE_NOTES v0.7.1 + v0.7.2 完整段 | 无 |
| F3 | GitHub Release page 创建 | 低 | ✅ **v0.7.2 ship** — v0.7.0 + v0.7.1 + v0.7.2 三个 Release page 全 live | 无 |
| F4 | 长期 v0.8 路径：ship `contextforge-core` 独立 image + `docker-compose.production.yml` 范例 stack；single-image 明确标 dev/PoC only | 长期 | ⏳ **v0.8 P3 #8/#9 仍未 ship**（留 v0.9.0） | v0.9 ship 后 Console docker-compose 切到 2-service stack |

### 6.6 ContextForge v0.8.0 backlog 11 项进度（progress 2026-05-27）

ContextForge v0.8.0 (`622155b` + tag `v0.8.0`) **关闭 6 项** (P0×2 + P1×3 + P2 #7)；剩 5 项留 v0.9.0。

| # | 项 | 优先级 | ContextForge 状态 | Console 端动作 (本 PR-A + 后续 PR-B/C/D) |
|---|---|---|---|---|
| P0 #1 | MemStore inmem-fallback drill-down (chunkCache + traceCache FIFO cap=256) | P0 | ✅ **v0.8 ship** (PR #99) | 本 PR-A: docker-compose image bump v0.7.2 → v0.8.0；S2/S3 inmem-fallback 不再 503 |
| P0 #2 | `memory.*` event 桥接 (ADR-021) | P0 | ✅ **v0.8 ship** (PR #100) | 后续 PR-D 消费 `GET /v1/observability/events?event_type=memory.*` |
| P1 #3 | `GET /v1/stats/chunks` (Dashboard 已索引块 KPI) | P1 | ✅ **v0.8 ship** (PR #101) | 本 PR-A: HTTPAdapter `GetChunkStats` + BFF `/api/v1/stats/chunks`；后续 PR-B Dashboard 真接 |
| P1 #4 | `GET /v1/eval-runs` list (Dashboard 召回趋势) | P1 | ✅ **v0.8 ship** (PR #102) | 本 PR-A: HTTPAdapter `ListEvalRuns`；BFF 现有 eval list endpoint 复用；后续 PR-B Dashboard 真接 |
| P1 #5 | `GET /v1/queries` (Dashboard 最近搜索查询) | P1 | ✅ **v0.8 ship** (PR #103) | 本 PR-A: HTTPAdapter `ListQueries` + BFF `/api/v1/queries`；后续 PR-B Dashboard 真接 |
| P2 #6 | `MemoryItem.is_pinned` 字段（D5 BREAKING amendment window） | P2 | ⏳ **留 v0.9.0** (需 ADR-015 D5 修订) | 等 v0.9 ship，Memory list UI 加 pin star icon（**后续 v0.10.0 ship，见 §6.7**） |
| P2 #7 | `GET /v1/health?detailed=true` (ADR-020 5 链路细分) | P2 | ✅ **v0.8 ship** (PR #104) | 本 PR-A: HTTPAdapter `GetDetailedHealth` + BFF `/api/v1/health/core/detailed`；后续 PR-C 5 链路 UI |
| P3 #8 | `ghcr.io` 公开 image push | P3 | ⏳ **留 v0.9.0** | v0.9 ship 后 Console docker-compose 切 `image: ghcr.io/...:v0.9.x`（**后续 v0.10.0 ship，见 §6.7**） |
| P3 #9 | `docker-compose.production.yml` 范例 2-service stack | P3 | ⏳ **留 v0.9.0** | v0.9 ship 后 Console docker-compose 切 2 service 拓扑；删 `CONTEXTFORGE_REPO_PATH` |
| P4 #10 | TraceStore SQLite 持久化（daemon restart 不丢） | P4 | ⏳ **留 v0.9.0** | 无 Console 端依赖动作 |
| P4 #11 | `?wait=` 真 long-poll honoring | P4 | ⏳ **留 v0.9.0** | 无 Console 端依赖动作（BFF SSE bridge 现行兜底） |

参考：
- ContextForge v0.7.2 master `ec0a621` + tag https://github.com/tajiaoyezi/contextforge/releases/tag/v0.7.2
- ContextForge v0.8.0 master `622155b` + tag https://github.com/tajiaoyezi/contextforge/releases/tag/v0.8.0
- ContextForge ADR-018 (fallback-inmem default reversal)
- ContextForge ADR-020 (health component breakdown) https://github.com/tajiaoyezi/contextforge/blob/v0.8.0/docs/decisions/adr-020-health-component-breakdown.md
- ContextForge ADR-021 (memory event bus bridge) https://github.com/tajiaoyezi/contextforge/blob/v0.8.0/docs/decisions/adr-021-memory-event-bus-bridge.md
- v0.8 evidence + artifacts: https://github.com/tajiaoyezi/contextforge/blob/v0.8.0/docs/releases/v0.8.0-evidence.md

### 6.7 ContextForge v0.10.0 ack — ADR-022 is_pinned + GHCR 镜像（progress 2026-05-29）

ContextForge v0.10.0 (tag `v0.10.0` + Release page) ship，闭合 §6.6 两项原 ⏳ backlog：

| # | 项 | ContextForge 状态 | Console 端动作（本 PR） |
|---|---|---|---|
| P2 #6 | `MemoryItem.is_pinned` 真字段（ADR-022 修订 ADR-015 D5） | ✅ v0.10.0（task-17.1 PR #118 + Phase 17 closeout PR #119） | mock 落真 `is_pinned`（mem-mock-1 默认置顶 + `PinMemory` false→true，删旧 dead `pinnedMemories` map）。契约 PR #101 + UI PR #102 已先行 ship |
| P3 #8 | `ghcr.io` 公开 daemon 镜像 | ✅ v0.10.0 `ghcr.io/tajiaoyezi/contextforge-daemon:v0.10.0`（verify-image.yml） | docker-compose.yml contextforge service 切 GHCR pull + 删 `build:` 块（清单 §0.6 用户决策）；.env.example 同步切换步骤 |

兼容性（add-only，零破坏）：
- Console v0.7–v0.9 老客户端读 v0.10 响应：JSON unmarshal 忽略未知 `is_pinned` key → 零破坏
- Console v0.10+ 新客户端读 v0.9 老 daemon：缺 key fallback bool 零值 `false` → UI 显「全部未 pin」合理兜底
- 双向回归测试：`contractv1/memory_item_is_pinned_test.go`（Go）+ `console-web/src/lib/api/memory.test.ts`（Zod 缺 key fallback）+ `console-web/src/features/memory/memory-sort.test.ts`（pin-sort util AC，PR #104）

仍 ⏳（不阻塞，无 Console 依赖动作）：§6.6 P3 #9（production 2-service stack）/ P4 #10（TraceStore 持久化）/ P4 #11（long-poll honoring）；上游标 `[SPEC-DEFER:phase-future.*]`。

visual closure AC follow-up（PR #104）：ADR-022 列表 pin 排序从 `memory-list-page.tsx` JSX 内联抽到纯函数 `console-web/src/features/memory/memory-sort.ts`，并补 cross-repo spec 显式要求的「混合 pinned/unpinned 数组排序」单测 AC（含老 daemon 全 `false` fallback / 不可变 / 全 pinned / 空数组 case）。合入后 **Console master HEAD = `c1c4609744a9c34201e3fd87cba4ab1596be4fd4`**，已按 cross-repo spec「完成后转发」转回 ContextForge 主仓，触发其 epilogue（ADR-022 §Verification / task-17.1 §10 标记 + PR #91/#93 backlog 归档）。真 daemon 端到端验证：pull `ghcr.io/...:v0.10.0` 起 http stack，`is_pinned` 从 daemon fixture → console-api → BFF → web 详情页「已置顶」badge 实拍坐实。

end-to-end 闭环：backend protocol（v0.10.0）+ Console 契约（#101）+ UI surface（#102）+ mock/集成 ack（#103）+ visual closure AC（#104）→ **Console PR #91/#93 review backlog 11/11 fully closed（backend + UI 双闭环）**。

参考：
- ContextForge v0.10.0 Release https://github.com/tajiaoyezi/contextforge/releases/tag/v0.10.0
- task-17.1 实现 PR https://github.com/tajiaoyezi/contextforge/pull/118
- Phase 17 closeout (ADR-022 Accepted) PR https://github.com/tajiaoyezi/contextforge/pull/119
- ADR-022 全文 https://github.com/tajiaoyezi/contextforge/blob/v0.10.0/docs/decisions/adr-022-memory-is-pinned-field-amendment.md
- Console 侧 visual closure PR：#102（sort/icon/badge）/ #103（v0.10.0 ack：mock is_pinned + GHCR pull + 文档）/ #104（pin-sort util + 混合数组排序 AC 单测）@ master `c1c4609`

---

## 附 A：ContextForge daemon 启动速查

```bash
# 进程 1: Rust 数据面 gRPC
./contextforge-core 127.0.0.1:50551 /var/lib/contextforge

# 进程 2: Go 控制面 REST proxy
./contextforge console-api-serve \
  --addr 127.0.0.1:48181 \
  --grpc-addr 127.0.0.1:50551
  # [--auth-token <X>] 可选；空 = trusted-network
  # [--fallback-inmem] 可选；gRPC 不可达时降级 in-memory MemStore

# Build from source（contributor / 离线场景；v0.10.0 起已有公开 GHCR daemon 镜像
# docker pull ghcr.io/tajiaoyezi/contextforge-daemon:v0.10.0，默认 docker-compose 即拉它）
cd <contextforge-repo>
cargo build -p contextforge-core --release
go build -o contextforge ./cmd/contextforge
```

数据目录：`$CONTEXTFORGE_DATA_DIR` / 第 2 个 positional arg；包含 `workspaces.db / jobs.db / memory.db / eval.db / index/ Tantivy / imports/`；daemon 启动幂等 migrate（含 `0013_memory_items.sql` + `0014_eval_runs.sql`）。

---

## 附 B：环境变量速查（Console 侧）

| env | 必填？ | 默认 | 说明 |
|---|---|---|---|
| `CONSOLE_API_CORE_MODE` | 否 | `mock` | `mock` / `http` / `grpc`(NA) / `cli`(NA) |
| `CONSOLE_API_CORE_HTTP_BASE_URL` | http 模式必填 | — | `http://127.0.0.1:48181` 或 docker 内 `http://contextforge:48181` |
| `CONSOLE_API_CORE_HTTP_TIMEOUT` | 否 | `30s` | go time.Duration 格式 |
| `CONSOLE_API_CORE_AUTH_MODE` | 否 | `trusted-network` | `trusted-network`（默认匹配 ContextForge）/ `token` / `mtls`(NA) |
| `CONSOLE_API_CORE_AUTH_TOKEN` | token 模式必填 | — | Bearer token；ContextForge 端配 `--auth-token` 或 `CONTEXTFORGE_CONSOLEAPI_AUTH_TOKEN` |
| `CONSOLE_API_CORE_GRPC_ADDR` | 否 | — | gRPC 模式占位，v1.0 NA |
| `CONSOLE_API_CORE_MTLS_*` | 否 | — | mTLS 占位，v1.0 NA |

---

## 附 C：权威源 cross-ref

| 内容 | Console 侧 | ContextForge 侧 |
|---|---|---|
| Contract type 定义 | `console-api/internal/coreadapter/contractv1/*.go` | `internal/contractv1/contractv1.go`（cross-repo 镜像） |
| HTTPAdapter 实现 | `console-api/internal/coreadapter/http_adapter.go` | — |
| Conformance suite | `console-api/internal/coreadapter/conformance_test.go` | `test/conformance/*` |
| Router + middleware | — | `internal/consoleapi/router.go` |
| Handler shape | — | `internal/consoleapi/handlers.go` |
| Release evidence | — | `docs/releases/v0.7.0-evidence.md`（tag `748393f`） |
| Console smoke script | — | `scripts/console_smoke.sh`（v5；20-step REAL flow） |
