# Task `3.3`: `mock-job-progress`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— 本 task 为 issue #43 v1.x 收口，AC 完全由 issue #43 Option A + phase-3 §6 AC-P3-5 + PRD §Implementation Phases · Phase 3 验收推导，无 `<TBD>` 业务字段；落地路径经 4 路并行调查高置信定位，含 2 处对 issue 朴素方案的硬修正，见 §5 / §8）。

**Priority**: P3（v1.x deferred follow-up；不阻塞主线，phase-3 已 Done）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Related Issue**: [#43](https://github.com/tajiaoyezi/ContextForge-Console/issues/43) — `v1.x: phase-3 §6 AC-P3-5 SSE smoke 与 Mock Adapter 行为 mismatch`
**Dependencies**: task-1.2 coreadapter（MockAdapter / CoreAdapter 接口 / NewCoreAdapter factory）；task-2.2 observability（`Hub.Publish` SSE 通道）；task-3.1 jobs（`event_type=job_progress` 事件 shape / `progress.go:buildEvent` 对照源）

## 1. Background

phase-3 §6 端到端 smoke 的 **AC-P3-5**（SSE `GET /api/v1/events` 在 `--max-time 25` 内收到 `"event_type":"job_progress"` 阶段事件）在 v1.0 收尾时 **partial pass**：mock 模式下 SSE 通道 OK（收到 `mock-heartbeat` 兜底），但 Mock CoreAdapter 不主动模拟 stage progress，故 15~25s 内无 `job_progress` 事件。根因是 **smoke 设计假设 Mock 会模拟阶段进度 vs Mock 实际只返 canned `status="queued"` IndexJob** 的契约 mismatch（**两侧都没错**，非 task-3.2 实施缺陷），落 issue #43 跟 v1.x。

issue #43 给出 3 个选项：**A** 改 Mock 模拟 stage progress（契约不松，推荐）/ **B** 放松 smoke grep 接受 mock-heartbeat（契约松，否决）/ **C** 待真 Adapter 落地自动 close。本 task 采 **Option A**——经 4 路并行调查（2026-05-30）高置信证伪 Option C：v0.10.0 daemon 发的是 `indexing.progress`（非 Console smoke 要的 `job_progress`），ADR-021 event bridge 仅桥 `memory.*`，且 Console 侧 `jobs/progress.go:PublishProgress` 是死代码（service/reconciler 从不调用，只发 `job_created` + 终态），完整真 SSE long-poll 显式 defer 到 task-7.2。故 mock-mode smoke 只能靠 Mock 自身模拟 job_progress 解。

## 2. Goal

`console-api/internal/coreadapter` 的 MockAdapter 在 `TriggerIndex` 后经**注入的事件发布器**于后台模拟 `parse → chunk → embed → index` 四阶段 `job_progress` 进度事件（复用 task-3.1 既定 `job_progress` 事件 shape），使 phase-3 §6 端到端 smoke 的 **AC-P3-5** 在 mock 模式下从 partial 转为真过；保持向后兼容（不注入发布器时行为与现状完全一致）且零 import cycle。

## 3. Scope

### In Scope

- **`console-api/internal/coreadapter`（仅本包 + 装配点）**：

  | 改动 | 文件 | 内容 |
  |---|---|---|
  | 窄发布接口（DIP） | `coreadapter.go` 或新 `event_publisher.go` | 包内定义 `EventPublisher { Publish(contractv1.ObservabilityEvent) }`（仅依赖已 import 的 `contractv1`）—— 见 §5/§8 import cycle 修正 |
  | Mock 扩字段 + 注入 | `mock.go` | MockAdapter add-only 字段 `pub EventPublisher` / 应用级 `appCtx context.Context` / `progressEvery time.Duration`；构造时注入（nil/zero 安全） |
  | 进度模拟 goroutine | `mock.go` | `TriggerIndex` 在 `pub != nil` 时 `go m.simulateIndexProgress(m.appCtx, jobID)`；goroutine 依次 publish 四阶段 `job_progress`，绑定**应用级 ctx**、ctx 取消即退出、bounded 不泄漏 |
  | 工厂注入 | `config.go`（`NewCoreAdapter`）/ `cmd/console-api/main.go` | publisher（= `*observability.Hub`）+ 应用级 ctx + 间隔经构造注入；**least-churn 机制（Config 可选字段 vs 构造变体）由实施在 RED 阶段定**，约束见 §5.3 |
  | Go 单测 | `mock.go` 同包 `*_test.go`（如 `mock_progress_test.go`） | TEST-3.3.1/2/3 覆盖 AC1-AC3（注入 spy publisher 断言事件流 / nil 向后兼容 / ctx 取消退出） |

- phase-3 §6 端到端 smoke 的 **AC-P3-5** 在 mock 模式真过（runtime-smoke 验证，AC4）。

### Out Of Scope

- ❌ **HTTPAdapter / gRPCAdapter / 真 daemon 的 job_progress 映射** —— 真 SSE long-poll loop + daemon `indexing.progress → job_progress` 映射属 **task-7.2**（task-7.2 已 Done 但真进度链留 v1.x，见 issue #43 / http_adapter.go `StreamObservability` 注释）；本 task 只解 mock-mode smoke。
- ❌ **激活 `jobs/progress.go:PublishProgress` 死代码 / 改 Service / Reconciler 生产路径** —— 是否让真 jobs 编排发 job_progress 属 task-7.2 议题。
- ❌ **改 `CoreAdapter` interface 方法签名** —— 仅扩 factory/构造入参 + Mock 内部；接口不动（编译期断言 `var _ CoreAdapter = (*MockAdapter)(nil)` 不破）。
- ❌ **放松 phase-3 §6 smoke 断言**（Option B，否决）。
- ❌ **Mock 进度 goroutine 改写 `m.jobs[jobID].Status/Stage` 存量状态** —— smoke 只需事件流；模拟"running→succeeded"状态推进留后续（避免动 mock 既定确定性数据契约 AC2）。
- ❌ 真实进度百分比算法 / 文件级进度 / 失败注入流（`job_failed` 已由 task-3.1 单测覆盖）。

## 4. Users / Actors

- **主 Agent（phase-3 §6 smoke 执行者）**：跑 phase-3 §6 端到端 smoke（mock 模式 `go run ./cmd/console-api`），AC-P3-5 步真收到 `job_progress` → 不再 partial。
- **本地开发者（mock 模式 dogfood）**：无真 daemon 时本地起 Console，Index Jobs 页 / SSE 调试能看到拟真的 parse/chunk/embed/index 阶段推进（开发体验更接近真 Core），而非只有静态 `queued`。
- **console-web Index Jobs 页（task-3.2 已实装）**：消费 SSE `event_type:job_progress` 渲染阶段进度——mock 模式下现可演示完整进度条链路。

## 5. Behavior Contract

`TriggerIndex` 同步返回 `queued` IndexJob（**不变**）；若构造时注入了非 nil `EventPublisher`，则额外起后台 goroutine 经该发布器依次发 `parse(25)/chunk(50)/embed(75)/index(100)` 四个 `event_type=job_progress` 事件（shape 对齐 task-3.1 `job_progress`：`message="stage=<stage> percent=<percent>"`、`job_id` 指向返回的 jobID）；未注入（nil）则行为与现状逐字节一致。goroutine 绑定**应用级 ctx**（非 per-request），ctx 取消即退出，bounded 不泄漏。**零 import cycle**。

### 5.1 Required Reading

- 本 task issue：[#43](https://github.com/tajiaoyezi/ContextForge-Console/issues/43)（Option A/B/C + 实测 + root cause）
- phase-3 spec：`docs/specs/phases/phase-3-workspace-index.md` §6 AC-P3-5 + 端到端 smoke line 98~101（`curl -fsS -N --max-time 25 .../api/v1/events | head -80 | grep -qE '"event_type":"job_progress"'`）
- 上游 spec：`docs/specs/tasks/task-1.2-coreadapter.md`（MockAdapter / CoreAdapter 接口 / `NewCoreAdapter` factory）+ `docs/specs/tasks/task-3.1-jobs.md` §5.3（`job_progress` 事件 shape 来源）+ `docs/specs/tasks/task-2.2-observability.md`（`Hub.Publish` SSE）
- 事件 shape 对照源（**只读不调**，见 §8 import cycle）：`console-api/internal/jobs/progress.go:buildEvent` / `PublishProgress`
- 对应 BDD：`test/features/coreadapter.feature`（实施时追加 SCEN-3.3.1 一条 mock 进度模拟场景）

### 5.2 Imports

- **Go 标准库**：`context`、`fmt`、`time`、`sync`（mock.go 现有）
- **Console 内部**：
  - `internal/coreadapter/contractv1`（`ObservabilityEvent` / `FieldAvailability` —— mock.go **已 import**；内联构造 `job_progress` 事件）
  - 装配点 `cmd/console-api/main.go`：`internal/observability`（`*observability.Hub` 作 `EventPublisher` 实参传入）+ 应用级 `ctx`
- **严禁新增 import（import cycle 硬约束，见 §8）**：
  - ❌ `coreadapter` 包 **不得** import `internal/observability`（`observability` → import `coreadapter`，反向即环）
  - ❌ `coreadapter` 包 **不得** import `internal/jobs`（`jobs` → import `coreadapter` + `observability`，反向即环）
  - ✅ 经包内窄接口 `EventPublisher`（只依赖 `contractv1`）+ 装配点注入 `*observability.Hub` 破环（DIP）
- **不引入**任何新第三方依赖（R7 不触发）。

### 5.3 函数签名

**精确签名由实施 worker 在 RED 阶段按本骨架落地**（`<module-path>` = `github.com/tajiaoyezi/ContextForge-Console`）。

```go
package coreadapter

import (
    "context"
    "fmt"
    "time"

    "<module-path>/console-api/internal/coreadapter/contractv1"
)

// EventPublisher 是 coreadapter 发布 ObservabilityEvent 的窄接口（DIP）。
// 定义在本包内、仅依赖已 import 的 contractv1 —— 避免 coreadapter → observability /
// jobs 反向 import（二者均 import coreadapter，反向即 import cycle，见 §8 R-cycle）。
// *observability.Hub 的 Publish(contractv1.ObservabilityEvent) 结构上满足本接口。
type EventPublisher interface {
    Publish(evt contractv1.ObservabilityEvent)
}

// MockAdapter add-only 字段（不破坏既有确定性数据契约 AC2 of task-1.2）:
//   pub          EventPublisher   // nil → 不 emit（向后兼容，AC2）
//   appCtx       context.Context  // 应用级 ctx（非 per-request）；进度 goroutine 绑定它（§8 R-reqctx）
//   progressEvery time.Duration   // 阶段间隔；默认 ~2s（smoke 真实感 + 落在 25s 窗口）；测试注入极小值（确定性）

// 构造注入（least-churn 机制由实施定，三选一，均须 nil/zero 安全）:
//   ⚠️ main.go 顺序约束（reviewer 实证）：adapter 现构造在 main.go:103，而 hub(:112)/应用级
//      ctx(:110，context.WithCancel(context.Background())) 在其**后**。故 (a)/(b) 需先把
//      NewCoreAdapter 下移到 hub/ctx 之后；(c) setter 无须下移、改动最小 —— **推荐 (c)**。
//   (a) NewCoreAdapter(cfg *Config) 维持签名 —— Config 增可选字段 EventPublisher/AppCtx/MockProgressEvery，
//       ModeMock 分支透传给 NewMockAdapter；main.go 填 cfg 字段（需把构造下移到 hub/ctx 之后）。
//   (b) 增 NewMockAdapterWithProgress(pub, appCtx, every) 变体，NewMockAdapter() 委托其（nil,nil,0）；
//       config.go ModeMock 分支按 cfg 是否带 publisher 选构造路径（同样需下移构造）。
//   (c) ★推荐：在具体 *MockAdapter 上加 setter SetProgressPublisher(pub EventPublisher,
//       appCtx context.Context, every time.Duration)；main.go 在 hub/ctx 建好后、对 ModeMock 的
//       adapter 做类型断言 if m, ok := adapter.(*coreadapter.MockAdapter); ok { m.SetProgressPublisher(hub, ctx, every) }。
//       无须改 NewCoreAdapter 签名 / 不下移构造 / 不碰 Config —— churn 最小。
// 无论哪种：现有 NewMockAdapter() / NewCoreAdapter(cfg) 既有调用方与单测**不调 setter / 不传 publisher 即不变行为**（AC2）。

// TriggerIndex 改动（add-only，紧接现有 m.jobs[jobID] = job 之后、return 之前）:
//   if m.pub != nil {
//       go m.simulateIndexProgress(m.appCtx, jobID)   // 绑定 appCtx 而非入参 ctx（§8 R-reqctx）
//   }

// simulateIndexProgress 后台模拟四阶段 job_progress（pub != nil 时由 TriggerIndex go 起）。
//   - 阶段序: [{parse,25},{chunk,50},{embed,75},{index,100}]
//   - 首阶段在短延迟后发、其后每 progressEvery 发一阶段；每次 publish 前 select { case <-ctx.Done(): return; case <-timer: }
//   - 事件用 contractv1.ObservabilityEvent 内联构造，shape 对齐 jobs.buildEvent:
//       EventID="evt-mock-job_progress-<UnixNano>", EventType="job_progress", Severity="info",
//       Source="coreadapter.mock"（对齐现有 mock StreamObservability 事件来源 + 不扰 5 链路 source 路由；
//                                 grep 只看 event_type，source 值不影响 AC4），
//       Message=fmt.Sprintf("stage=%s percent=%d", stage, pct),
//       Timestamp=time.Now(), JobID=&jobID(局部拷贝), Availability=complete("ObservabilityEvent")
//   - 走完 index/100 后 return（bounded，自终止，不泄漏；多次 TriggerIndex 各自有界）
func (m *MockAdapter) simulateIndexProgress(ctx context.Context, jobID string)
```

**装配点**：`cmd/console-api/main.go` 把已建的 `hub`（`*observability.Hub`，满足 `coreadapter.EventPublisher`）+ 应用级 `ctx` + 间隔经选定机制注入到 ModeMock 的 adapter 构造；ModeHTTP/gRPC 路径不传（真 adapter 不需，nil 安全）。

## 6. Acceptance Criteria

<!-- 模式 A：已基于 issue #43 + phase-3 AC-P3-5 + PRD Phase 3 验收推导完整写出。review 发现偏差直接改内容，勿删本注释，勿混合 <TBD> 写法。 -->

- [ ] **AC1** (issue #43 Option A / phase-3 §6 AC-P3-5 / PRD §Implementation Phases · Phase 3 验收"展示 parse/chunk/embed/index 阶段进度"): 注入 spy `EventPublisher` + **ms 级 `progressEvery`（测试注入保确定性）** 调 `TriggerIndex` 后，在与该间隔成比例的 bounded 超时内收到 ≥4 个 `EventType=="job_progress"` 事件，`Message` 依次覆盖 `stage=parse/chunk/embed/index`（percent 单调 25/50/75/100），`JobID` 解引用 == `TriggerIndex` 返回的 jobID。
- [ ] **AC2** (向后兼容 / nil-safe): 不注入 publisher（nil）时 `TriggerIndex` 行为与现状逐字节一致——同步返回 `status="queued"` 的 IndexJob，**不** spawn goroutine、不 panic、不 emit 任何事件；既有 `NewMockAdapter()` 调用方与 task-1.2 单测无回归。
- [ ] **AC3** (goroutine 生命周期 / 无泄漏): 进度 goroutine 绑定注入的**应用级 ctx**（非 `TriggerIndex` 入参的 per-request ctx）；ctx 取消后 promptly 退出（测试：注入可取消 ctx + 极小间隔，收首个事件后 cancel，断言不再有新事件 / goroutine 收敛）；走完四阶段自终止，bounded 不无限堆积。
- [ ] **AC4** (phase-3 §6 端到端 smoke AC-P3-5 转真过): mock 模式下跑 phase-3 §6 端到端 smoke，AC-P3-5 步 `curl ... --max-time 25 .../api/v1/events | head -80 | grep -qE '"event_type":"job_progress"'` 真过（此前 partial）；其余 6 AC 不回归。
- [ ] **AC5** (零 import cycle / 接口不破): `coreadapter` 包不 import `observability` / `jobs`；`go vet ./...`（`tools/s2v-typecheck.sh`）通过（import cycle 会编译失败）；`var _ CoreAdapter = (*MockAdapter)(nil)` 编译期断言不破。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.3.1 | TEST-3.3.1 | - | unit-test | Done |
| AC2 | SCEN-3.3.1 | TEST-3.3.2 | - | unit-test | Done |
| AC3 | SCEN-3.3.1 | TEST-3.3.3 | - | unit-test | Done |
| AC4 | - | - | phase-3 §6 smoke | runtime-smoke | Done |
| AC5 | - | - | - | typecheck (go vet) | Done |

## 8. Risks

- **R-cycle**（import cycle，高·已定位）：朴素方案"MockAdapter 持 `*observability.Hub` 字段 / 直接调 `jobs.PublishProgress`"**编译不过**——`observability` 与 `jobs` 均 import `coreadapter`，反向 import 即环。**缓解（本 spec 强制）**：包内窄接口 `EventPublisher`（仅依赖 contractv1）+ 装配点注入 hub（DIP）；mock 内联构造事件不 import jobs。
- **R-reqctx**（request ctx 早取消，高·已定位）：朴素方案 `go m.simulateIndexProgress(ctx, ...)` 用 `TriggerIndex` 的入参 ctx（gin request ctx），HTTP 响应一返回该 ctx 即取消 → goroutine 当场死、一个事件都发不出。**缓解（本 spec 强制）**：goroutine 绑定构造注入的**应用级 ctx**，非 per-request ctx。
- **R-smoke-timing**（smoke 收不到，中·设计缓解 + reviewer 实证）：Hub 纯广播无 replay；smoke 先 POST /jobs 触发、再开 SSE curl（`--max-time 25` + `head -80` 截断）。**关键**：AC4 依赖四阶段中**≥1 个落在 SSE connect 之后**——首阶段 parse 可能在客户端订阅前就发出而丢失（无 replay），属**良性**，因 chunk/embed/index 仍在 25s 窗口内陆续到达，grep 照样命中。mock-heartbeat 是 **10s ticker**（reviewer 核 `sse_hub.go`），25s 窗口内至多 1~2 个，**冲不爆 `head -80`**（80 行 ≈ 40 事件），故 `job_progress` 不会被 heartbeat 挤出截断窗口。**缓解**：progressEvery 默认 ~2s（四阶段铺满 ~6s，远小于 25s 窗口）；smoke 失败优先调 progressEvery 而非放松断言。
- **R4**（Mock 与真实 Adapter 漂移，低）：本 task 让 mock 发 job_progress，但真 adapter 路径仍不发（留 task-7.2）。属**有意的 mock-only 拟真**，不构成契约承诺；事件 shape 对齐 task-3.1 既定 `job_progress` 故消费端（UI/SSE）无需区分来源。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC5：import cycle 会在此 hard-fail -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC1-AC3 -->
- **Runtime smoke**: phase-3 §6 端到端 smoke（mock 模式 `go run ./cmd/console-api`），AC-P3-5 步真过  <!-- AC4；手动/Gate 跑 -->

> §9 仅列 adapter 已填实命令字段；其余按 init.md 步 8 §9 规则省略。Runtime smoke 为本 task 特有验证项（非 adapter §Commands 槽位，由本 spec §9 直列）。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/coreadapter/mock_progress.go`（新增：`EventPublisher` 接口 + `SetProgressPublisher` + `simulateIndexProgress` + `newMockProgressEvent` + `mockProgressStages`）
  - `console-api/internal/coreadapter/mock_progress_test.go`（新增：TEST-3.3.1~3.3.3 + `jobProgressSpy`）
  - `console-api/internal/coreadapter/mock.go`（修改：MockAdapter 加 `progressPub/progressCtx/progressInterval` 字段 + TriggerIndex 持锁捕获后 spawn 进度 goroutine）
  - `console-api/cmd/console-api/main.go`（修改：hub 建好后类型断言注入 `mock.SetProgressPublisher(hub, ctx, 0)`）
- **commit 列表**：
  - `1703634` docs(spec): task-3.3 进入实施 (Status: Ready → In Progress)
  - `b998e40` test(coreadapter): 加 TEST-3.3.1~3.3.3 RED 测试 + §5.3 骨架
  - `d98e2df` feat(coreadapter): 实现 Mock job_progress 阶段进度模拟 + main.go 装配
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — go mod download + pnpm install 全过，无新依赖）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + tsc --noEmit 全过；AC5 无 import cycle）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-3.3.1~3.3.3）+ console-web vitest 107 passed / 24 文件 / 0 failed
  - runtime-smoke: ✅ AC-P3-5 实测 —— mock binary @ 127.0.0.1:8099，POST /api/v1/jobs 后 SSE /api/v1/events 收到 4 个 job_progress（stage=parse/chunk/embed/index percent=25/50/75/100），`grep '"event_type":"job_progress"'` 命中（此前 partial）
- **剩余风险 / 未做项**：真 HTTP/gRPC adapter 路径仍不发 job_progress（留 task-7.2 真 SSE long-poll + daemon `indexing.progress`→`job_progress` 映射）；mock 进度 goroutine 只发事件、不改 `m.jobs[jobID]` 存量 Status/Stage（running→succeeded 状态推进留后续，smoke 无需）；progressEvery 暂默认 2s（未加 env 旋钮）
- **下游 task 影响**：无（mock-only 拟真，不改 CoreAdapter 接口 / 不改契约 / 不动真 adapter；phase-3 §6 AC-P3-5 由 partial 转真过，issue #43 可 close）
