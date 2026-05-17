# Phase 2: platform-baseline

**Status**: Draft

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6（阶段级 AC + 端到端 smoke）含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底）。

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

> ⚠️ `<TBD-by-user>`：用户在该 phase 最后一个 task 完工/合并前把"端到端 smoke"填实为可执行命令且全过。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 2）**：
- Console API 默认绑定 `127.0.0.1`
- local access token 生效
- CORS 默认收敛
- read-only mode 可配置
- source/memory/log preview 开关可配置
- SSE 连接可建立并接收 mock event
- Core health 页面能展示连接状态、最近成功连接时间和错误原因

**端到端 smoke（待填实，全过才允许该 phase 收尾）**：
- [ ] `<TBD-by-user：可执行命令——如默认启动后未带 token 请求 401 + 带 token 200 + 非 127.0.0.1 绑定被拒 + SSE 端点收到 mock event + Core health 页渲染离线/在线两态>`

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
