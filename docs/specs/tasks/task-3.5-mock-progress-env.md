# Task `3.5`: `mock-progress-env`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— task-3.3（mock job progress）的小后续：把写死的 mock 进度阶段间隔提为可配 env，便于不同 smoke / 演示场景调速。AC 由 2026-05-30 backlog 审计推导；落地精确镜像既有 `CONSOLE_API_CORE_HTTP_TIMEOUT` env 解析模式）。

**Priority**: P3（v1.x；小增量，不阻塞主线）
**Owner**: `tajiaoyezi`（solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 3 (`docs/specs/phases/phase-3-workspace-index.md`)
**Related Issue**: 无 —— 2026-05-30 backlog 审计项（mock progress interval 写死 0→2s，缺 env 旋钮）
**Dependencies**: task-3.3 mock-job-progress（`SetProgressPublisher(pub, appCtx, every time.Duration)` + `simulateIndexProgress` 的 `every<=0→2s` 默认逻辑）；task-7.1 coreadapter（`coreadapter.Config` + `LoadConfig` env 解析框架）

## 1. Background

task-3.3 让 Mock CoreAdapter 在 `TriggerIndex` 后经 `SetProgressPublisher(hub, ctx, every)` 模拟 parse/chunk/embed/index 四阶段进度。`every` 是阶段间隔，`<=0` 时 `simulateIndexProgress` 回落 `2*time.Second`（四阶段 ~6s 铺满 phase-3 §6 smoke 的 25s SSE 窗口）。但装配点 main.go 写死传 `0`（`mock.SetProgressPublisher(hub, ctx, 0)`），且 `coreadapter.Config` 无对应 env —— 无法在不改代码下调速（如演示要更快、慢机 CI 要更宽窗口）。本 task 加 env 旋钮，默认行为逐字节不变（不设 env = 传 0 = 2s 默认）。

## 2. Goal

`coreadapter.Config` 加 `MockProgressInterval time.Duration` 字段 + `LoadConfig` 解析 `CONSOLE_API_MOCK_PROGRESS_INTERVAL`（time.ParseDuration，缺省 0）；main.go 把 `SetProgressPublisher` 的写死 `0` 换成 `coreCfg.MockProgressInterval`。env 未设 → 0 → `simulateIndexProgress` 仍走 2s 默认（行为不变）。

## 3. Scope

### In Scope

- **`console-api/internal/coreadapter/config.go`**：`Config` 加 `MockProgressInterval time.Duration`；`LoadConfig` 加解析块（镜像 `CONSOLE_API_CORE_HTTP_TIMEOUT`：`time.ParseDuration`，仅 `err==nil && d>0` 时赋值，否则留 0）。
- **`console-api/cmd/console-api/main.go`**：`mock.SetProgressPublisher(hub, ctx, 0)` → `mock.SetProgressPublisher(hub, ctx, coreCfg.MockProgressInterval)`。
- **单测** `console-api/internal/coreadapter/config_test.go`（加子用例，复用既有 LoadConfig 测试文件如存在）：env 未设 → `MockProgressInterval==0`；env 设合法 duration（如 `500ms`）→ 解析为对应值；env 设非法 → 留 0（不 panic）。

### Out Of Scope

- ❌ 改 `simulateIndexProgress` 的 `<=0→2s` 默认逻辑（保留，env 0 时仍 2s）。
- ❌ 改 mock 四阶段 stage/percent 序列（task-3.3 §3 已 Out-of-Scope，保 mock 确定性）。
- ❌ 真 HTTP/gRPC adapter 进度（task-7.2）。
- ❌ 改 `SetProgressPublisher` 签名（已收 `every time.Duration`，复用）。

## 4. Users / Actors

- **运维 / 演示者**：设 `CONSOLE_API_MOCK_PROGRESS_INTERVAL=300ms`（更快演示）或 `=5s`（慢机 CI 宽窗口）调 mock 进度速度，无需改代码 / rebuild image。
- **本地开发者**：默认不设 → 2s 默认（phase-3 §6 smoke 行为不变）。

## 5. Behavior Contract

`coreadapter.Config.MockProgressInterval` 经 `CONSOLE_API_MOCK_PROGRESS_INTERVAL` env 加载（time.ParseDuration，缺省 / 非法 / ≤0 → 0）；main.go 注入 `SetProgressPublisher`；`every==0` 时 `simulateIndexProgress` 仍回落 2s（task-3.3 既有逻辑）。**env 未设时默认行为逐字节不变**。

### 5.1 Required Reading

- `docs/specs/tasks/task-3.3-mock-job-progress.md`（`SetProgressPublisher` / `simulateIndexProgress` `every` 语义 + 2s 默认）
- 代码对照（**只读**）：`console-api/internal/coreadapter/mock_progress.go`（`SetProgressPublisher` 签名 + `every<=0→2s`）+ `console-api/internal/coreadapter/config.go`（`Config` + `LoadConfig` 的 `CONSOLE_API_CORE_HTTP_TIMEOUT` 解析块 —— **镜像模板**）+ `console-api/cmd/console-api/main.go`（`mock.SetProgressPublisher(hub, ctx, 0)` 装配点，按符号定位）

### 5.2 Imports

- 标准库 `os` / `strings` / `time`（config.go 已 import 全部）。无新模块、go.sum 不变。

### 5.3 函数签名

```go
// config.go：Config 加字段
type Config struct {
    // ... 既有字段 ...
    MockProgressInterval time.Duration // CONSOLE_API_MOCK_PROGRESS_INTERVAL；0 = simulateIndexProgress 默认 2s
}

// LoadConfig 加解析块（镜像 HTTPTimeout）：
//   if v := strings.TrimSpace(os.Getenv("CONSOLE_API_MOCK_PROGRESS_INTERVAL")); v != "" {
//       if d, err := time.ParseDuration(v); err == nil && d > 0 { cfg.MockProgressInterval = d }
//   }

// main.go：装配点
//   mock.SetProgressPublisher(hub, ctx, coreCfg.MockProgressInterval)  // 替原写死 0
```

## 6. Acceptance Criteria

<!-- 模式 A：已基于 task-3.3 既有逻辑 + 2026-05-30 审计推导完整写出。review 发现偏差直接改，勿混合 <TBD>。 -->

- [ ] **AC1** (env 解析): `LoadConfig` 读 `CONSOLE_API_MOCK_PROGRESS_INTERVAL` —— 未设 → `Config.MockProgressInterval==0`；设合法 duration（如 `500ms`）→ 解析为该值；设非法字符串 / ≤0 → 留 0（不 panic，与 HTTPTimeout 解析同款容错）。单测覆盖三路。
- [ ] **AC2** (装配注入): main.go 把 `SetProgressPublisher` 写死 `0` 换成 `coreCfg.MockProgressInterval`（编译 + `go vet` 过）；env 未设时仍传 0 → `simulateIndexProgress` 走 2s 默认（行为不变）。
- [ ] **AC3** (out-of-box 不破): 默认（不设 env）phase-3 §6 §6 mock SSE smoke（AC-P3-5 收 `job_progress`）仍过；`go build` + `go vet ./...` 过；**无新模块、go.sum 不变**。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-3.5.1 | TEST-3.5.1 | - | unit-test | Done |
| AC2 | - | - | go build + go vet | typecheck | Done |
| AC3 | - | - | phase-3 §6 smoke + go vet | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-default**（破默认行为，已缓解）：env 未设须等价现状（传 0 → 2s）。**缓解**：解析块仅 `d>0` 时赋值，否则留 0；AC3 守门 phase-3 §6 smoke 不回归。
- **R-parse-tolerance**（非法 env 容错）：镜像 HTTPTimeout 的 `err==nil && d>0` 守卫 —— 非法 duration 不 panic、不报错，静默留 0（与既有 env 解析一致）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC2/AC3：go vet + tsc -->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC1 LoadConfig 解析 -->
- **Runtime smoke**: 默认（不设 env）起 server → phase-3 §6 AC-P3-5 SSE `job_progress` smoke 仍过（行为不变）；另设 `CONSOLE_API_MOCK_PROGRESS_INTERVAL=300ms` 起 server → SSE 收 `job_progress` 更快铺满（旋钮生效）  <!-- AC3；主 Agent 手动跑留证据 -->

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/coreadapter/config.go`（修改：`Config` 加 `MockProgressInterval time.Duration` 字段 + `LoadConfig` 加 `CONSOLE_API_MOCK_PROGRESS_INTERVAL` 解析块，镜像 `HTTPTimeout`）
  - `console-api/cmd/console-api/main.go`（修改：`SetProgressPublisher(hub, ctx, 0)` → `(hub, ctx, coreCfg.MockProgressInterval)`）
  - `console-api/internal/coreadapter/config_test.go`（新增：TEST-3.5.1a/b/c LoadConfig 解析单测，CI 跑）
- **commit 列表**：
  - `179764e` test(coreadapter): 加 TEST-3.5.1 MockProgressInterval env 解析 RED + Config 字段骨架
  - `9792acc` feat(coreadapter): LoadConfig 解析 CONSOLE_API_MOCK_PROGRESS_INTERVAL + main.go 注入
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — pnpm install 3.8s 全过；**go.sum 零改**，无新模块）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet ./... + console-web tsc --noEmit，exit 0）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-3.5.1a/b/c）+ console-web vitest 107 passed / 24 文件
  - runtime-smoke: ✅ 实测（built binary，custom token/port）—— ① **默认（不设 env）**：建 ws + job → SSE `GET /api/v1/events` 12s 内收到 `event_type:job_progress`（out-of-box 不破，phase-3 §6 AC-P3-5）；② **`CONSOLE_API_MOCK_PROGRESS_INTERVAL=300ms`**：SSE **3s 短窗内已到 `stage=index`(100%)**（旋钮生效的差分证明 —— 默认 2s 此窗内只到 parse/chunk 到不了 index）
- **剩余风险 / 未做项**：无（纯 add env 旋钮，默认 0→2s 行为不变）；`.env.example` 未补 `CONSOLE_API_MOCK_PROGRESS_INTERVAL` 示例行（默认不需要，仅演示/慢机调速用）
- **下游 task 影响**：无（add-only env 旋钮，不改 `SetProgressPublisher` 签名 / `simulateIndexProgress` 默认逻辑 / mock 阶段序列）
