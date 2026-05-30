# Project Development Adapter

> S2V Development 项目适配层。AI agent 进入项目的第一份必读文件。
> 一旦项目结构、命令、约束发生变化，立即更新本文件（s2v §4.4）。
>
> 本模板由 `/s2v-init` 生成。所有 `<占位符>` 必须被替换为项目真实值。
>
> 与 AGENTS.md 关系（如生成）：本文件定义"项目结构与命令规范"（路径 / 命令 / 测试 / coverage），AGENTS.md 定义"协作行为约束"（worktree / commit / 卡住协议）。两者均必读，加载顺序：AGENTS.md（协作）→ 本文件（结构）→ task spec（业务）。

---

## Project

- **Name**: `ContextForge Console`
- **Type**: `Web 控制台（Browser Web App + Go BFF API + ContextForge Core Adapter）` <!-- Web / API / CLI / Mobile / Desktop / Data Pipeline / Infrastructure 等 -->
- **Primary users / actors**: `主要：个人开发者 / AI Agent 工程师、后端 / 平台工程师、1-5 人小型 AI 应用团队成员（每天调试本地 workspace 索引/检索/记忆/Eval）；次要：技术/平台负责人(决策者)、ContextForge Core 维护者、安全/合规相关方、运维`
- **Critical workflows**: `1) Search Lab 单 query 召回调试（核心 happy path）；2) 索引任务触发与排障；3) Agent 答错根因下钻（trace/citation/source chunk）；4) Eval 回归对比（最近 5 次 run）` <!-- 列 2-4 个核心用户流程；与 standard.md §4.3 同 schema -->

---

## Specification Locations

- **SDD home**: `docs/specs/`
- **Master spec**: `docs/prds/contextforge-console.prd.md`
- **Phase spec pattern**: `docs/specs/phases/phase-{N}-{name}.md`
- **Task spec pattern**: `docs/specs/tasks/task-{phase}.{seq}-{name}.md`
- **BDD acceptance home**: `test/features/*.feature`
- **ADR home**: `docs/decisions/adr-{N}-{title}.md`

---

## Source And Test Areas

> **路径 list 格式**：所有四类区域使用 **markdown bullet list，每行一个 git pathspec**。下游 `/s2v-implement` 把整个 list 读出后展开为 `git add` 多参数（无需外层引号 / 无需空格分隔）。
>
> **强约束（Source areas / Unit test areas）**：`/s2v-implement` 步 6/7 RED/GREEN 直接当 git pathspec 用 → **禁 `<...>` 占位 + 禁 `N/A`**（占位会触发 `git add` fatal）。
> **弱约束（Integration test areas / E2E test areas）**：当前 `/s2v-implement` / helper **不直接消费** → **允许 `N/A: <原因>`** 或保留 `<...>` 占位（项目无 integration / e2e 测试时合法跳过）；未来引入 integration / e2e 自动化时升级为强约束。

### Source areas

- `console-api/`
- `console-web/`
- `tools/`

<!-- go.mod 位于 console-api/（不在仓库根）；console-web/ 用 pnpm 管理前端依赖；tools/ 含 Phase 1 foundation 创建的 s2v-install/typecheck/unit-test 聚合脚本，须随源码提交。禁 ./...（Go package pattern 非 git pathspec）-->

### Unit test areas

- `console-api/`
- `console-web/`

<!-- Go `_test.go` 与源码同包（console-api/ 下）；前端 Vitest 测试在 console-web/ 下；与 Source areas 同款 git pathspec -->

### Integration test areas

- `<INTEGRATION_TEST_AREAS>` <!-- 弱约束：如 test/integration/ ；无 integration 测试时填 N/A: 无 integration 测试 -->

### E2E test areas

- `<E2E_TEST_AREAS>` <!-- 弱约束：如 test/<scenario>.e2e.test.ts ；无 e2e 测试时填 N/A: 无 e2e 测试 -->

### Other locations

- **BDD feature**: `test/features/*.feature`（与对应 test 文件同名，仅扩展名 `.feature` vs `.test.<ext>`）
- **Fixture areas**: 见下方 §Fixture 约定

### Test File Naming（Default Profile，可覆盖）

> ⚠️ 这是 `/s2v-init` 生成的**默认建议**（适合 TS / JS / Bun 生态）。S2V 通用规范本身**不强制**测试命名 — 项目可在此文档覆盖此节以匹配语言习惯（如 Go 用 `_test.go`、Python 用 `test_<module>.py`、Rust 用 `mod tests`）。
>
> **本项目（polyglot）实际约定**：
> - Go（`console-api/`）：单元测试 `<module>_test.go` 同包；conformance/集成 `console-api/test/...` 待定
> - 前端（`console-web/`）：Vitest 单元 `<module>.test.ts` / `.test.tsx`；Playwright E2E `console-web/e2e/<scenario>.spec.ts`（待 Phase 7 定）
> - BDD feature：`test/features/<module>.feature`

| 测试类型 | 文件名 | 示例（TS/JS 默认） |
|---|---|---|
| 单元测试 | `<module>.test.<ext>` | `parser.test.ts` 对应 `src/parser.ts` |
| 集成测试 | `<module>.integration.test.<ext>` | `cli.integration.test.ts` |
| 端到端测试 | `<scenario>.e2e.test.<ext>` | `dogfood.e2e.test.ts` |
| BDD feature | `<module>.feature` | `parser.feature` |

**默认建议**：保持团队内命名一致（避免同时混用 `.spec` 和 `.test`、避免大小写漂移、avoid 不必要的子目录嵌套）。

**覆盖示例**（其他语言生态）：
- Go: `<module>_test.go` 同包；E2E 用 `e2e/<scenario>_test.go`
- Python: `test_<module>.py` 用 pytest；E2E 用 `tests/e2e/test_<scenario>.py`
- Rust: 单元放 `#[cfg(test)] mod tests` 同源文件；集成放 `tests/<scenario>.rs`

### Fixture 约定（避免多 agent drift）

| Fixture 大小 / 用途 | 落地位置 | 示例 |
|---|---|---|
| 小 (<20 行) | inline template literal in test file | `const md = \`# Title\`;` |
| 中 (20-100 行) | `test/fixtures/<module>/<case-name>.<ext>` | `test/fixtures/parser/setext.md` |
| 大 (>100 行 / 二进制 / 跨 task 复用) | `test/fixtures/shared/<purpose>.<ext>` | `test/fixtures/shared/golden-readme.md` |

**约束**：
- 含 unicode / 特殊字符的 fixture 一律走文件，禁止 inline（diff 噪音 + 编码风险）
- 跨 task 复用 → 必须放 `test/fixtures/shared/` + 在两个 task spec §3 都引用
- fixture 文件名规则：kebab-case + 描述性（**不**写 `case1.<ext>`）

### TEST-ID 落地约定（Default Profile，可覆盖）

> ⚠️ 这是默认建议，目的是让追踪表锚点能被 grep 精确匹配。具体语法可由项目按测试框架习惯调整，只要**保留可 grep 的稳定 TEST-ID**即可。

task spec §7 追踪表写 `TEST-X.Y.Z` 等编号，对应代码层落地建议：

```text
// SCEN-X.Y.Z / AC<N>
it/test "TEST-X.Y.Z: <描述>"  → 验证 grep "TEST-X.Y.Z" 能精确匹配
```

**默认建议**：
- `it()` / `test()` 描述**以 `TEST-X.Y.Z:` 开头**（冒号 + 空格）
- 描述上方一行写 `// SCEN-X.Y.Z / AC<N>` 注释（标记追踪表锚点）
- TEST-ID 必须能被 grep 精确匹配 → 配合追踪表实现"声明 → 落地 → 跑过"三段验证

**覆盖示例**（其他测试框架）：
- Go: `func TestXYZ(t *testing.T) { t.Run("TEST-X.Y.Z: ...", ...) }`
- Python pytest: `def test_xyz():` + 文档字符串 `"TEST-X.Y.Z: ..."`
- Rust: `#[test] fn test_x_y_z() { /* TEST-X.Y.Z */ ... }`

---

## Commands

> 所有命令在项目根目录或对应 worktree 根运行。
>
> **字段语义**（/s2v-implement 与 AGENTS 模板的 helper 按此判读 — `s2v_load_cmd` 取字段后整行字面量交 `s2v_run` 判读）：
> - 真实命令 → **直接填裸值**（如 `pnpm lint`）；**不要加反引号、不要加行尾 `<!-- -->` 注释** — `s2v_load_cmd` 返回整行字段值，含反引号 / 注释会被 `s2v_run` 的 `eval` 误执行（命令替换乱套）且使占位检测失效
> - 项目暂时不适用 → 写字面量 `N/A: <原因>`，如 `N/A: 待 v1.1 引入 ESLint`
> - **不要留空** — 留空会被 helper 报告为"未配置"并影响 §10 Verification 结果记录可读性
> - 未替换的 `<...>` 占位（**裸形式**，无反引号）→ verify.sh 干净 hard-fail（"❌ adapter §Commands - <field> 仍是未替换占位"，明确指引编辑 adapter）
> - **Unit Test 强制**：§9 Verification 不接受 `N/A` / 留空（unit-test 自动 required；其余字段 N/A 时跳过执行但保留审计痕迹）
> - 字段示例：Install 如 `pnpm install`（无依赖写 `N/A: 无依赖`）/ Typecheck 如 `pnpm tsc --noEmit` / Coverage 如 `pnpm test --coverage`
> - **JS/TS/Node Unit Test 注意**：`node --test` 的目录模式发现行为在 Node 18/20/22 各 major 间不一致（test file glob / 默认递归范围有差异），同一命令换 Node 版本可能跑到不同测试集。**Unit Test 命令应固定一个稳定 runner**（显式列出 test glob，或用 vitest / jest），并把确切 Node 版本记到 §9 Verification / §Constraints `Runtime target` —— `node --test` directory-mode discovery differs across Node 18/20/22, so pin an explicit runner and record the exact Node version.

- **Install**: bash tools/s2v-install.sh
- **Lint**: N/A: Phase 1 未引入 lint 工具链（golangci-lint / next lint 均待 task-2.x platform-baseline 阶段统一配置，避免单 task 散加跨 task 影响 tools/）
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit Test**: bash tools/s2v-unit-test.sh
- **Integration tests**: N/A: Phase 1 无 integration 测试（前后端最小读路径 mock 验证；真集成走 task-7.3 integration）
- **E2E tests**: N/A: Phase 1 无 e2e 测试（Playwright 等 e2e 工具链待 task-2.x / task-7.3 引入）
- **Build**: N/A: Phase 1 各 task 自行用 go build / next build 验证（无聚合 build 命令；待 task-2.x 引入 docker-compose 时统一）
- **Coverage**: N/A: Phase 1 未设覆盖率阈值（task spec §6 AC 仅"测试通过"，未设 ≥X% 门槛；待 task-2.x 引入 CI gate 时统一）
- **Runtime smoke**: N/A: Phase 1 无 runtime smoke（待 task-2.2 observability + task-7.x integration 提供 /healthz 聚合烟测）

<!-- 字段顺序与 s2v_extract_verify_keys 固定执行序一致：install → lint → typecheck → unit-test → integration → e2e → build → coverage → runtime-smoke → manual。Build 在 Coverage 前（先编译通过再算覆盖率） -->
<!-- 聚合脚本语义（Phase 1 foundation 创建，须随源码提交，纳入 Source areas tools/）：
  tools/s2v-install.sh   : console-api/ 有 go.mod → go mod download；console-web/ 有 package.json → pnpm -C console-web install；目录不存在跳过；任一存在模块失败 → 非零退出
  tools/s2v-typecheck.sh : console-api/ 有 go.mod → go vet ./...；console-web/ 有 package.json → pnpm -C console-web exec tsc --noEmit；目录不存在跳过；存在则失败非零
  tools/s2v-unit-test.sh : leg0 self-test（tools/test/s2v-scripts.test.sh 存在则跑，S2V_SELFTEST_GUARD=1 防递归）+ console-api/ 有 go.mod → go test ./...；console-web/ 有 package.json → pnpm -C console-web test；目录不存在跳过；任一已执行腿失败 → 非零退出
  公共模块腿（目录/配置判定·跳过打印·失败传播）由 tools/lib/s2v-leg.sh 单一实现，3 脚本 source 之
  设计目的：适配前后端分离 monorepo 的分阶段 greenfield（早期模块目录尚未生成时自动跳过而非报错）-->

> ⚠️ **字段名必须加粗**（`- **Field**:` 形式）且大小写敏感 — `s2v_load_cmd` helper 的 awk 正则按 `^- \*\*Field\*\*:` 匹配，去掉加粗或改大小写后 helper 全部读不到，所有 verification 命令被当空值跳过（unit-test 还会 hard-fail）。如需扩展字段，与 implement.md / AGENTS.md §0 helper 同步更新。
>
> **§Commands 不收录 Release / Deploy** — 发布/部署是跨 task 的项目级动作（一般由 CI/CD、release 流水线或专门命令管），不属于 task 级 §9 verification。如需描述发布相关元数据（窗口、灰度、回滚），填到下方 `## Constraints` 段的 `<RELEASE_CONSTRAINTS>`。
>
> **§Commands 不收录 Manual** — Manual 是 task 级自由文本步骤（由 task spec §9 直接列出"用什么 checklist / 如何核验"），不需在 adapter 声明命令。`s2v_run` helper 对 `manual` key 走交互式 ack 路径（不读 adapter），见 `agents-team.md` / `agents-solo.md` §0。
>
> **多工具链 / 前后端分离项目（每类只有一个全局槽位的应对）**：本表每类（Install / Unit Test / Build / Typecheck …）只有**一个全局槽位**，`s2v_run` 对该槽位整行 `eval`；当前版本**不支持 per-module / per-area 命令矩阵**（见 init.md "当前版本只完整支持 default profile"）。前后端分离 / 多语言（如后端 `mvn test` + 前端 `vitest`）**推荐模式**：在项目内写一个聚合脚本（如 `tools/test-all.sh`：内部按目录存在性依次跑后端必跑 + 前端尽力而为，任一真失败即非零退出），槽位填该脚本路径（如 `Unit Test: bash tools/test-all.sh`）。聚合脚本须：① 任一子工具链失败 → 整体非零（不可吞错）；② 对尚未生成的模块目录（如前端在后续 phase 才建）自动跳过而非报错。此为当前版本的官方推荐绕过，per-area 命令矩阵为后续版本目标。
> **本项目已采用此推荐模式**：`tools/s2v-{install,typecheck,unit-test}.sh` 三个聚合脚本（语义见上方 HTML 注释）。

### Coverage 判读规则（Default Profile，可覆盖）

> ⚠️ 以下假设是 Bun / Vitest / Jest 类工具的 ASCII 表格输出。**项目可在此文档覆盖** — 只要明确「task spec 阈值对应哪一列」即可。

`<COVERAGE_COMMANDS>` 的 stdout 末尾通常会输出 ASCII 表格，每个 src 文件一行 `% Funcs / % Lines / Uncovered`。
**判读对象 = `% Lines` 列**。task spec 写 "≥80%" 即对照该列。

**覆盖示例**（其他工具）：
- Go: `go test -cover` 输出 `coverage: X.X% of statements` → 判读那个百分比
- Python pytest-cov: `pytest --cov` 输出表格的 `Cover` 列
- Rust tarpaulin: `Coverage Results: X/Y (Z%)` → 判读 Z%
- Jacoco (Java): 读 `target/site/jacoco/index.html` 的 LINE 列

如工具输出格式不同，在此文档补充判读规则示例。

### Coverage 未达标处理（主 Agent 行为约束）

| 实测 vs 阈值 | 应当 | 禁止 |
|---|---|---|
| ≥ 阈值 | ✅ 直接通过 | — |
| 差距 ≤ 2 行 | 检查 Uncovered → 补**真实** TEST-X.Y.Z（标新 ID 跟追踪表对齐）| ❌ `expect(true).toBe(true)` 凑数；❌ `/* istanbul ignore */` 跳过 |
| 差距 > 2 行 / 路径无法测试 | 走 §卡住协议（AGENTS.md §8 / s2v §8）→ 主 Agent 决策 | ❌ 自行修改 task spec 阈值（违反 R5 / R6 — 视 tier 而定） |

---

## Constraints

- **Runtime target**:
  - Go (console-api/): Go 1.26.3（go.mod 锁定）
  - Node (console-web/): Node ≥20.0.0 <27.0.0 / pnpm ≥10.0.0 <12.0.0（console-web/package.json `engines` 锁定；`packageManager: pnpm@10.33.0` 经 Corepack 强制版本）
  - 已测试组合：Node 25.8.2 + pnpm 10.33.0（task-1.5 PR #3 硬化验证）；Node 26.1.0 + pnpm 10.33.0（chore/engines-node26-compat 2026-05-22 baseline 三命令全绿 + 7 vitest tests pass，仅 Node 26 引入的 DEP0205 deprecation 警告由 vitest 上游触发不阻断）；Node 20-22 LTS 仍在 engines 范围内但需各自跑通 §9 Verification 再确认
- **Supported platforms**: cross-platform（macOS arm64 / Linux x64 / Windows 11 NTFS；Windows 下 git 仓库不应含 `:` 等非法字符文件名 —— 见 `docs/prds/*:Zone.Identifier` 历史遗留）
- **Security requirements**:
  - ADR-005 secure-by-default：本地优先 / 默认 local token / read-only 默认开 / CORS 默认 deny
  - 不在 `NEXT_PUBLIC_*` env 中放任何 secret（会进客户端 bundle）
- **Performance requirements**: PRD §Critical workflows 目标 —— 单 query 召回调试 ≤3 min；Agent 答错下钻 ≤1 min（task-4.x / task-7.3 阶段度量）
- **Compatibility requirements**:
  - console-web 仅经 console-api BFF 取数，**禁直连 Core**（ADR-001 D1 / ADR-008 / TEST-1.5.4 强制）
  - console-api Contract v1 接口稳定，Mock Adapter 与 Real Core Adapter 二者实现同接口
- **Release constraints**: 见 ADR-007 docker-compose-release；v1.0 不支持多用户 / RBAC / SSO（PRD §Users & Context v1.0 用户范围）

---

## Workflow

- **Collaboration Tier**: `solo-autonomous`（2026-05-23 由 `team` 切换 — PR #50）
  <!-- s2v full-standard §4.5 原生定义 solo / team 二档；solo-autonomous 是本项目扩展 — solo（单主 Agent）+ subagent 形态（reviewer / Explore / 调研）+ autonomous 跨 turn 自动模式（如 Claude Code /goal）。git 协作严格度同 team（worktree + PR + merge gate 全保留），区别仅 worker 角色形态。-->
  <!-- 重要：Tier 仅影响协作角色形态 + git 协作层（branch / PR / worktree / merge gate），
       不影响 S2V 核心（SDD / BDD / TDD / §2.5 三段 commit / ADR / Verification / 追踪表 / 卡住协议）—— 所有 tier 必守 -->
  Overrides:
    - `lockfile-protect: true`
      <!-- R7 启用：主 Agent 实施 task / feat PR 时不直接在同 PR 内改 lockfile；改 lockfile 走独立 chore/dep-* PR（保 clean PR review boundary + 依赖与业务变更分离审计）。详 AGENTS.md §2 R7。-->
      <!-- 历史：2026-05-23 前曾为 false（polyglot greenfield 首建依赖基线豁免），现项目基线已稳定，切回 true。-->
    - `subagent-spawning: allowed-readonly`
      <!-- solo-autonomous 形态：主 Agent 可 spawn subagent 跑 read-only 任务（reviewer / Explore / 调研 / WebSearch）；subagent 不写代码、不持 worktree、不开 PR。详 AGENTS.md §9.5。-->
    - `worker-form: main-agent-self`
      <!-- 实施 worker = 主 Agent 自身（不存在外部 session）。详 AGENTS.md §9.1 角色名册。-->
    - 其余字段（branch / PR / worktree / merge gate）采用 team 档默认值（PR-only / worktree 隔离 / 主 repo HEAD lock）

---

## Phase 状态索引

> 与 Master Spec §Implementation Phases 同步。开始一个 phase 时更新此处。
>
> **Status 取值**：与 spec 顶部 Status 共用 standard.md §10.5.1 状态机 — 合法值 `Draft / Ready / In Progress / Done / Blocked / Waived`。
> ⚠️ 不要写 "not started"、"TODO"、"待开始" 等 — 不在状态机内，会让 PREFLIGHT Ready Gate 误判。

| # | Phase | Phase Spec | Status | Tasks |
|---|---|---|---|---|
| 1 | foundation | docs/specs/phases/phase-1-foundation.md | Done | 6 |
| 2 | platform-baseline | docs/specs/phases/phase-2-platform-baseline.md | Done | 2 |
| 3 | workspace-index | docs/specs/phases/phase-3-workspace-index.md | Done | 5 |
| 4 | search-lab | docs/specs/phases/phase-4-search-lab.md | Done | 2 |
| 5 | memory-ops | docs/specs/phases/phase-5-memory-ops.md | Done | 2 |
| 6 | eval-reports | docs/specs/phases/phase-6-eval-reports.md | Done | 2 |
| 7 | integration | docs/specs/phases/phase-7-integration.md | Done | 5 |

> 该索引由 `/s2v-add phase <name>` 自动追加；手动修改时保持一致。

## Task 总索引

> 全部 task spec 应通过 `/s2v-add task <name>` 创建；agent 进 worktree 后**禁止自创 task spec**（违反 s2v R5 单一事实源）。
>
> **Status 取值**：同 §Phase 状态索引（standard.md §10.5.1：`Draft / Ready / In Progress / Done / Blocked / Waived`）。

| Task | 模块 | Spec 文件 | Status | 依赖 / Phase 内顺序 |
|---|---|---|---|---|
| 1.1 | tooling | docs/specs/tasks/task-1.1-tooling.md | Done | Phase1 #1 / 依赖 - |
| 1.2 | coreadapter | docs/specs/tasks/task-1.2-coreadapter.md | Done | Phase1 #2 / 依赖 1.1 |
| 1.3 | console-api | docs/specs/tasks/task-1.3-console-api.md | Done | Phase1 #3 / 依赖 1.1,1.2 |
| 1.4 | store | docs/specs/tasks/task-1.4-store.md | Done | Phase1 #4 / 依赖 1.1,1.3 |
| 1.5 | console-web | docs/specs/tasks/task-1.5-console-web.md | Done | Phase1 #5 / 依赖 1.1,1.3 |
| 1.6 | migration-init-fix | docs/specs/tasks/task-1.6-migration-init-fix.md | Done | Phase1 #6 / v1.x（task-3.4 发现的 0004 collision）/ 依赖 1.4,3.4 |
| 2.1 | security | docs/specs/tasks/task-2.1-security.md | Done | Phase2 #1 / 依赖 P1 |
| 2.2 | observability | docs/specs/tasks/task-2.2-observability.md | Done | Phase2 #2 / 依赖 P1,2.1 |
| 3.1 | jobs | docs/specs/tasks/task-3.1-jobs.md | Done | Phase3 #1 / 依赖 P2 |
| 3.2 | workspace | docs/specs/tasks/task-3.2-workspace.md | Done | Phase3 #2 / 依赖 3.1,P2 |
| 3.3 | mock-job-progress | docs/specs/tasks/task-3.3-mock-job-progress.md | Done | Phase3 #3 / v1.x（issue #43）/ 依赖 1.2,2.2,3.1 |
| 3.4 | jobs-pgx | docs/specs/tasks/task-3.4-jobs-pgx.md | Done | Phase3 #4 / v1.x（issue #41）/ 依赖 1.4,3.1 |
| 3.5 | mock-progress-env | docs/specs/tasks/task-3.5-mock-progress-env.md | Done | Phase3 #5 / v1.x（审计 P3）/ 依赖 3.3,7.1 |
| 4.1 | search-lab | docs/specs/tasks/task-4.1-search-lab.md | Done | Phase4 #1 / 依赖 P2 |
| 4.2 | search-lab | docs/specs/tasks/task-4.2-search-lab.md | Done | Phase4 #2 / 依赖 4.1 |
| 5.1 | memory | docs/specs/tasks/task-5.1-memory.md | Done | Phase5 #1 / 依赖 P2 |
| 5.2 | pg-memory-ops | docs/specs/tasks/task-5.2-pg-memory-ops.md | Done | Phase5 #2 / v1.x（ADR-003 D3 持久化）/ 依赖 1.4,3.4,5.1,1.6 |
| 6.1 | eval | docs/specs/tasks/task-6.1-eval.md | Done | Phase6 #1 / 依赖 P2 |
| 6.2 | pg-eval-runs | docs/specs/tasks/task-6.2-pg-eval-runs.md | Done | Phase6 #2 / v1.x（ADR-003 D3 持久化）/ 依赖 1.4,3.4,5.2,6.1,1.6 |
| 7.1 | coreadapter | docs/specs/tasks/task-7.1-coreadapter.md | Done | Phase7 #1 / 依赖 P3-6,1.2 |
| 7.2 | observability | docs/specs/tasks/task-7.2-observability.md | Done | Phase7 #2 / 依赖 7.1,2.2 |
| 7.3 | integration | docs/specs/tasks/task-7.3-integration.md | Done | Phase7 #3 / 依赖 7.1,7.2 |
| 7.4 | dashboard-sse | docs/specs/tasks/task-7.4-dashboard-sse.md | Done | Phase7 #4 / v1.x（审计 P3）/ 依赖 7.2,2.2 |
| 7.5 | playwright-fcp | docs/specs/tasks/task-7.5-playwright-fcp.md | Ready | Phase7 #5 / v1.x（审计 P3）/ 依赖 7.3 |

> Worktree 列已删（旧 team tier 多 agent 预建 worktree 池约定不再适用 — solo-autonomous tier 下主 Agent 按需 per-task / per-chore 建 worktree，命名 `ContextForge-Console-wt-<scope>/`，详 AGENTS.md §1）。

## ADR 索引

> 核心技术决策的独立记录（按 s2v full-standard §16.2 模板）。新增 ADR 用 `/s2v-add adr <title>`。
>
> **Status 取值**：ADR 自有状态机（不同于 spec）— `Proposed / Accepted / Deprecated / Superseded`。

| # | Title | Status | File |
|---|---|---|---|
| 001 | Console 控制平面 — coreadapter 单一边界（架构）| Accepted | docs/decisions/adr-001-coreadapter-single-boundary.md |
| 002 | 技术栈选型 — 前端 Next.js/React + 后端 Go/Gin（依赖）| Accepted | docs/decisions/adr-002-frontend-go-stack.md |
| 003 | 数据持久化 — PostgreSQL+migration+schema_version，Redis（数据持久化）| Accepted | docs/decisions/adr-003-postgres-redis-persistence.md |
| 004 | 协议接口 — BFF REST+OpenAPI，SSE 非 WebSocket（协议接口）| Accepted | docs/decisions/adr-004-rest-openapi-sse.md |
| 005 | 安全 — secure-by-default 默认收敛（安全）| Accepted | docs/decisions/adr-005-secure-by-default.md |
| 006 | 测试工具链 — Vitest+Playwright/Go test/Mock 替身（测试工具链）| Accepted | docs/decisions/adr-006-test-toolchain-mock.md |
| 007 | 部署发布 — v1.0 主发布 Docker Compose（部署发布）| Accepted | docs/decisions/adr-007-docker-compose-release.md |
| 008 | 兼容性 — 锚定 Contract v1 + 四 Adapter（兼容性）| Accepted | docs/decisions/adr-008-contract-v1-adapters.md |

## BDD Feature 索引

> 轻量 BDD（s2v §9.2）：`.feature` 作为业务可读场景文档。Scenario ID 在对应 task spec §7 追踪表中映射到具体测试。

| Task(s) | Feature 文件 |
|---|---|
| 1.1 | test/features/tooling.feature |
| 1.2, 7.1 | test/features/coreadapter.feature |
| 1.3 | test/features/console-api.feature |
| 1.4 | test/features/store.feature |
| 1.5 | test/features/console-web.feature |
| 2.1 | test/features/security.feature |
| 2.2, 7.2 | test/features/observability.feature |
| 3.1 | test/features/jobs.feature |
| 3.2 | test/features/workspace.feature |
| 4.1, 4.2 | test/features/search-lab.feature |
| 5.1 | test/features/memory.feature |
| 6.1 | test/features/eval.feature |
| 7.3 | test/features/integration.feature |

---

### Task 实施流程（solo-autonomous tier）

`solo-autonomous` tier 下主 Agent 自己实施每个 task / chore。**实施前**按以下顺序自查：

```
[实施目标] task-<X.Y>（spec: docs/specs/tasks/task-<X.Y>-<name>.md）
[Worktree] ../ContextForge-Console-wt-<scope>/（主 Agent 按需 git worktree add）
[Branch]   feat/task-<X.Y>-<name>（或 chore/<scope>）

进入 worktree 后：
  1. 跑 AGENTS.md §3 step 0-3 环境校验 + 基线绿
  2. 按顺序读：AGENTS.md / 本 adapter / 该 task spec / spec §5 Required Reading 上游 spec / 对应 .feature 文件
  3. 严格按 task spec §6 AC + §5 Behavior Contract + §7 追踪表执行
  4. RED → GREEN → REFACTOR 三段 commit（按 AGENTS §2.5 节律）
  5. 每次 commit 后跑 R3 grep 校验 [branch]
  6. 完成后 push branch + spec §10 Completion Notes 回填 6 项
  7. 自跑 §4 phase smoke gate → push + open PR → spawn reviewer subagent → merge

【硬约束】
- ✅ **允许**修改 task spec 的"流程字段"：
  - 顶部 `Status` 行（`Ready → In Progress → Done` / `Blocked` / `Waived`）
  - §7 追踪表的 Status 列
  - §10 Completion Notes（完工时按 6 项回填）
- ❌ **禁止**修改 task spec 的"业务契约字段"（用户的领域）：
  - §1 Background / §2 Goal / §3 Scope&Out-of-Scope / §4 Actors
  - §5 Behavior Contract（§5.1/5.2/5.3）
  - §6 Acceptance Criteria
  - §8 Risks / §9 Verification Plan
  - 发现需改 → **写 SPEC-DRIFT-task-X.Y.md** + AskUserQuestion 让用户决定，**不私自改**
- ❌ 禁止新建 task spec（要新 task → 跑 `/s2v-add task <name>`）
- ❌ 禁止在 task / feat PR 内改 lockfile（R7：切独立 chore/dep-* 处理）
- ❌ 禁止 cd 主 repo（除 §4 Gate 5 merge 期间）/ push master / 自 merge PR（R6）
- ⚠️ 卡住 → 写 BLOCKED-task-X.Y.md（AGENTS §8）→ 选 §8 决策路径 A/B/C/D
- ⚠️ Subagent 仅 spawn read-only 类（reviewer / Explore / 调研 / WebSearch）— 详 AGENTS.md §9.5
```

> 历史 `派工模板（仅 team 档使用）` 段（2026-05-23 前）含"agent 在另一终端 / 用户人工转 prompt"约定，已废 — 见 PR #50 切 tier。
