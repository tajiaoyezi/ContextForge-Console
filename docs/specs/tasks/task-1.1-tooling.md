# Task `1.1`: `tooling`

> ⚠️ **Status: Draft** — 此 spec 含两类待处理项，**禁止进入实施阶段**（`/s2v-implement` 或任何写代码 agent）。
>
> 进入实施前必做：1) 填空所有 `<TBD-by-user>`（§3 / §4 / §5.2 / §5.3）；2) 审核 init 推导的 §6 AC / §7 追踪表 / §9，发现偏差直接改内容（无需删推导注释）；3) 把上方 Status 改为 `Ready`。
> Agent 检测到 `Status: Draft` 必须主动停下并提示用户。详见 `docs/s2v/standard.md` §10.5.1 状态机。

**Status**: Done

> Allowed values: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `tajiaoyezi`
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: -（Phase 1 首 task）

## 1. Background

后端 Go（`console-api/`）+ 前端 Next.js（`console-web/`）的前后端分离 monorepo 单工具链槽位无法表达多语言命令。`docs/s2v-adapter.md` §Commands 已采用官方推荐的聚合脚本方案：`Install/Typecheck/Unit Test` 三槽位指向 `tools/s2v-{install,typecheck,unit-test}.sh`。这些脚本必须先存在，后续 phase 的 `/s2v-implement` 基线绿与 §9 Verification 才能运行（greenfield 分阶段生成依赖脚本的"目录不存在跳过"语义）。

## 2. Goal

`tools/` 下三个聚合脚本就位并满足 adapter §Commands HTML 注释定义的语义；任一后续 task 跑 `bash tools/s2v-unit-test.sh` 等命令时行为可预期（目录不存在→跳过；目录存在且有配置文件→执行真实命令；任一子命令失败→脚本非零退出）。

## 3. Scope

### In Scope
- `tools/s2v-install.sh` / `tools/s2v-typecheck.sh` / `tools/s2v-unit-test.sh` 三个聚合脚本实现 + 脚本自测（覆盖 4 种目录存在性组合 + 子命令失败注入）

### Out Of Scope
- Go/前端业务代码实现；CI 配置；docker compose 编排（见 Phase 7）；真实 `go.mod`/`package.json` 内容（见 task-1.3 / task-1.5）

## 4. Users / Actors

- 后续 task 的 `/s2v-implement` agent 与 CI：调用 `bash tools/s2v-*.sh` 作基线绿与 §9 Verification 入口

## 5. Behavior Contract

外部可观察行为：三脚本对"模块目录存在性 + 配置文件存在性"组合的退出码与 stdout 行为；任一子命令非零 → 脚本非零。

### 5.1 Required Reading
- `docs/s2v-adapter.md` §Commands（聚合脚本语义 HTML 注释，单一事实源）
- `docs/decisions/adr-006-test-toolchain-mock.md`（D6 测试工具链：Mock Adapter 作 Core 替身、聚合脚本支撑并行）
- `docs/decisions/adr-007-docker-compose-release.md`（D7 部署发布：dev 模式 pnpm dev + go run）
- 对应 BDD：`test/features/tooling.feature`

### 5.2 Imports
- N/A（纯 bash 脚本，无模块 import；运行期依赖 `go` / `pnpm` CLI 在 PATH）

### 5.3 函数签名
- 脚本契约：无参数；读环境的 `console-api/` 与 `console-web/` 目录及其 `go.mod`/`package.json` 存在性；exit 0 = 全部成功或跳过，exit ≠ 0 = 任一已存在模块子命令失败；stdout 每模块打印"执行/已跳过"

## 6. Acceptance Criteria

<!-- 渲染规则（模式 A：完整给值 + PRD 引用标注）：init 已基于 PRD 推导完整写出（不挂 <TBD-by-user>）。用户 review 发现偏差直接改内容，无需删本注释。严禁 `- [ ] <TBD-by-user> AC1: ...` 混合写法。 -->

- [ ] **AC1** (PRD §Constraints / 发布；adapter §Commands): `tools/s2v-install.sh` —— `console-api/` 存在且有 `go.mod` 时执行 `go mod download`；`console-web/` 存在且有 `package.json` 时执行 `pnpm -C console-web install`；目录不存在则跳过对应步骤
- [ ] **AC2** (本 task 新增): `tools/s2v-typecheck.sh` —— 同上目录判定，分别执行 `go vet ./...`（在 `console-api/`）与 `pnpm -C console-web tsc --noEmit`
- [ ] **AC3** (本 task 新增): `tools/s2v-unit-test.sh` —— 同上目录判定，分别执行 `go test ./...`（在 `console-api/`）与 `pnpm -C console-web test`
- [ ] **AC4** (本 task 新增 / 对齐 adapter §Commands 注释): 任一已存在模块的子命令非零退出时，对应聚合脚本整体非零退出（不得吞错）
- [ ] **AC5** (本 task 新增): 三脚本在所有相关模块目录均不存在时（纯 greenfield）以 0 退出且明确打印"已跳过"提示（不报错）

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.1.1 | TEST-1.1.1 | - | unit-test | Done |
| AC2 | SCEN-1.1.2 | TEST-1.1.2 | - | unit-test | Done |
| AC3 | SCEN-1.1.3 | TEST-1.1.3 | - | unit-test | Done |
| AC4 | SCEN-1.1.4 | TEST-1.1.4 | - | unit-test | Done |
| AC5 | SCEN-1.1.5 | TEST-1.1.5 | - | unit-test | Done |

## 8. Risks

- 关联 PRD §Technical Risks **本 phase 特有**：聚合脚本若"目录不存在跳过/存在则失败非零"语义实现错误 → 后续 phase 基线绿误判 greenfield。缓解：脚本自测覆盖 4 种目录存在性组合 + 子命令失败注入。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter §Commands 已填实字段（Install/Typecheck/Unit-test）；Lint/Integration/E2E/Build/Coverage/Runtime-smoke 在 adapter 仍为 `<...>` 占位，按 init.md 步 8 §9 规则省略。用户 Ready 前如需补，先在 adapter 替换占位再重跑步 5a 自检。

## 10. Completion Notes

- **完成日期**：2026-05-17
- **改动文件**：
  - `tools/s2v-install.sh`（新增）
  - `tools/s2v-typecheck.sh`（新增）
  - `tools/s2v-unit-test.sh`（新增）
  - `tools/lib/s2v-leg.sh`（新增 — REFACTOR 抽取的单一模块腿实现）
  - `tools/test/s2v-scripts.test.sh`（新增 — tooling 自测，覆盖 AC1-5）
- **commit 列表**：
  - `c113a93` docs(spec): task-1.1 Draft → Ready（前置审核通过）
  - `7813bfc` docs(spec): task-1.1 Ready → In Progress
  - `5ae9b17` test(tooling): 加 SCEN-1.1.1~1.1.5 共 5 个 RED 测试 + deliberate 未实现 stub
  - `c61a063` feat(tooling): 实现三聚合脚本通过全部 5 个 AC 测试
  - `e0ef0d8` refactor(tooling): 抽取 tools/lib/s2v-leg.sh 收敛重复模块腿
  - `49914a2` test(tooling): 补 AC4 失败传播覆盖（pnpm 腿/install/typecheck/首腿不短路）+ 沙箱 EXIT 清理（PR #1 review 硬化）
  - `dc9680e` docs(adapter): §Commands 注释同步 leg0 self-test + s2v-leg 单一实现（PR #1 review 消文档漂移）
- **§9 Verification 结果**：（按本 task §9 实际 key 逐行；PR #1 review 硬化后复跑）
  - install: ✅ greenfield skip（worktree 内 console-api/console-web 无 go.mod/package.json，脚本按 AC1/AC5 跳过并 exit 0）
  - typecheck: ✅ greenfield skip（同上，按 AC2/AC5 跳过 exit 0）
  - unit-test: 10 passed / 0 failed（self-test 覆盖 SCEN-1.1.1~1.1.5 + AC4 失败传播子用例 1.1.4b/c/d/e；console-api/console-web 腿 skip）
  - 注：步 3 基线绿为冷启动—首 task 前无源码/测试基建，helper 自动跳过 baseline install/typecheck/unit-test。
- **剩余风险 / 未做项**：无。聚合脚本 self-test 已用 fake `go`/`pnpm` 覆盖 4 种目录存在性组合 + 子命令失败注入；console-api/console-web 真实腿待 task-1.3（建 go.mod）/ task-1.5（建 package.json）后由各自 §9 实跑触发，语义已被本 task self-test 验证。
- **下游 task 影响**：全部后续 task（Phase 1-7）的 `/s2v-implement` 基线绿与 §9 Verification 经 adapter §Commands Install/Typecheck/Unit Test 依赖本 task 的 3 个聚合脚本；语义变更需同步 `tools/lib/s2v-leg.sh` + 本 task self-test。
