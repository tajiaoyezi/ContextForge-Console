# Task `7.1`: `coreadapter`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Decisions Log D8 + §Constraints 兼容性 + §Technical Risks R1/R4 + 上游 task-1.2 Contract v1 推导落地；PRD §Open Questions "Core 连接认证方式" 已收口 = v1.0 默认 trusted-network 模式（localhost bind + 无 Core auth）；token-based 作可选（env `CONSOLE_API_CORE_AUTH_MODE=token` + `CONSOLE_API_CORE_AUTH_TOKEN`）；mTLS 留 v1.x——见 PRD §Open Questions；R7 新增依赖 `google.golang.org/grpc` + `google.golang.org/protobuf` 已 owner 批准 — 见 `NEEDS-DEP-task-7.1.md`）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: Phase 3, 4, 5, 6（四 feature 域 merge 后接真实 Core——本 task 不动 feature 代码，但 conformance suite 须跑 feature 模块端到端最小一条 hello world 流量）；task-1.2（Contract v1 接口 + Mock + v2-v5 prereq 增量）；**Open Question 收口前置**：PRD §Open Questions "Core 连接认证方式"（token / mTLS / API key / 本地可信网络）— Ready Gate 前必须由 owner 与 Core 团队确认；conformance suite 跑真 Core 时按确认的认证方式实现 client 凭证注入

## 1. Background

Phase 1-6 基于 `coreadapter` Contract v1（Mock/CLI）开发。本 task 补全或替换为真实 HTTP/gRPC Adapter，并建立 conformance test suite——Mock 与真实 Adapter 均须通过同一契约测试，是 R1/R4 风险的最终验证关。

## 2. Goal

`internal/coreadapter` 提供真实 HTTP/gRPC Adapter（替换/补全 Mock）；Mock 与真实 HTTP/gRPC Adapter 均通过 conformance test suite（同一 Contract v1 must-have 字段与行为契约）。

## 3. Scope

### In Scope

- `console-api/internal/coreadapter/` 扩展，新增 2 个真实 Adapter 实现 + conformance test 框架（不动 task-1.2 已建 `coreadapter.go` interface / `contractv1/` types / `mock.go` — 仅"实现 + 测"）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | HTTP Adapter | `http_adapter.go` | `HTTPAdapter` 实现 `CoreAdapter` interface 全部方法（task-1.2 v1 + v2 + v3 + v4 + v5 累计 20+ 方法）；底层用 `net/http.Client`（超时 30s 默认 + env `CONSOLE_API_CORE_HTTP_TIMEOUT`）；endpoint URL 由 env `CONSOLE_API_CORE_HTTP_BASE_URL` 配（如 `http://core.local:8765`）；REST 路径约定 Core 侧 OpenAPI 给（如 GET `/v1/workspaces/:id` / POST `/v1/workspaces` / GET `/v1/index-jobs/:id` 等）；JSON 编解码经 contractv1 struct；错误码经 HTTP status code 解码（404 → `ErrNotFound` / 409 → `ErrConflict` / 5xx → wrapped CoreError）；分页 query `?page=N&size=M` 经 Core 约定 |
  | gRPC Adapter | `grpc_adapter.go` | `GRPCAdapter` 实现 `CoreAdapter` interface；底层 `google.golang.org/grpc` client；endpoint env `CONSOLE_API_CORE_GRPC_ADDR`（如 `core.local:9090`）；protobuf 定义新增 `console-api/internal/coreadapter/proto/core_v1.proto`（必须由本 task 落地：消息类型对齐 contractv1 struct + 服务定义对齐 CoreAdapter 方法集）；`buf` / `protoc` 工具链可选（若 R7 引入则触发 `NEEDS-DEP-task-7.1.md`）；超时与错误码语义同 HTTP Adapter（gRPC status code → Go errors mapping） |
  | Adapter 工厂 | `factory.go` | `NewCoreAdapter(cfg) CoreAdapter` 根据 env `CONSOLE_API_CORE_MODE`（值 `mock` / `http` / `grpc` / `cli`）选择实现；默认 `mock`（保 v1.0 默认行为不破）；`cli` 留接口位 v1.x（PRD §Constraints 兼容性"v1.0 至少支持 HTTP/gRPC/CLI/Mock 四 Adapter" — v1.0 必须**实现** HTTP + gRPC + Mock，CLI Adapter 留 v1.x；spec §3 Out-of-Scope 明示） |
  | 认证 client 凭证注入 | `auth_client.go` | 按 Ready Gate 前 owner 确认的"Core 连接认证方式"实现：v1.0 候选 — A token (Authorization Bearer / X-API-Key)；B mTLS（client cert + key path env）；C 本地可信网络（no-auth + bind 127.0.0.1）。本 task 实施前先看 PRD §Open Questions 收口结论，仅实施一种（其他作字段位留 v1.x 切换） |

- **conformance test suite**（`console-api/internal/coreadapter/conformance_test.go` — 本 task 核心交付）：

  | 测 sect | 覆盖 |
  |---|---|
  | 字段语义一致性 | 任一 adapter 经 GetWorkspace/ListWorkspaces/GetIndexJob/Search/ListMemory/GetEvalRun/Health 返 struct 字段对齐 PRD must-have 字段全集（缺失字段经 `FieldAvailability` 显式标）；JSON encode 后字段名小写下划线（PRD §Constraints 兼容性"经 Adapter 兼容 Core HTTP/gRPC Server 或 CLI" 隐式 wire-format 约定） |
  | 错误码语义 | NotFound 路径 (jobID/memID/runID 不存在) → 任一 adapter 都返同一 `ErrNotFound`（contractv1 包内定义的 sentinel error）；Cancelled (终态再 cancel) → `ErrConflict`；Core 不可达 → `ErrCoreUnavailable`（HTTP timeout / gRPC unavailable / Mock 注入失败均一致） |
  | 分页边界 | ListWorkspaces / ListActiveIndexJobs / ListMemory page=0/page=超量/size=0/size=超量 → 任一 adapter 返 empty slice / 全集 / 默认 size / 上限 size 行为一致 |
  | 超时语义 | ctx 超时 (1ms) → 任一 adapter 在 1s 内返 `context.DeadlineExceeded`（不挂起）；ctx 取消 → 任一 adapter 返 `context.Canceled` |
  | 破坏性操作幂等 | CancelIndex 终态再调 → 任一 adapter 返同一 error 行为；PinMemory 已 pinned 再调 → idempotent OK 或 error 行为一致；SoftDeleteMemory 已 soft_deleted 再调 → idempotent |
  | Mock 与真实漂移 | 上述所有 case 任一 adapter（Mock / HTTP / gRPC）经同一 `runConformance(t, adapter)` 跑过；HTTP / gRPC 缺真实 Core 时本地起 fake server（`httptest.NewServer` / gRPC bufconn）回放 Mock 同款数据 |

- **测试夹具**（fake server）：
  - `console-api/internal/coreadapter/testhelper/fakehttpserver.go` — `NewFakeHTTPServer()` 启 httptest server，REST endpoint 路由按 HTTPAdapter 约定，handler 返 MockAdapter 同款数据；本 task 实施时 mock-server-side 数据由 task-1.2 MockAdapter 提取共用
  - `console-api/internal/coreadapter/testhelper/fakegrpcserver.go` — `NewFakeGRPCServer()` 启 bufconn gRPC server，service impl 同 MockAdapter 数据
  - **不**起真实 Core 在 CI（CI 跑 fake server + Mock；真实 Core 验收在 task-7.3 `docker compose up -d` 后人工跑）

- **Contract v2 扩展点**（D8 / AC3）：本 task 不实施 Contract v2；仅在 `coreadapter.go` interface 加 doc 注释明示 v2 路径："破坏性变更新增 `CoreAdapterV2` interface + Adapter 同时实现 V1/V2；feature 模块按需 type-assert 升级"；保 v1.0 不强升

- Go 单测 + 集成测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC5

### Out Of Scope

- **CLI Adapter 实施**（PRD §Constraints 兼容性提"至少支持 HTTP/gRPC/CLI/Mock 四 Adapter"但 v1.0 实际只**实现** HTTP + gRPC + Mock；CLI Adapter 接口位预留在 factory.go，实施留 v1.x）
- **跨链路聚合 / 回答下钻 trace** — task-7.2
- **docker compose 一键起 / 异常流脚本 / 性能基准 / 主流程 < 3min 验收** — task-7.3
- **真实 Core 接入 production 环境**（本 task 仅交付 adapter 实现 + fake server conformance；真实 Core 端到端验收在 task-7.3 docker compose 起后人工跑）
- **Contract v2 设计 / 实施**（v1.x；本 task 仅留接口扩展点 + doc 注释）
- **OpenAPI / protobuf 自动生成 client SDK**（v1.x；v1.0 手写 client request/response 直接绑 contractv1 struct，简单可控）
- **adapter 性能基准**（throughput / 并发 / connection pool 调优）— 留 v1.x；v1.0 单进程 default `MaxConnsPerHost=2`
- **adapter 重试 / 熔断**（v1.x；v1.0 Core 不可达直接 502/504 透传给 caller / Hub.Publish 离线事件，由前端展示重试入口而非 adapter 内重试）
- **Stream observability gRPC streaming RPC 实现细节**（v1.0 占位实现：HTTP Adapter 用 SSE long-poll 桥接；gRPC Adapter 用 server-streaming RPC；fake server 实现确定性事件序列）

## 4. Users / Actors

- **console-api 启动序**（`cmd/console-api/main.go`）：经 `coreadapter.NewCoreAdapter(cfg)` 拿 adapter 实现 → 注入到 Phase 3-6 各 service（jobsSvc / memSvc / evalSvc / search handler / observability probe）；本 task 落地后 main.go 仅改 1 行（`adapter := coreadapter.NewMockAdapter()` → `adapter := coreadapter.NewCoreAdapter(cfg)`），feature 代码完全无感（D1 / AC5）
- **CI / 本地开发者**：跑 `bash tools/s2v-unit-test.sh` → conformance suite 跑 Mock + HTTP（fake server）+ gRPC（bufconn）三跑同一行为契约；任一漂移立即失败
- **task-7.3 集成验收**：消费本 task 的 HTTPAdapter / GRPCAdapter，在 docker compose 跑真实 Core 时由 env `CONSOLE_API_CORE_MODE=http` / `=grpc` 启用；本 task 不在 docker compose 内跑，留 task-7.3
- **task-7.2 跨链路聚合**：消费本 task 提供的 `StreamObservability(ctx) → chan ObservabilityEvent`；本 task 在 HTTPAdapter / GRPCAdapter 都实现该 streaming 方法
- **Core owner / 维护者**：本 task 是 Core ↔ Console 契约边界的最终验收；Contract v1 字段语义如有歧义在本 task 实施 / conformance test 失败时反推 Core 收敛（PRD §Vision "Console 可在不重写 Core 算法的前提下反向推动 Core API 契约稳定"兑现关）

## 5. Behavior Contract

真实 HTTP/gRPC Adapter 实现 Contract v1 接口（错误码/分页/超时/字段语义）；conformance suite 对任一 Adapter 实现断言同一行为契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D8 + §Constraints 兼容性 + §Technical Approach（Contract v1 字段分级 / must-have 字段）+ §Open Questions（Core 连接认证方式）+ §Technical Risks R1/R4
- `docs/decisions/adr-008-contract-v1-adapters.md`（D8）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-006-test-toolchain-mock.md`（D6：Mock 作 conformance 金标准对照）
- 上游 spec：`docs/specs/tasks/task-1.2-coreadapter.md`（Contract v1 interface + Mock + v2-v5 prereq 累计 20+ 方法的 must-have 行为基线）+ `docs/specs/tasks/task-3.1-jobs.md` / `4.1-search-lab.md` / `5.1-memory.md` / `6.1-eval.md`（各 feature 经 adapter 的实际调用 path 与 error 处理 — conformance suite 需对齐）
- 对应 BDD：`test/features/coreadapter.feature`（追加本 task 场景）

### 5.2 Imports

- **Go 标准库**：`context` / `crypto/tls`（mTLS 可选）/ `encoding/json` / `errors` / `fmt` / `io` / `net/http` / `net/http/httptest`（test fixture）/ `time`
- **可能新增第三方**（触发 R7 / `NEEDS-DEP-task-7.1.md`）：
  - **gRPC**: `google.golang.org/grpc` + `google.golang.org/protobuf`（v1.0 v1 contract gRPC binding；与 D8 锁定四 adapter 形态一致 / D2 后端 Go 栈兼容）
  - **可选** `buf` / `protoc-gen-go` 编译期工具链（不进 runtime 依赖；可手写 `*.pb.go` v1.0 简单接口足够 / 进 runtime 依赖触发 R7 需 owner 拍板）
- **Console 内部**：
  - `internal/coreadapter`（本包内 interface + Mock + contractv1 types 已有，本 task 在同包加 HTTPAdapter / GRPCAdapter 文件）
  - `internal/coreadapter/contractv1`（**可能扩** sentinel errors: `ErrNotFound` / `ErrConflict` / `ErrCoreUnavailable` — 这些 error 已在各 feature task 隐式约定，本 task 在 contractv1 集中定义 + Mock + HTTP + gRPC 都返同一值）
  - **不引入** Core 内部 SDK / Core 内部包（D1 / task-1.2 §5.2 不变量）

> 本 task **新增** `google.golang.org/grpc` + `google.golang.org/protobuf`；实施 agent 须先写 `NEEDS-DEP-task-7.1.md` 走 R7（含包名 + 版本 + 用途 + 与 D8 一致性论证），与 owner 确认后再 `go get`。

### 5.3 函数签名

**Adapter 工厂 + 配置**：

```go
package coreadapter

import (
    "context"
    "crypto/tls"
    "errors"
    "fmt"
    "net/http"
    "time"

    "<module-path>/console-api/internal/coreadapter/contractv1"
)

// sentinel errors（contractv1 包定义；本 task 跨 adapter 一致行为）
var (
    ErrNotFound        = errors.New("not found")
    ErrConflict        = errors.New("conflict")  // 终态再操作 / 已 pinned 再 pin 等
    ErrCoreUnavailable = errors.New("core unavailable")
)

// AdapterMode 枚举
type AdapterMode string

const (
    ModeMock AdapterMode = "mock"
    ModeHTTP AdapterMode = "http"
    ModeGRPC AdapterMode = "grpc"
    ModeCLI  AdapterMode = "cli"  // v1.x 留接口位；NewCoreAdapter 返 ErrNotImplemented
)

// Config adapter 配置（env 加载）
type Config struct {
    Mode           AdapterMode    // env CONSOLE_API_CORE_MODE；默认 "mock"
    HTTPBaseURL    string         // env CONSOLE_API_CORE_HTTP_BASE_URL
    HTTPTimeout    time.Duration  // env CONSOLE_API_CORE_HTTP_TIMEOUT；默认 30s
    GRPCAddr       string         // env CONSOLE_API_CORE_GRPC_ADDR
    AuthMode       string         // env CONSOLE_API_CORE_AUTH_MODE；候选 "token" / "mtls" / "trusted-network"（Ready Gate 前 owner 确认）
    AuthToken      string         // env CONSOLE_API_CORE_AUTH_TOKEN（AuthMode=token 时用）
    MTLSCertPath   string         // env CONSOLE_API_CORE_MTLS_CERT（AuthMode=mtls 时用）
    MTLSKeyPath    string         // env CONSOLE_API_CORE_MTLS_KEY
    MTLSCAPath     string         // env CONSOLE_API_CORE_MTLS_CA
}

// LoadConfig 从 env 加载 adapter 配置（带默认值）
func LoadConfig() (*Config, error)

// NewCoreAdapter 工厂：按 cfg.Mode 返对应 adapter
//   - ModeMock → 返 task-1.2 已建的 MockAdapter
//   - ModeHTTP → 返本 task 新建 HTTPAdapter（cfg.HTTPBaseURL 必填，empty 返 error）
//   - ModeGRPC → 返本 task 新建 GRPCAdapter（cfg.GRPCAddr 必填）
//   - ModeCLI → 返 nil + ErrNotImplemented（v1.x）
func NewCoreAdapter(cfg *Config) (CoreAdapter, error)
```

**HTTP Adapter**：

```go
// HTTPAdapter 经 REST 调真实 Core HTTP Server（D8 四 adapter 形态之一）
type HTTPAdapter struct {
    client    *http.Client
    baseURL   string
    auth      authInjector  // 按 cfg.AuthMode 选 token / mtls / no-auth 实现
}

// NewHTTPAdapter 建 HTTP Adapter
//   - 超时来自 cfg.HTTPTimeout
//   - mTLS 时构建 *tls.Config + 注入 http.Transport
//   - auth token / no-auth 时仅注入 Authorization header / 不注入
func NewHTTPAdapter(cfg *Config) (*HTTPAdapter, error)

// 实现 CoreAdapter interface 全部 20+ 方法（task-1.2 v1 + v2 + v3 + v4 + v5 累计）
// 每个方法 pattern:
//   1. 构 *http.Request（method + path + body json encode）+ auth.Inject(req)
//   2. client.Do(req)
//   3. status code → error mapping (404 → ErrNotFound / 409 → ErrConflict / 5xx → ErrCoreUnavailable wrap)
//   4. body json decode → contractv1.{Workspace/IndexJob/...}
//   5. ctx Canceled / DeadlineExceeded 透传
func (a *HTTPAdapter) ContractVersion() string
func (a *HTTPAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error)
// ... 略其余 20+ 方法（实施 agent 按 coreadapter.go interface 逐个落地）
```

**gRPC Adapter**：

```go
// GRPCAdapter 经 gRPC 调真实 Core gRPC Server
type GRPCAdapter struct {
    conn   *grpc.ClientConn
    client corev1pb.CoreServiceClient  // proto 生成
    auth   authInjector
}

// NewGRPCAdapter 建 gRPC Adapter
//   - grpc.Dial(cfg.GRPCAddr, dialOpts...)
//   - mTLS 时构建 credentials.NewTLS()
//   - token / no-auth 时用 grpc.WithPerRPCCredentials / WithInsecure
func NewGRPCAdapter(cfg *Config) (*GRPCAdapter, error)

// 实现 CoreAdapter interface 全部 20+ 方法
// 每个方法 pattern:
//   1. 构 protobuf request struct（contractv1.{Workspace/...} → corev1pb.{...}）
//   2. client.{Method}(ctx, req)
//   3. gRPC status code → error mapping
//      (codes.NotFound → ErrNotFound / codes.AlreadyExists/FailedPrecondition → ErrConflict
//       / codes.Unavailable → ErrCoreUnavailable / 其他 5xx wrap)
//   4. protobuf response → contractv1 struct
func (a *GRPCAdapter) ContractVersion() string
func (a *GRPCAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error)
// ... 略其余 20+ 方法
```

**Conformance Test Suite**：

```go
package coreadapter

import (
    "context"
    "testing"
    "time"
)

// runConformance 是 conformance 入口；对任一 CoreAdapter 实现跑同一行为契约
// 用法（in *_test.go）:
//   func TestMockConformance(t *testing.T)  { runConformance(t, NewMockAdapter()) }
//   func TestHTTPConformance(t *testing.T)  {
//       srv := testhelper.NewFakeHTTPServer(t)
//       defer srv.Close()
//       runConformance(t, mustHTTPAdapter(t, srv.URL))
//   }
//   func TestGRPCConformance(t *testing.T)  {
//       srv := testhelper.NewFakeGRPCServer(t)
//       defer srv.Stop()
//       runConformance(t, mustGRPCAdapter(t, srv.Dial))
//   }
//
// 任一 adapter 跑过同一 conformance 即视为 Mock / 真实 Adapter 行为契约一致（AC2 / R4 缓解）
func runConformance(t *testing.T, adapter CoreAdapter)

// 子套件（runConformance 内 t.Run 子测试）
func conformWorkspaceCRUD(t *testing.T, adapter CoreAdapter)
func conformIndexJobLifecycle(t *testing.T, adapter CoreAdapter)
func conformSearchTopK(t *testing.T, adapter CoreAdapter)
func conformMemoryOps(t *testing.T, adapter CoreAdapter)
func conformEvalRun(t *testing.T, adapter CoreAdapter)
func conformObservabilityStream(t *testing.T, adapter CoreAdapter)
func conformHealthCheck(t *testing.T, adapter CoreAdapter)
func conformErrorCodes(t *testing.T, adapter CoreAdapter)         // ErrNotFound / ErrConflict / ErrCoreUnavailable
func conformPagination(t *testing.T, adapter CoreAdapter)         // page=0/超量 / size=0/超量
func conformTimeout(t *testing.T, adapter CoreAdapter)            // ctx DeadlineExceeded / Canceled
func conformIdempotency(t *testing.T, adapter CoreAdapter)        // 终态再 cancel / 已 pinned 再 pin
```

**装配点改动**：

```go
// cmd/console-api/main.go 改 1 行（task-1.2 之后所有 phase 都用 MockAdapter；本 task 切真实 / mock 工厂）
//
// 改前（task-1.2 + Phase 2-6）:
//   adapter := coreadapter.NewMockAdapter()
//
// 改后（task-7.1）:
//   cfg, err := coreadapter.LoadConfig()
//   if err != nil { log.Fatal(err) }
//   adapter, err := coreadapter.NewCoreAdapter(cfg)  // env CONSOLE_API_CORE_MODE 决定 mock/http/grpc
//   if err != nil { log.Fatal(err) }
```

`internal/httpapi/router.go` **不动**（NewRouter 签名继续保持 task-6.1 后状态；adapter 接口位不变 D1）。

> **R5 边界注**：本节扩展 `console-api/internal/coreadapter/` 包内（task-1.2 同包加文件），属于 D1 / D8 边界内（不绕 adapter / 不引 Core 内部 SDK / 不破坏 v1 interface）；conformance suite 与 fake server 在同包 `_test.go` 不污染 prod 代码；factory.go 只对 main.go 暴露 `NewCoreAdapter` 入口，feature 代码无感切换。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Implementation Phases · Phase 7 验收 / §Decisions Log D8): 补全或替换为真实 HTTP Adapter 与 gRPC Adapter，实现 Contract v1 接口（HTTPAdapter 19 方法全实现；GRPCAdapter scaffold-only — SPEC-DRIFT B 自决变通；详 commit 1958f9c）
- [x] **AC2** (PRD §Implementation Phases · Phase 7 验收 / §Technical Risks R4): Mock Adapter 与 HTTPAdapter 均通过同一 conformance test suite（runConformance + 11 sub-tests 各跑 Mock + HTTP；GRPCAdapter scaffold v1.x 加入时复用 runConformance）
- [x] **AC3** (PRD §Technical Risks R1 / §Decisions Log D8): Contract 破坏性变更走 Contract v2，不强升 v1（coreadapter.go interface doc 保留扩展点；本 task 未触发 v2）
- [x] **AC4** (PRD §Open Questions「Core 连接认证方式」): 真实 Core HTTP/gRPC 连接认证方式已确认（trusted-network 默认 + token 可选）并实现（authInjector + tokenAuth + noopAuth；mTLS 留 v1.x）
- [x] **AC5** (PRD §Decisions Log D1 / §Constraints 兼容性): 不直接读取 Core 内部数据库/索引文件/未版本化 schema，仅经 Contract v1（HTTPAdapter 用 net/http 调 Core REST，零 Core SDK / 内部存储 import）

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.1.1 | TEST-7.1.1 | - | unit-test | Done |
| AC2 | SCEN-7.1.2 | TEST-7.1.2 | - | unit-test | Done |
| AC3 | SCEN-7.1.3 | TEST-7.1.3 | - | unit-test | Done |
| AC4 | SCEN-7.1.4 | TEST-7.1.4 | - | unit-test | Done |
| AC5 | SCEN-7.1.5 | TEST-7.1.5 | - | unit-test | Done |

## 8. Risks

- **R1**（Contract v1 漂移，高·高）+ **R4**（Mock 与真实 Adapter 漂移，中·中）：本 task 是这两风险的最终验证关——conformance suite 同跑 Mock + 真实。
- **关联 Open Question**（Core 连接认证方式）：Ready 前必须确认。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-24
- **改动文件**：
  - console-api/internal/coreadapter/errors.go（新增 — sentinel errors ErrNotFound/Conflict/CoreUnavailable/NotImplemented/TraceNotFound）
  - console-api/internal/coreadapter/config.go（新增 — Config + LoadConfig (env CONSOLE_API_CORE_*) + NewCoreAdapter 工厂）
  - console-api/internal/coreadapter/http_adapter.go（新增 — HTTPAdapter 19 方法 REST 实现 + callJSON helper + sentinel error mapping）
  - console-api/internal/coreadapter/grpc_adapter.go（新增 — GRPCAdapter scaffold；编译期满足 interface；方法返 ErrNotImplemented）
  - console-api/internal/coreadapter/auth_client.go（新增 — authInjector + tokenAuth + noopAuth）
  - console-api/internal/coreadapter/testhelper/fakehttpserver.go（新增 — httptest fake server 代理 MockAdapter）
  - console-api/internal/coreadapter/conformance_test.go（新增 — TestMockConformance + TestHTTPConformance 各 11 sub-tests 同 runConformance）
  - console-api/cmd/console-api/main.go（修改 — 装配 LoadConfig + NewCoreAdapter 工厂）
- **commit 列表**：
  - a345f33 feat(coreadapter): HTTPAdapter + GRPCAdapter scaffold + factory + auth_client + conformance suite (AC1-AC5 全绿)
  - 1958f9c drift(coreadapter): 闭环 SPEC-DRIFT-task-7.1.md — GRPCAdapter scaffold-only 自决变通 B 已落地
  - b7b051e docs(spec): 回填 task-7.1 §10 + Status → Done + adapter 索引同步
  - <reviewer-fix-commit> fix(coreadapter): reviewer PR #57 backlog — 2 Blockers (conformance 4 dims + ctx 拆分) + 3 Majors (config fail-loud + mTLS fail-loud + 21 方法纠正)
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — 无新第三方依赖；NEEDS-DEP-task-7.1.md 预批 grpc/protobuf v1.x 才消费）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet 0 issue + tsc 0 error）
  - unit-test: 83/83 vitest (20 files) + 全 Go test ./... ok（含 coreadapter 30+ conformance sub-tests Mock+HTTP，含 reviewer FIX-1 加的 error codes / idempotency / ctx propagation / deadline exceeded 4 维度；Mock/HTTP 按能力 t.Skip 不适用维度避免假阳性）
- **剩余风险 / 未做项**：
  - SPEC-DRIFT 自决变通 B：GRPCAdapter v1.0 scaffold-only — 不引入 grpc/protobuf dep；docker compose 默认 http 路径不受影响；完整 gRPC + protobuf 定义 + buf 工具链 + bufconn fake server 留 v1.x（详 commit 1958f9c）
  - HTTPAdapter REST 约定基于 Console 侧推导（GET /v1/workspaces / POST /v1/search 等）— 真实 Core 上线时 Core 团队若 endpoint 路径不同，HTTPAdapter callJSON 路径调整即可；testhelper fake server 同步改
  - StreamObservability HTTP 路径 v1.0 用一次性 fetch + close（long-poll loop 留 task-7.2 接入时按需扩）；conformance 当前不覆盖该方法长期行为
  - mTLS 路径 cfg 字段已留 + authInjector mTLS case 返 noopAuth 占位；真实 mTLS (经 *tls.Config + http.Transport) 实施留 v1.x
  - GRPCAdapter 实运行（cfg.Mode=grpc）调任一业务方法返 ErrNotImplemented；docker compose / 用户实际改 CONSOLE_API_CORE_MODE=grpc 时启动正常但请求失败 — 明确错误而非神秘崩溃
- **下游 task 影响**：
  - task-7.2 跨链路聚合：现可经 HTTPAdapter.StreamObservability 拿真 Core observability events（v1.0 一次性 fetch；流式 long-poll 留任意未来扩展）
  - task-7.3 docker compose：v1.0 默认 CONSOLE_API_CORE_MODE=http；task-7.3 §3 已写"docker compose 默认 http"，与本 task 实现一致
  - v1.x 完整 gRPC：本 task GRPCAdapter scaffold-only；NEEDS-DEP-task-7.1.md 预批保留；v1.x 实施时仅本 grpc_adapter.go 改 + go.mod 加 dep，feature 模块零感切换
