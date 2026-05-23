# Task `2.2`: `observability`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-22（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 由主 agent 与 owner 协商裁决落地）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 2 (`docs/specs/phases/phase-2-platform-baseline.md`)
**Dependencies**: Phase 1（task-1.2 coreadapter / task-1.3 console-api）；task-2.1（安全收敛——SSE 端点受 token 约束）

## 1. Background

D4 决策：v1.0 实时推送用 SSE。Phase 2 需建立 SSE 推送基础设施 + Core 健康检查，作为后续所有实时进度/日志/状态（Phase 3 任务进度、Phase 7 跨链路聚合）的地基；Core 健康检查是 R1/R5 异常流的前置依赖。

## 2. Goal

`console-api/internal/observability` 提供 SSE 推送基础设施（连接建立 + 事件分发，可接收 mock event）+ Core 健康检查；BFF 侧端点 ready，前端 Core health 页 UI 后置到 task-3.2（与 workspace 页一起做）。

## 3. Scope

### In Scope

- `console-api/internal/observability/` 新建包，含 4 个职责模块（同包，不同文件）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | SSE Hub | `sse_hub.go` | broadcaster pattern：客户端订阅 / 取消订阅 / `Publish(evt)` 广播；慢客户端 drop（chan 满即丢，防 slow consumer 拖死 hub）；并发用 `sync.RWMutex` 保护 client set |
  | SSE Handler | `sse_handler.go` | `GET /api/v1/events` Gin handler，Gin 原生 `c.Stream()` 长连接；订阅 Hub → 每收到 event JSON 编码写 SSE `data:` 行；客户端断开自动 Unsubscribe |
  | Health Probe | `health_probe.go` | goroutine 每 10s（env 可调）调 `coreadapter.Health(ctx)`，更新 in-memory `HealthState`；3 次连续失败（30s）→ status="offline"；恢复成功 → status="online" |
  | Health Handler | `health_handler.go` | `GET /api/v1/health/core` 返回当前 `HealthState` snapshot（status / last_success / last_error / updated_at）。**复用 task-1.3 `router.go:43` 已挂同路径**（task-1.3 实现为直读 `adapter.Health(ctx)`），本 task 实施时替换为 probe-based（读 in-memory `HealthState` 缓存），路径不变避免破坏 caller；属于 task-1.3 §10 下游影响"在骨架上挂载"授权范围。 |

- **Mock 事件源**（兑现 PRD AC1 "接收 mock event"）：Hub 启动后注册内部 `time.Ticker` 每 10s `Publish` 一条 `ObservabilityEvent{event_type:"mock-heartbeat", source:"observability", ...}`；真实 feature 事件源（jobs 进度 / search trace 等）由各 phase 自己接，本 task 不接。

- **装配点**：`internal/httpapi/router.go` `NewRouter()` 加 `hub *observability.Hub, probe *observability.HealthProbe` 参数，注册 `/api/v1/events` `/api/v1/health/core`（在 task-2.1 AuthMiddleware 之后）；`main.go` 启动时 `NewHub` + `NewHealthProbe` + go routine 跑 `probe.Run(ctx)`。

- Go 单测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC5。

### Out Of Scope

- 跨 5 链路（jobs/search/memory/eval/agent）状态/错误日志/指标聚合——见 task-7.2
- 从 Agent 回答下钻 retrieval trace / citation / source chunk——见 task-7.2
- 具体 feature 事件源（jobs 进度事件 / search trace 事件 / memory operation 事件 / eval status 事件）—— 由对应 phase task 实现 publish 端
- **前端 console-web Core health 页 UI 实装**——后置到 task-3.2（跟 workspace 页一起做），phase-2 §6 注明 BFF 兑现 / UI task-3.2 兑现
- Prometheus / OpenTelemetry metrics 端点（v1.x）
- 持久化 health history / event log（v1.x；当前 in-memory snapshot 满足 PRD AC2/AC3 "最近成功连接时间" 语义）
- SSE 客户端重连/断点续传协议（v1.x；v1.0 客户端断开重连即重新订阅，丢中间 event 可接受——非业务关键事件）

## 4. Users / Actors

- **前端 console-web Core health 页**（task-3.2 实装）：长连接订阅 `GET /api/v1/events`、轮询或 SSE 推 `GET /api/v1/health/core` 渲染连接状态 / 最近成功连接时间 / 错误原因 / 重试按钮。
- **后续 feature 模块**（jobs / search / memory / eval）：在业务关键点（job 状态变化 / search 完成 / memory 操作 / eval run 进度等）`hub.Publish(ObservabilityEvent)`，事件结构对齐 `contractv1.ObservabilityEvent` must-have 字段。
- **本地开发者**（PRD 主要用户）：浏览器 Network 看 SSE event stream / Core health 页排查 Core 离线问题。

## 5. Behavior Contract

SSE 连接建立/断开/重连；事件分发契约（event_type/severity/source/timestamp 等，对齐 `ObservabilityEvent` must-have 字段）；Core 健康检查的在线/离线/最近成功连接时间/错误原因输出。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D4 + §Technical Approach（ObservabilityEvent / CoreHealth must-have 字段）+ §User Flow 异常流（Core 不可达）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4 协议接口：SSE）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1：健康检查经 adapter 探 Core）
- `docs/specs/tasks/task-1.2-coreadapter.md` + `docs/specs/tasks/task-2.1-security.md`（上游：Contract v1 + 安全收敛）
- 对应 BDD：`test/features/observability.feature`

### 5.2 Imports

- **Go 标准库**：`context`、`encoding/json`、`net/http`、`sync`、`time`
- **已有第三方**（task-1.3 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`
- **Console 内部**：
  - `internal/coreadapter`（健康探针经 `adapter.Health(ctx)` 调 Core）
  - `internal/coreadapter/contractv1`（`ObservabilityEvent` / `CoreHealth` struct）
  - `internal/security`（SSE 与 health 端点挂在 `/api/v1/*` 受 `AuthMiddleware` 保护）
- **不引入**：
  - `r3labs/sse` / 类似 SSE 库（Gin 原生 `c.Stream()` 支持 SSE，已足够）
  - 任何 pub/sub 库（`nats.go` / `redis pubsub` 等）—— 单进程内 broadcast 用 `sync.RWMutex` + chan 简单实现

> 本 task 无新第三方依赖；如实施时发现需新增 → 写 `NEEDS-DEP-task-2.2.md` 走 R7。

### 5.3 函数签名

**包内核心类型 + 8 个函数**（精确签名由实施 agent 在 RED 阶段按本骨架落地）：

```go
package observability

import (
    "context"
    "sync"
    "time"
    "github.com/gin-gonic/gin"
    "<module-path>/console-api/internal/coreadapter"
    "<module-path>/console-api/internal/coreadapter/contractv1"
)

// ────────── SSE Hub ──────────

// Hub SSE 连接管理 — broadcaster
type Hub struct {
    mu      sync.RWMutex
    clients map[*Client]struct{}
    closed  chan struct{}
}

// Client 单个 SSE 订阅者
type Client struct {
    Send chan contractv1.ObservabilityEvent
    Done chan struct{}
}

// NewHub 建 hub，启动内部 mock-heartbeat ticker goroutine（10s 一次，AC1 兜底事件源）
//   - ctx Done 时清理所有客户端 + 停 ticker
func NewHub(ctx context.Context) *Hub

// Subscribe 客户端订阅（SSE handler 调用），返回 Client（Send chan 容量 32）
func (h *Hub) Subscribe() *Client

// Unsubscribe 取消订阅（客户端断开时调用）
func (h *Hub) Unsubscribe(c *Client)

// Publish 业务模块 publish event 到所有订阅者
//   - 非阻塞：满 channel 的客户端被 drop（防 slow client 拖死 hub）
//   - drop 时记日志（不返 error，因为 Publish 是 best-effort 推送）
func (h *Hub) Publish(evt contractv1.ObservabilityEvent)

// SSEHandler Gin handler，长连接订阅
//   - 客户端连上后接收所有后续 event（JSON 编码 SSE data: 行）
//   - 客户端断开自动 Unsubscribe 清理
//   - 写入失败/超时即关闭
func SSEHandler(h *Hub) gin.HandlerFunc

// ────────── Health Probe ──────────

// HealthState Core 健康状态（in-memory）
type HealthState struct {
    mu          sync.RWMutex
    Status      string    `json:"status"`        // "online" / "offline" / "unknown"
    LastSuccess time.Time `json:"last_success"`  // 最近一次成功探测时间（持久于 offline 期）
    LastError   string    `json:"last_error"`    // 最近一次探测失败原因（offline 时填）
    UpdatedAt   time.Time `json:"updated_at"`    // snapshot 取值时间
}

// HealthProbe 定期探针
type HealthProbe struct {
    adapter          coreadapter.CoreAdapter
    state            *HealthState
    interval         time.Duration // 默认 10s；env CONSOLE_API_HEALTH_PROBE_INTERVAL
    offlineThreshold int           // 默认 3 次连续失败 → offline；env CONSOLE_API_HEALTH_OFFLINE_THRESHOLD
}

// NewHealthProbe 建探针；adapter 由 main.go 注入（task-1.2 Mock 或 task-7.1 真实）
func NewHealthProbe(adapter coreadapter.CoreAdapter, interval time.Duration, offlineThreshold int) *HealthProbe

// Run 启动探针主循环（阻塞，由 main.go 在 goroutine 起；ctx Done 时退出）
func (p *HealthProbe) Run(ctx context.Context)

// Snapshot 取当前健康状态（深拷贝，不带 mutex）
func (p *HealthProbe) Snapshot() HealthState

// HealthHandler Gin handler，返回当前 snapshot JSON
func HealthHandler(p *HealthProbe) gin.HandlerFunc
```

**装配点改动**（修改 task-1.3 + task-2.1 已挂载的 `internal/httpapi/router.go`）：

```go
// 在 task-2.1 改造基础上再加 hub + probe 参数：
func NewRouter(
    adapter coreadapter.CoreAdapter,
    secCfg *security.Config,
    token string,
    hub *observability.Hub,
    probe *observability.HealthProbe,
) *gin.Engine {
    // ...task-2.1 同款 middleware 链...

    api := r.Group("/api/v1")
    api.Use(security.AuthMiddleware(secCfg, token))
    api.Use(security.ReadonlyMiddleware(secCfg))

    api.GET("/events", observability.SSEHandler(hub))
    api.GET("/health/core", observability.HealthHandler(probe))  // 复用 task-1.3 router.go:43 已挂路径，替换 handler 为 probe-based

    return r
}
```

`cmd/console-api/main.go`：
```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
hub := observability.NewHub(ctx)
probe := observability.NewHealthProbe(adapter, 10*time.Second, 3)
go probe.Run(ctx)
router := NewRouter(adapter, secCfg, token, hub, probe)
```

> **R5 边界注**：本节扩展 `NewRouter` 函数签名同 task-2.1 同款理由（task-1.3 §10 明确"Phase 2 在骨架上挂载"），合规。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Decisions Log D4 / Phase 2 验收): SSE 连接可建立并接收 mock event（事件结构对齐 `ObservabilityEvent` must-have 字段）
- [ ] **AC2** (PRD §Implementation Phases · Phase 2 验收 / §User Flow 异常流): Core health 页能展示连接状态、最近成功连接时间、错误原因（**Phase 2 兑现 BFF 端点 `/api/v1/health/core` 数据；前端 UI 后置到 task-3.2**）
- [ ] **AC3** (PRD §User Flow 异常流): Core 不可达时健康检查标记离线并保留最近成功连接时间 + 重试入口（已缓存只读数据仍可浏览）
- [ ] **AC4** (PRD §Decisions Log D4): 实时通道为 SSE（单向服务端推送），非 WebSocket（v1.0 默认协议）
- [ ] **AC5** (PRD §Decisions Log D1): 健康检查经 `internal/coreadapter` 探测 Core，不直连 Core 内部

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-2.2.1 | TEST-2.2.1 | - | unit-test | Done |
| AC2 | SCEN-2.2.2 | TEST-2.2.2 | - | unit-test | Done |
| AC3 | SCEN-2.2.3 | TEST-2.2.3 | - | unit-test | Done |
| AC4 | SCEN-2.2.4 | TEST-2.2.4 | - | unit-test | Done |
| AC5 | SCEN-2.2.5 | TEST-2.2.5 | - | unit-test | Done |

## 8. Risks

- **R1 / R5**（Contract 漂移 / 任务状态一致性）：健康检查是 reconcile 与异常流的前置；事件结构贴 must-have 字段。
- **R7**（Core 可视化字段不足）：`ObservabilityEvent` / `CoreHealth` 字段缺失须优雅降级 + 标注"Core 未提供"（task-1.2 `contractv1.FieldAvailability` 已留契约位）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - 新增 `console-api/internal/observability/sse_hub.go`（Hub broadcaster + 10s mock-heartbeat ticker + WithTickerInterval Test API + chan 满 drop + ctx.Done 清理）
  - 新增 `console-api/internal/observability/sse_handler.go`（Gin handler + Content-Type/Cache-Control/Connection/X-Accel-Buffering header + c.Stream 长连接 + SSE `data:` 行 + defer Unsubscribe）
  - 新增 `console-api/internal/observability/health_probe.go`（HealthState 4 字段 / HealthProbe / NewHealthProbe / Run 主循环 / Step 单步公开供单测 / Snapshot 值拷贝；状态机：err nil → online + LastSuccess + 清 LastError + fails=0；err → fails++ + LastError；fails ≥ threshold → offline + LastSuccess 持久）
  - 新增 `console-api/internal/observability/health_handler.go`（c.JSON(200, Snapshot)；offline 仍返 200，PRD R5 异常流"已缓存只读数据仍可浏览"语义）
  - 新增 `console-api/internal/observability/observability_test.go`（5 个 SCEN/TEST 覆盖 AC1-AC5；sseRecorder 包装 *httptest.ResponseRecorder 实现 http.CloseNotifier 绕开 Gin v1.12 c.Stream type-assert panic）
  - 修改 `console-api/internal/httpapi/router.go` `NewRouter(adapter, secCfg, token)` → `NewRouter(adapter, secCfg, token, hub, probe)`（spec §5.3 R5 边界注 task-2.2 §3 装配点修改授权）；新增 `GET /api/v1/events` 挂 `observability.SSEHandler(hub)`；`GET /api/v1/health/core` handler 从 task-1.3 直读 adapter.Health 替换为 `observability.HealthHandler(probe)`（路径不变避免破坏 caller）
  - 修改 `console-api/cmd/console-api/main.go` 在 task-2.1 启动序后加 `ctx, cancel := context.WithCancel(Background)` + `hub := observability.NewHub(ctx)` + `probe := observability.NewHealthProbe(adapter, 10*time.Second, 3)` + `go probe.Run(ctx)`；保留 task-2.1 `listening on <bind addr>` stdout 日志（phase-2 §6 smoke 依赖）
  - 修改 `console-api/internal/httpapi/router_test.go` 适配新装配（newTestRouter 内建 hub 1h ticker + probe 1h interval + Step prime；TEST-1.3.3 响应 HealthState；TEST-1.3.4 路由数 4；TEST-1.3.5 spy.healthCalls 来自 prime 而非 handler）
- **commit 列表**：
  - `72c2021` test(observability): 加 TEST-2.2.1~2.2.5 RED 覆盖 AC1-AC5 + §5.3 9 函数签名骨架
  - `bc17208` feat(observability): 实现 §5.3 9 函数 + 4 模块 覆盖 AC1-AC5 全绿
  - `77a0d14` refactor(httpapi,main): NewRouter 二次扩 hub/probe + main.go 装配 NewHub/NewHealthProbe + ctx 生命周期
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — console-api go mod download + console-web pnpm install 全过）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + tsc --noEmit 全过）
  - unit-test: ✅ 24 passed / 0 failed（bash tools/s2v-unit-test.sh — console-api 7 包 24 top-level tests + console-web 4 文件 7 tests + tooling self-test 10；task-1.x + task-2.1 单测无回归）
- **剩余风险 / 未做项**：
  - 具体 feature 事件源（jobs 进度 / search trace / memory operation / eval status）publish 端由各 phase task 自接（task-3.1 / 4.1 / 5.1 / 6.1）— 本 task 只提供 mock-heartbeat 兜底 + Hub 基础设施
  - 跨 5 链路（jobs/search/memory/eval/agent）状态/错误日志/指标聚合后置 task-7.2
  - Prometheus / OpenTelemetry metrics 端点后置 v1.x（PRD §字段分级未列入 v1.0）
  - SSE 客户端重连/断点续传协议后置 v1.x（v1.0 客户端断开重连即重新订阅，丢中间 event 可接受 — 非业务关键事件）
  - 前端 console-web Core health 页 UI 实装后置 task-3.2（跟 workspace 页一起做）；phase-2 §6 兑现 BFF 端点 `/api/v1/health/core`
  - 持久化 health history / event log 后置 v1.x（当前 in-memory snapshot 满足 PRD AC2/AC3 "最近成功连接时间" 语义）
- **下游 task 影响**：
  - task-3.2 console-web Core health 页 UI 实装：消费 `GET /api/v1/health/core` BFF 端点（响应是 `observability.HealthState`，含 status / last_success / last_error / updated_at 4 字段）+ `GET /api/v1/events` SSE 流（接 EventSource onmessage，自动解析 `data:` 行 JSON 为 `contractv1.ObservabilityEvent`）
  - 后续所有需 publish event 的 feature 模块（jobs / search / memory / eval / agent）：在业务关键点（job 状态变化 / search 完成 / memory 操作 / eval run 进度等）注入 `*observability.Hub` 并调 `hub.Publish(contractv1.ObservabilityEvent{...})` — 事件结构对齐 `contractv1.ObservabilityEvent` must-have 字段
  - task-7.1 真实 HTTP/gRPC/CLI Adapter 替换 Mock：probe 经依赖注入 `coreadapter.CoreAdapter` 接口探 Core，自动适配，无需改 probe / handler 代码
  - phase-2 §6 端到端 smoke：AC-P2-6（SSE 收 mock-heartbeat）+ AC-P2-7（BFF /api/v1/health/core 200）由本 task 兑现，主 agent merge 前在主 repo 跑全套验证
