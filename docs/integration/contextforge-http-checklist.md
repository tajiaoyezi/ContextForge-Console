# ContextForge 联调 checklist

> **状态**：2026-05-24 — Console 侧 HTTPAdapter 全部就绪，等 ContextForge 团队实现 20 个 REST endpoint 后按本 checklist 顺序逐项验证 → 切 mock→http 上线。
>
> **owner 标记**：
> - **ContextForge 团队** = 实现真实 Core HTTP Server（提供 20 endpoint）
> - **主 Agent** = 本仓库 Claude Code agent（按本 checklist 执行验证 + 切配置 + 提 PR）
> - **用户** = 本仓库所有者（决定何时切上线 / 决定 break change 取舍）

---

## 0. 前置：ContextForge 团队交付确认

| # | 项 | owner | 说明 |
|---|---|---|---|
| 0.1 | 收到 ContextForge 团队"全部 endpoint 实现完成"信号 | 用户 → 主 Agent | 用户在对话中转达 |
| 0.2 | 拿到 Core HTTP Server `BASE_URL`（如 `http://core.contextforge.internal:8080`） | ContextForge 团队 | 写进 0.3 |
| 0.3 | 拿到 auth 信息（trusted-network 默认无需 token；token 模式需要 `CONSOLE_API_CORE_AUTH_TOKEN`） | ContextForge 团队 | trusted-network 是 v1.0 默认 |
| 0.4 | 确认 Core Contract version = `v1`（与 `console-api/internal/coreadapter/contractv1` 一致） | ContextForge 团队 | 不一致 → 协商 schema migration 路径，不要硬切 |

---

## 1. 20 个 REST endpoint 实现 + 应答契约对齐

> 主 Agent 在切 http 模式前**先单独 curl 测每个 endpoint**，再跑 conformance 全量。

### 1.1 Workspace（4）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| W1 | `GET` | `/v1/workspaces` | `[]contractv1.Workspace` |
| W2 | `GET` | `/v1/workspaces/{id}` | `contractv1.Workspace` / 404 → `ErrNotFound` |
| W3 | `POST` | `/v1/workspaces` | body=`WorkspaceCreate` → `contractv1.Workspace` |
| W4 | `PATCH` | `/v1/workspaces/{id}/config` | body=`{allowlist:[], denylist:[]}` → `contractv1.Workspace` |

### 1.2 IndexJob（4）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| J1 | `GET` | `/v1/index-jobs/{id}` | `contractv1.IndexJob` |
| J2 | `POST` | `/v1/index-jobs` | body=`{workspace_id: "..."}` → `contractv1.IndexJob` |
| J3 | `POST` | `/v1/index-jobs/{id}/cancel` | 200 / 409 终态 → `ErrConflict` |
| J4 | `GET` | `/v1/index-jobs?status=active` | `[]contractv1.IndexJob` |

### 1.3 Search（3）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| S1 | `POST` | `/v1/search` | body=`SearchRequest` → **`{result: SearchResult, trace: RetrievalTrace}` 复合对象**（注意：不是单一 `SearchResult`） |
| S2 | `GET` | `/v1/search/{queryID}/trace` | `RetrievalTrace` / 404 → `ErrTraceNotFound` |
| S3 | `GET` | `/v1/source-chunks/{id}` | `SourceChunk` |

### 1.4 Memory（5）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| M1 | `GET` | `/v1/memory?agent_id=&scope=&namespace=` | `[]MemoryItem`（三参数可选，缺则不过滤） |
| M2 | `GET` | `/v1/memory/{memoryID}` | `MemoryItem` |
| M3 | `POST` | `/v1/memory/{memoryID}/pin` | 200（无 body） |
| M4 | `POST` | `/v1/memory/{memoryID}/deprecate` | 200（无 body） |
| M5 | `POST` | `/v1/memory/{memoryID}/soft-delete` | 200（无 body） |

### 1.5 Eval（2）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| E1 | `GET` | `/v1/eval-runs/{id}` | `EvalRun` |
| E2 | `POST` | `/v1/eval-runs` | body=`EvalRunCreate` → `EvalRun` |

### 1.6 Observability + Health（2）
| # | Method | Path | 期望响应 |
|---|---|---|---|
| O1 | `GET` | `/v1/observability/events` | `[]ObservabilityEvent`（v1.0 是 batch poll，不是 SSE；SSE 桥接留 v1.x） |
| H1 | `GET` | `/v1/health` | `CoreHealth`（含 status + 各 chain 健康） |

### 1.7 错误码契约（横切全 20 endpoint）
| HTTP code | 期望 sentinel | 备注 |
|---|---|---|
| 200 | success | 正常路径 |
| 404 | `ErrNotFound` | 资源不存在 |
| 409 / 412 | `ErrConflict` | 状态冲突（如终态 cancel） |
| 5xx | `ErrCoreUnavailable` | Core 不可达 |
| 4xx 其他 | raw `HTTP {code}: {body}` | 客户端错（不被吞 sentinel） |

---

## 2. 主 Agent 切换流程

### 2.1 准备阶段（不影响线上）
- [ ] 主 Agent 拉 `chore/switch-core-http` worktree（按 AGENTS.md R1.1 主 repo 禁写）
- [ ] 主 Agent 在 `.env` 加：
  ```env
  CONSOLE_API_CORE_MODE=http
  CONSOLE_API_CORE_HTTP_BASE_URL=<step 0.2 拿到的 URL>
  CONSOLE_API_CORE_HTTP_TIMEOUT=30s          # 可选，默认 30s
  CONSOLE_API_CORE_AUTH_MODE=trusted-network # v1.0 默认；token 模式见 2.1.token
  ```
- [ ] **2.1.token**（仅当 ContextForge 选 token auth）：
  ```env
  CONSOLE_API_CORE_AUTH_MODE=token
  CONSOLE_API_CORE_AUTH_TOKEN=<step 0.3 拿到的 token>
  ```
- [ ] 主 Agent 注释掉原 `CONSOLE_API_CORE_MODE=mock`

### 2.2 端到端 smoke（curl 直打 Core）
> 在切 Console 之前直接 curl Core，先排除 Core 自身 bug。每条主 Agent 跑 + 截结果。
```bash
# Workspace
curl -sS $BASE_URL/v1/workspaces | jq '. | length'
curl -sS $BASE_URL/v1/workspaces/{id} | jq '.id'

# IndexJob
curl -sS $BASE_URL/v1/index-jobs?status=active | jq '. | length'

# Search
curl -sS -X POST $BASE_URL/v1/search -H 'Content-Type: application/json' \
  -d '{"query":"hello","workspace_id":"..."}' | jq '{result:.result,trace:.trace}'

# Memory
curl -sS $BASE_URL/v1/memory | jq '. | length'

# Eval
curl -sS $BASE_URL/v1/eval-runs/{id} | jq '.status'

# Observability
curl -sS $BASE_URL/v1/observability/events | jq '. | length'

# Health（必须最后过；五链路全 ok 才上）
curl -sS $BASE_URL/v1/health | jq '.'
```

### 2.3 Console 容器 smoke
- [ ] 主 Agent 跑 `docker compose up -d --build console-api`（重建拿新 env）
- [ ] 主 Agent 跑 `docker compose ps` 确认 console-api healthy
- [ ] 主 Agent 跑 `curl localhost:8080/api/health` 看 BFF 是否透传 Core 状态
- [ ] 主 Agent 跑 console-api 的 conformance suite：
  ```bash
  cd console-api && go test -v ./internal/coreadapter/... -run Conformance
  ```
  conformance 全过 = HTTPAdapter 与 MockAdapter 行为一致

### 2.4 Console Web 端验证
- [ ] 主 Agent `docker compose up -d --build console-web`
- [ ] 主 Agent chrome --headless 截 11 张 PNG（同 `_dispatch/2026-05-24/goal-4pr-walkthrough/` 路径），落 `_dispatch/<切换当日>/cf-http-walkthrough/`
- [ ] 主 Agent Read 截图验证：
  - **Topbar SsePill** 应显 **"SSE · 已连接"**（绿）—— 而非 mock 时的 "连接中"
  - **Sidebar CoreHealthCard** 应显 **"核心 · 正常"**（绿）+ 5 链路全 ok
  - **Dashboard 5 KPI / Recent jobs / Trend** 应有真数据，不是 mock fixture
- [ ] 主 Agent 手动 walkthrough（chrome 无法触发 ⌘K）：用户 ⌘K 弹 CmdK / 切 workspace / 触发一次 search

### 2.5 Rollback 预案（一旦 2.2/2.3/2.4 有任一失败）
- [ ] 主 Agent 立刻把 `.env` 改回 `CONSOLE_API_CORE_MODE=mock`
- [ ] 主 Agent 跑 `docker compose up -d --build console-api console-web` rebuild
- [ ] 主 Agent 整理失败现象 → 写到 `_dispatch/<日期>/cf-http-rollback-NN.md` 给 ContextForge 团队
- [ ] 主 Agent **不强推切换 PR**，等 ContextForge 修复后重跑 2.2

---

## 3. 切换 PR（绿后才提）
- [ ] 主 Agent 在 `chore/switch-core-http` worktree commit：
  ```
  chore: switch core adapter mock → http (ContextForge live)
  ```
- [ ] 主 Agent push + 开 PR，body 含：
  - 2.2 curl 输出截图
  - 2.3 conformance 跑过截图
  - 2.4 walkthrough PNG 路径
- [ ] CI pass → 用户 review approve → 主 Agent squash merge
- [ ] 主 Agent cleanup worktree → master pull → docker compose 重启确认

---

## 4. 已知偏差 / v1.x 留口

| 偏差 | 当前状态 | 上线策略 |
|---|---|---|
| **SSE 真实流** | `/v1/observability/events` v1.0 是 batch poll，前端 SsePill 仍用 EventSource 但 Core 不推送 → 前端会显 "连接中" 而非 "已连接" | ContextForge v1.x 若实现 SSE 推送，再开 chore PR 切 EventSource 真接；当前 "连接中" 是预期行为 |
| **mTLS auth** | `HTTPAdapter` `AuthMode=mtls` fail-loud 拒绝启动 | v1.x 实现；当前用 trusted-network 或 token |
| **GRPC adapter** | scaffold-only，所有方法 `ErrNotImplemented` | v1.x 启用；当前永远用 http |
| **CLI adapter** | 工厂返 `ErrNotImplemented` | v2 之前不做 |
| **Contract v2 升级** | `ContractVersion = "v1"` 写死 | 若 ContextForge 提 v2 → 走 contract migration ADR 路径，不要在 HTTPAdapter 里偷加 v2 分支 |

---

## 5. 联调期间沟通约定

| 场景 | owner | 通道 |
|---|---|---|
| ContextForge 完成 endpoint 实现 | ContextForge 团队 → 用户 | 用户在对话中转达主 Agent |
| 主 Agent 发现 endpoint 偏差 | 主 Agent → 用户 → ContextForge 团队 | 主 Agent 把偏差写进 `_dispatch/<日期>/cf-deviation-NN.md`，用户转发 |
| 决定是否上线 | 用户 | 主 Agent 不自决（涉及 ContextForge 真实流量切换） |
| 切换后回滚 | 主 Agent 自决（按 §2.5） | 不需等用户确认；事后告知 |

---

## 附：环境变量速查

| env | 必填？ | 默认 | 说明 |
|---|---|---|---|
| `CONSOLE_API_CORE_MODE` | 否 | `mock` | `mock` / `http` / `grpc`(NA) / `cli`(NA) |
| `CONSOLE_API_CORE_HTTP_BASE_URL` | http 模式必填 | — | ContextForge Core HTTP Server URL |
| `CONSOLE_API_CORE_HTTP_TIMEOUT` | 否 | `30s` | go time.Duration 格式 |
| `CONSOLE_API_CORE_AUTH_MODE` | 否 | `trusted-network` | `trusted-network` / `token` / `mtls`(NA) |
| `CONSOLE_API_CORE_AUTH_TOKEN` | token 模式必填 | — | Bearer token |
| `CONSOLE_API_CORE_GRPC_ADDR` | 否 | — | gRPC 模式占位，v1.0 NA |
| `CONSOLE_API_CORE_MTLS_*` | 否 | — | mTLS 占位，v1.0 NA |

---

## 附：sentinel error → HTTP code 映射表

| sentinel | HTTP | 谁返 |
|---|---|---|
| `ErrNotFound` | 404 | ContextForge |
| `ErrConflict` | 409 / 412 | ContextForge |
| `ErrCoreUnavailable` | 5xx | ContextForge / 网络 |
| `ErrTraceNotFound` | 404（专属 `/v1/search/{queryID}/trace`） | ContextForge |
| `ErrNotImplemented` | — | Console 工厂层（不上 wire） |

---

**完整 contract type 定义**：`console-api/internal/coreadapter/contractv1/*.go`
**HTTPAdapter 实现**：`console-api/internal/coreadapter/http_adapter.go`
**Conformance suite**：`console-api/internal/coreadapter/conformance_test.go`
