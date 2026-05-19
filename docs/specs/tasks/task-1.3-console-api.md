# Task `1.3`: `console-api`

> ⚠️ **Status: Draft** — 含两类待处理项，**禁止进入实施阶段**。进入前：1) 填空 `<TBD-by-user>`；2) 审核 §6/§7/§9；3) Status 改 `Ready`。Agent 见 Draft 必须停下提示。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：claude — 主 agent 接手，Owner 2026-05-19 裁决）
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1, task-1.2（聚合脚本 + coreadapter 接口）

## 1. Background

Console BFF（D2：Go + Gin + OpenAPI）是前端与 Core 之间的编排层。Phase 1 需要它的可运行骨架——`/healthz` 可访问、OpenAPI 文档可生成——以打通 `console-web ↔ console-api ↔ Mock Core` 空链路。`go.mod` 位于 `console-api/`（非仓库根）。

## 2. Goal

`console-api/` 是可启动的 Gin 服务：`/healthz` 返回健康状态、OpenAPI 文档可生成、经 `internal/coreadapter`（Mock）可代理一条最小读路径，证明 BFF 编排骨架成立。

## 3. Scope

### In Scope
- `console-api/cmd/console-api/` 服务入口（main：装配 Gin engine + 注入 `coreadapter.CoreAdapter`，Phase 1 = MockAdapter）
- Gin 路由骨架 + `GET /healthz` 健康端点（返回健康状态 JSON）
- OpenAPI 文档生成（D4：REST + OpenAPI 契约）+ 文档端点（如 `GET /openapi.json`）
- 经 `internal/coreadapter`（task-1.2 的 Mock）的**至少一条最小只读端点**，证明 `console-web → console-api → coreadapter → (Mock) Core` 空链路连通
- Go 单测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC5

### Out Of Scope
- 安全收敛（local token / read-only / CORS / rate-limit）——见 Phase 2 (task-2.1)
- SSE 实时推送端点——见 Phase 2 (task-2.2)
- 具体 feature 业务端点（jobs / search / memory / eval）——见 Phase 3-6
- 真实 HTTP / gRPC / CLI Adapter（Phase 1 仅用 Mock）——见 task-7.1
- store / migration / PostgreSQL / Redis 接线——见 task-1.4
- Core 算法实现（D1：BFF 仅编排不重处理）

## 4. Users / Actors

- `console-web` 前端（task-1.5）：经 REST 调 `console-api` 最小读路径渲染（D4）
- 后续 feature 模块（Phase 3-6）：以本 BFF 骨架为基座挂载各自端点，统一经 `coreadapter` 访问 Core（D1，无绕过）
- 运维 / 健康探针：`GET /healthz` 作存活/就绪探针

## 5. Behavior Contract

`/healthz` 的响应契约；OpenAPI 文档端点；BFF 经 `coreadapter` 调 Mock 的请求/响应编排（不重处理）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Technical Approach（项目类型 / 技术栈 / 数据流 / 页面 IA）
- `docs/decisions/adr-002-frontend-go-stack.md`（D2 依赖：后端 Go+Gin+OpenAPI）
- `docs/decisions/adr-004-rest-openapi-sse.md`（D4 协议接口：REST + OpenAPI）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1：经 adapter 调 Core）
- `docs/specs/tasks/task-1.2-coreadapter.md`（上游：Contract v1 接口 + Mock）
- 对应 BDD：`test/features/console-api.feature`

### 5.2 Imports
- Go 标准库：`context`、`net/http`、`encoding/json`、`os`
- `github.com/gin-gonic/gin`（D2 后端栈）—— **新增第三方依赖，走 R7**：codex 写 `NEEDS-DEP-task-1.3.md`（含 OpenAPI 生成库选型），由主 agent `chore/dep-*` PR 加入 `console-api/go.mod`，codex 不自改 lockfile
- OpenAPI 生成库（如 `swaggo/swag` 或等价 codegen；同 R7 经主 agent）
- Console 内部包：`internal/coreadapter`（task-1.2，Contract v1 接口 + Mock）
- **不 import 真实 Core SDK / Core 内部包**（D1：仅经 coreadapter）

### 5.3 函数签名
- `main()`（`cmd/console-api`）：装配 Gin engine + 注册路由 + 注入 `coreadapter.CoreAdapter`（Phase 1 注入 `MockAdapter`）+ 监听端口（默认 `:8080`，env 可覆盖）
- `func NewRouter(adapter coreadapter.CoreAdapter) *gin.Engine`：路由装配，依赖注入 adapter（便于单测注入测试替身）
- `GET /healthz` handler → 返回 `{"status":"ok", ...}`（AC1）
- OpenAPI 文档生成 + `GET /openapi.json`（或 `/docs`）端点（AC2）
- 至少一条最小读端点（如 `GET /api/v1/health/core` 经 `adapter.Health(ctx)`）回传 Mock 数据（AC3）
- 精确签名由 codex 实施时按 PRD 数据流 + Contract v1 落地；第三方依赖经主 agent R7 流程

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 1 验收): `console-api` 启动后 `/healthz` 可访问并返回健康状态
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): OpenAPI 文档可生成（D4：REST + OpenAPI 契约）
- [ ] **AC3** (PRD §Decisions Log D1 / §Technical Approach 数据流): BFF 经 `internal/coreadapter`（Mock）代理至少一条最小读路径，证明 `console-web → console-api → coreadapter → (Mock) Core` 空链路连通
- [ ] **AC4** (PRD §Decisions Log D2 / §Technical Approach): 后端为 Go + Gin；`go.mod` 位于 `console-api/`（非仓库根），与 adapter §Source areas 一致
- [ ] **AC5** (PRD §Decisions Log D1 反指标): BFF 仅编排不重处理（不实现 Core 算法），所有 Core 调用经 adapter

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.3.1 | TEST-1.3.1 | - | unit-test | Done |
| AC2 | SCEN-1.3.2 | TEST-1.3.2 | - | unit-test | Done |
| AC3 | SCEN-1.3.3 | TEST-1.3.3 | - | unit-test | Done |
| AC4 | SCEN-1.3.4 | TEST-1.3.4 | - | unit-test | Done |
| AC5 | SCEN-1.3.5 | TEST-1.3.5 | - | unit-test | Done |

## 8. Risks

- **R1 / R4**：BFF 调用经 Contract v1 + Mock；Mock 行为须贴 must-have 字段。
- **关联反指标**：BFF 额外开销不得无限膨胀（Search Lab P95 < 300ms 上限——Phase 4 起基准）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-19
- **改动文件**：
  - console-api/cmd/console-api/main.go（新增 — :8080 默认 + CONSOLE_API_ADDR env + ReadHeaderTimeout，§5.3 main）
  - console-api/internal/httpapi/router.go（新增 — NewRouter(coreadapter.CoreAdapter) *gin.Engine + 3 handler，AC1/AC3/AC4/AC5）
  - console-api/internal/httpapi/openapi.go（新增 — kin-openapi 程序化构建+自校验 OpenAPI 3.0，AC2）
  - console-api/internal/httpapi/router_test.go（新增 — TEST-1.3.1~1.3.5 + spyAdapter）
  - console-api/go.mod、console-api/go.sum（修改 — `go mod tidy`：将 R7 主 agent chore/dep-console-api 已批准的 gin v1.12.0 + kin-openapi v0.138.0 从 indirect 转直接 require，并材化 kin-openapi 传递闭包，详见「剩余风险」）
  - test/features/console-api.feature（修改 — 填充 narrative + SCEN-1.3.1~1.3.5 Given/When/Then）
  - NEEDS-DEP-task-1.3.md（新增 — R7 求助；主 agent chore/dep-console-api PR 已处置并 merge 入 master）
  - docs/specs/tasks/task-1.3-console-api.md（流程字段 — Status / Owner 实施 agent 修正 / §7 / §10）
  - docs/s2v-adapter.md（修改 — Task 总索引 1.3 → Done，步 11 提交）
- **commit 列表**：
  - `a42b61c` docs(spec): task-1.3 进入实施 (Status: Ready → In Progress)
  - `14cb2a5` chore(console-api): NEEDS-DEP-task-1.3 — gin + kin-openapi 经 R7 求助主 agent
  - `dfcaa10` test(console-api): 加 SCEN-1.3.1~1.3.5 共 5 个 RED 测试 + §5.3 NewRouter 可编译骨架 + 填充 .feature
  - `a6851f2` feat(console-api): 实现 NewRouter + /healthz + /openapi.json + 经 coreadapter(Mock) 最小读路径，通过全部 5 个测试
  - （随后）docs(spec): 回填 task-1.3 §10 Completion Notes (Status: Done) — 自引用提交，hash 由 PR review 时核 git log
  - （随后）docs(adapter): 标记 task-1.3 为 Done
  - 主 agent 侧（已 merge 入 master `4128808`）：`f8fc414` chore(dep): console-api 加 gin v1.12.0 + kin-openapi v0.138.0（R7 / chore/dep-console-api）
- **§9 Verification 结果**：
  - install: ✅（`bash tools/s2v-install.sh` → console-api `go mod download` RC=0；console-web 腿 skip — 本 task 不含前端）
  - typecheck: ✅（`bash tools/s2v-typecheck.sh` → `go vet ./...` 零问题；console-web 腿 skip）
  - unit-test: 5 passed / 0 failed（`bash tools/s2v-unit-test.sh`：console-api/internal/httpapi TEST-1.3.1~1.3.5 5 passed/0 failed；既有 coreadapter 5 passed/0 failed 未回归；leg0 tooling self-test 10 passed/0 failed；console-web 腿 skip）
- **剩余风险 / 未做项**：
  - REFACTOR 段无（openapi.go `getOp` 已收敛重复、handler 短小为 gin 惯用内联，无重复/坏味，按 implement 步 8 规则跳过，非遗漏）。
  - go.mod/go.sum 传递闭包：R7 经主 agent `chore/dep-console-api` PR 批准的**直接**新依赖仅 gin + kin-openapi；本分支 `go mod tidy`（代码 import 后必跑）将二者转直接 require 并材化 kin-openapi 的**传递闭包**（+11 indirect：go-openapi/{jsonpointer,swag}、santhosh-tekuri/jsonschema/v6、oasdiff/{yaml,yaml3}、perimeterx/marshmallow、mohae/deepcopy、mailru/easyjson、josharian/intern、woodsbury/decimal128、gopkg.in/yaml.v3；go.sum 80→123 行）。非 task agent 自选依赖——为 deps-ahead-of-use 固有限制（chore/dep PR 无 importer 时 tidy 无法预材化全闭包），全部经 `go mod why` 可溯源至 R7 已批准的 kin-openapi。如专职 reviewer 视为需主 agent 二次确认的 R7 收编项，按 PR review 裁决（已如实留痕，task agent 不自决）。
  - OpenAPI 文档为 Phase 1 骨架级（仅 3 端点、200 响应壳，无 request/response schema 细化）——具体 schema 随 Phase 3-6 各 feature 端点增量补全（本 task §3 Out-of-Scope 不含 feature 业务端点）。
- **下游 task 影响**：
  - task-1.4（store / migration / PostgreSQL+Redis，依赖 1.3）：以本 console-api 模块 + go.mod 为基座；新增 store 相关依赖仍走 R7。
  - task-1.5（console-web，PR #3）：AC2「端到端空链路」补齐条件 = 本 task merge 后 kimi rebase，将 TEST-1.5.2 的 mock fetch 替换为真实打 console-api `GET /healthz`（本 task 已交付该端点，AC1）。
  - Phase 2 task-2.1（安全收敛：local token / read-only / CORS / rate-limit）、task-2.2（SSE 可观测）：在本 BFF 骨架（NewRouter 装配点 + coreadapter 唯一边界）上挂载，不重写骨架。
  - Phase 3-6 各 feature 端点：经本 NewRouter + coreadapter 边界扩展，遵 D1 不绕过。
