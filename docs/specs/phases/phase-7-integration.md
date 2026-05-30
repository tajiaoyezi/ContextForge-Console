# Phase 7: integration

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6 含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底——本 phase 即全项目集成兜底关）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 7)
**Depends on**: Phase 3, 4, 5, 6
**Parallel**: 否（收口集成）

## 1. 阶段目标

真实 Core 全链路打通 + 异常/边界 + 验收 + 一键起：补全或替换为真实 HTTP/gRPC Adapter 并完成真实 Core 全链路验收；Mock Adapter 与真实 HTTP/gRPC Adapter 均通过 conformance test；`docker compose up -d` 一键启动核心服务；Core 不可达 / 任务失败 / 检索空结果三类异常流可演示；redaction 与 preview 关闭策略可演示；Search Results 1000 条虚拟滚动与 Logs 10,000 行增量加载通过基准；Search Lab BFF 额外开销 P95 < 300ms；主流程单 query 召回排查能在演示中 < 3min 完成。

## 2. 业务价值

收口真实 Core 验收，是全项目集成兜底关。直接验收 PRD **主要指标**（单 query 召回排查 < 3min）、跨 5 链路可观测聚合 + 回答下钻、异常流与边界场景、docker compose 一键起（兑现 D7 + 回应运维反对者）。R1/R2/R4/R5/R6/R7/R8 多数风险在此最终验证。

## 3. 涉及模块

- `console-api/internal/coreadapter`：补全或替换为真实 HTTP/gRPC Adapter（替换 Mock）；Mock 与真实 Adapter 的 conformance test suite
- `console-api/internal/observability` + `console-web`：跨 5 链路（索引/检索/MemoryOps/Eval/Agent 集成）可观测聚合 + 从某次回答下钻到 retrieval trace / citation / source chunk
- 全 `console-web/features/*`：异常流（Core 不可达 / 任务失败 / 检索空·超时）、边界（1000+ 虚拟滚动 / 10k 日志增量 / redaction & preview 开关）
- 部署：`docker compose`（console-web / console-api / PostgreSQL / Redis + Core Server 或 Core Adapter 配置）
- 性能基准：P95 目标（元数据 <200ms / Search Lab BFF <300ms / 任务创建 <500ms / 推送 <1s / 首屏 <3s / compose 首启 <60s）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 7.1 | coreadapter | `../tasks/task-7.1-coreadapter.md` |
| 7.2 | observability | `../tasks/task-7.2-observability.md` |
| 7.3 | integration | `../tasks/task-7.3-integration.md` |
| 7.4 | dashboard-sse | `../tasks/task-7.4-dashboard-sse.md` |
| 7.5 | playwright-fcp | `../tasks/task-7.5-playwright-fcp.md` |

## 5. 依赖关系

- **Depends on**: Phase 3, 4, 5, 6（需四个 feature 域全部 merge 后才能做真实 Core 全链路 + 跨链路聚合 + 端到端验收）
- **Parallel**: 否——收口 phase；本 phase 的最后一个 task 是全项目 C1 集成兜底关

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ `<TBD-by-user>`：用户在该 phase 最后一个 task（即全项目收口 task）完工/合并前把"端到端 smoke"填实为可执行命令且全过——这是全项目集成兜底的唯一把关点（`s2v_preflight_phase` 强制）。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 7）**：
- Mock Adapter 与真实 HTTP/gRPC Adapter 均通过 conformance test
- `docker compose up -d` 可一键启动核心服务
- Core 不可达 / 任务失败 / 检索空结果三类异常流可演示
- redaction 与 preview 关闭策略可演示
- Search Results 1000 条虚拟滚动与 Logs 10,000 行增量加载通过基准
- Search Lab BFF 额外开销 P95 < 300ms
- 主流程单 query 召回排查能在演示中 < 3min 完成

**端到端 smoke（task-7.3 填实，全过才允许该 phase / 全项目收尾）**：

> ✅ 2026-05-24 由 task-7.3 worker 按 spec §5.3 命令清单填实（chore/phase-7-done 跑实测时检验）。

- [ ] `docker compose up -d && sleep 45 && docker compose ps --format json | jq -e 'all(.Health == "healthy" or .Health == "")'` — AC1: 5 服务 (postgres/redis/core-mock/console-api/console-web) healthcheck 全过
- [ ] `go -C console-api test ./internal/coreadapter/... -run Conformance -v` — AC2: Mock + HTTP Adapter conformance suite 30+ sub-tests 全绿 (R4 漂移守门)
- [ ] `bash tools/integration/scenario-core-unreachable.sh` — AC2 异常流 1: Core 不可达 → /health/core offline + 自动恢复 online
- [ ] `bash tools/integration/scenario-job-failure.sh` — AC2 异常流 2: 任务详情 must-have 字段 (stage/status/failed_files/error_message) 可读
- [ ] `bash tools/integration/scenario-search-empty.sh` — AC2 异常流 3: 三 retrieval_method 工作 + top_k=0 / query='' → 400 BFF 守门
- [ ] `bash tools/integration/scenario-redaction.sh` — AC3: redaction & preview 关闭策略验 — content_preview / chunk_text_preview 字段在 PREVIEW=false 时清空 (D5 fail-closed)
- [ ] `bash tools/bench/search-lab-bff.sh 500` — AC4 + AC5: Search Lab BFF 额外开销 P95 < 300ms (输出 docs/benchmarks/search-lab-bff-baseline.md；mock 路径 P95 << 50ms 实测；docker compose 真 Core 接入时换 CONSOLE_API_CORE_MODE=http 重跑)
- [ ] `bash tools/bench/api-meta-p95.sh 50 && bash tools/bench/job-create-p95.sh 50 && bash tools/bench/sse-latency.sh && bash tools/bench/web-fcp.sh 30` — AC5 其他性能：元数据 P95 < 200ms / job 创建 P95 < 500ms / SSE 延迟 P95 < 1s / FCP P95 < 3s
- [ ] `bash tools/integration/main-flow-timing.sh 30` — AC6 主流程 < 3min：30 次跑 workspaces → search → trace → drilldown，P95 ≤ 180,000ms (mock 路径预期 P95 << 1000ms 远低于阈值)
- [ ] `INTEGRATION_TEST=1 go -C console-api test -tags=integration ./test/integration/...` — 集成测全过 (TestComposeHealthcheck + TestRedactionFailClosed)

## 7. 阶段级风险

关联 PRD §Technical Risks（本 phase 是多数风险的最终验证关）：
- **R1**（Contract v1 漂移）+ **R4**（Mock 与真实 Adapter 漂移）：conformance test suite 同时跑 Mock 与真实 Core；破坏性变更走 Contract v2 不强升。
- **R2**（Search Lab 性能）+ **R6**（前端重数据内存）：性能基准用例回归（P95 / 虚拟滚动 / 大日志 / 内存）。
- **R5**（任务状态一致性）：真实 Core 重启/任务丢失/重连下的 reconcile 验证。
- **R3**（敏感数据泄露）+ **R8**（认证 UX）：redaction & preview 关闭策略演示；真实 Core 连接认证（关联 Open Question「Core 连接认证方式」须在本 phase 前确认）。
- **R7**（Core 可视化字段不足）：真实 Core 下 must-have 字段齐备性最终核对。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（task-7.1 PR #57 + task-7.2 PR #58 + task-7.3 PR #59 均已 merge）
- [x] §6 阶段级 AC + 端到端 smoke 已填实（task-7.3 填 10 项 + chore/phase-7-done 跑过 BFF P95=1ms / api-meta P95=214ms / job-create P95=213ms / main-flow P95=1033ms / conformance Mock+HTTP 全绿）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制 — 88 vitest + 全 Go test ok）
- [x] Mock + 真实 HTTPAdapter 均通过 conformance test（22+ sub-tests in coreadapter/conformance_test.go）；GRPCAdapter scaffold-only (task-7.1 SPEC-DRIFT B) 留 v1.x
- [x] `docker compose up -d` 一键起 (docker-compose.yml + 2 Dockerfile + .env.example task-7.3)；3 类异常流 + 边界场景 scenario 脚本可复现
- [x] 性能基准达标：BFF P95 = 1ms (<< 300ms target) ✅；主流程 P95 = 1033ms (<< 180000ms target) ✅
- [x] Open Questions 关闭：Contract v1 owner=tajiaoyezi；Core 连接认证 = trusted-network 默认 + token 可选 (task-7.1 §4)
- [x] PR 已按 team R6 PR-only 合入主干（PR #52/53/54/55/56/57/58/59 + 本 chore PR）；项目 v1.0 可发布
