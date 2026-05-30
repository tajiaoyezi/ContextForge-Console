# Task `1.6`: `migration-init-fix`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— 修复 task-3.4 实施中发现的预存 migration bug；根因 + 修法经实测定位，AC 由"全量 migrate 须在真 PG 干净"推导。**含对 task-1.4 `TEST-1.4.4` 的 SPEC-DRIFT 修正**：该测试断言 0001 建 3 张占位表，而这些占位表正是 bug 源 —— 见 §1 / §8）。

**Priority**: P3（v1.x；不阻塞 —— 当前默认 InMemory 零影响，但修复窗口最佳，见 §1）
**Owner**: `tajiaoyezi`（实施 worker：solo-autonomous tier = 主 Agent 自身）
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Related**: task-1.4 store（0001_init migration + TEST-1.4.4）；task-3.4 jobs-pgx（UpTo(2) workaround 本 task 回退）；记忆 `project-pg-migration-0004-collision`
**Dependencies**: task-1.4（migration 框架）；task-3.4（jobs pg + 发现本 bug）

## 1. Background

task-3.4（issue #41）首次对**真 PostgreSQL** 跑全量 `migration.Up` 时暴露一个预存 bug：`0001_init.up.sql` 建了 5 张"占位"表（`console_meta` / `workspaces` / `index_jobs` / `memory_operations` / `eval_runs`，均 generic schema_version 脚手架）；后续各域真实表 migration 用了**新名**（`0002`→`jobs`、`0003`→`memory_ops`）留下 `index_jobs`/`memory_operations` 孤儿死表，但 **`0004_eval_runs` 复用同名 `eval_runs`** → `CREATE TABLE IF NOT EXISTS eval_runs` 撞占位表成 no-op → 后续 `CREATE INDEX(... started_at DESC)` 在缺列占位表上炸 `column "started_at" does not exist`。**全量 `migration.Up`（迁到 latest）在真 PG 必失败。** migration 单测用 fake driver / 全程 InMemory，故一直未暴露。

**为什么现在修（窗口最佳）**：这些 migration **从未应用到任何真 PG**（无 pg 部署 + 测试用 fake driver）。故现在改 migration 文件**安全**（无已部署库会破）。一旦有真 pg 部署，已应用 migration 即不可变（改了与 `schema_migrations` 版本记录冲突），只能靠新 migration 绕，远更麻烦。修后 task-3.4 jobs pg 可回退标准 `Up()`，去掉 `UpTo(2)` workaround footgun。

**SPEC-DRIFT 说明**：task-1.4 `TEST-1.4.4`（migration_test.go）断言 0001 含 `index_jobs`/`memory_operations`/`eval_runs` —— 该断言**编码了本 bug**（占位表本不该建）。本 task 修正之（删 3 占位表断言），属对 task-1.4 AC 的有意修订；task-1.4 顶部 Status 不动（其余 AC 不变），仅 §7 TEST-1.4.4 语义由本 task 收口。

## 2. Goal

`0001_init` 不再建 3 张被各域真实表取代的死占位表（`index_jobs`/`memory_operations`/`eval_runs`），消除 0004 collision，使全量 `migration.Up`（0001→0004）在真 PG 干净应用；task-3.4 jobs pg 回退标准 `Up()`（删 `UpTo` workaround）。

## 3. Scope

### In Scope

- `console-api/internal/store/migration/migrations/0001_init.up.sql`：删 `index_jobs` / `memory_operations` / `eval_runs` 三张占位表（保 `console_meta` + `workspaces`）。
- `console-api/internal/store/migration/migrations/0001_init.down.sql`：同步只 `DROP` `workspaces` + `console_meta`（删对那 3 张的 DROP —— 它们由 0002/0003/0004 各自的 down 管，`eval_runs` 真实表由 0004.down 管）。
- `console-api/internal/store/migration/migration_test.go` `TEST-1.4.4`：删 `index_jobs`/`memory_operations`/`eval_runs` 占位断言（保 `console_meta`/`workspaces`/`schema_version`）。
- `console-api/internal/store/select.go`：jobs pg 回退标准 `migration.Up`（删 `jobsMigrationVersion` const + `UpTo` 调用）；保 migration 独立短连接模式（golang-migrate m.Close 关 db，与 driver 无关）。
- `console-api/internal/store/migration/upto.go`：删除（回退后无 caller —— 仅为 workaround 而生）。
- `console-api/internal/store/pg_jobs_integration_test.go`：迁移调用 `UpTo(2)` → `Up()`（全链）；可加断言 4 张真实表就位。

### Out Of Scope

- ❌ 改 `0002`/`0003`/`0004` 真实表 migration（它们正确；只动 0001 占位 + 0001.down）。
- ❌ memory_ops / eval_runs 切 pg（各自未来 issue；本 task 只解 migration 链干净 + 回退 jobs workaround）。
- ❌ 删 `console_meta` / `workspaces`（前者 meta 标记，后者未被同名真实表取代；保守不动）。
- ❌ 改 task-1.4 其余 AC / 顶部 Status（仅收口 TEST-1.4.4 占位断言）。

## 4. Users / Actors

- **运维 / 未来 pg 切换者**：全量 `migration.Up` 在真 PG 干净应用，为 memory_ops/eval_runs 将来切 pg 扫清障碍。
- **task-3.4 jobs pg**：回退标准 `Up()`，去掉 `UpTo(2)` hardcoded-version footgun。

## 5. Behavior Contract

`0001_init` 只建 `console_meta` + `workspaces`；全量 `migration.Up`（0001→0004）在真 PG 干净（4 张真实域表 + 这两张就位，无 collision）；jobs pg 用标准 `Up()` 且重启持久化不回归；默认 InMemory out-of-box 逐字节不变。

### 5.1 Required Reading

- 记忆 `project-pg-migration-0004-collision`（根因全貌）+ `docs/specs/tasks/task-3.4-jobs-pgx.md` §10（bug 记录 + UpTo workaround）
- 代码（只读）：`console-api/internal/store/migration/migrations/0001_init.{up,down}.sql` + `0004_eval_runs.up.sql`（collision 现场）+ `migration_test.go` TEST-1.4.4 + `select.go`（UpTo 调用）+ `upto.go`
- `docs/specs/tasks/task-1.4-store.md`（migration 框架 + TEST-1.4.4 来源）

### 5.2 Imports

无新 import / 无新依赖。select.go 删 `jobsMigrationVersion` 后改调 `migration.Up`（已 import migration 包）。

### 5.3 函数签名

无新函数。改动 = SQL 文件 + 删 `upto.go`（含 `UpTo` 函数）+ `select.go` 把 `migration.UpTo(ctx, migDB, fs, jobsMigrationVersion)` 改为 `migration.Up(ctx, migDB, fs)` 并删 `const jobsMigrationVersion`。migration 独立短连接模式保留：

```go
// select.go "pg" 分支（回退后）：
//   migDB, err := OpenPool(ctx, dsn)
//   merr := migration.Up(ctx, migDB, migration.MigrationsFS)   // 全链；0001 修后无 collision
//   _ = migDB.Close()
//   if merr != nil { return nil, nil, ... }
//   db, err := OpenPool(ctx, dsn); return NewPgJobsStore(db), cleanup, nil
```

## 6. Acceptance Criteria

<!-- 模式 A：基于 bug 根因 + "全量 migrate 须真 PG 干净" 推导完整写出。 -->

- [ ] **AC1** (消除 collision 源): `0001_init.up.sql` 不再建 `index_jobs`/`memory_operations`/`eval_runs`（仅 `console_meta` + `workspaces`）；`0001_init.down.sql` 仅 `DROP` `workspaces` + `console_meta`。
- [ ] **AC2** (全量 migrate 真 PG 干净): 真 PG 上全量 `migration.Up`（0001→0004）成功无 error；migrate 后 `jobs` / `memory_ops` / `eval_runs`（0004 真实 schema，含 `started_at`）/ `console_meta` / `workspaces` 表均就位，**无** `index_jobs`/`memory_operations` 死表。
- [ ] **AC3** (jobs pg 回退标准 Up + 持久化不回归): `select.go` 用 `migration.Up`（删 `UpTo`/`jobsMigrationVersion`）；`upto.go` 删除；jobs pg 模式集成测试（8 方法 + 重启持久化）+ 服务重启端到端仍 PASS。
- [ ] **AC4** (task-1.4 TEST-1.4.4 收口 + 全回归): `migration_test.go` TEST-1.4.4 删 3 占位断言（保 `console_meta`/`workspaces`/`schema_version`）；`go test ./internal/store/...` 全绿（含 migration 包）；console-api 全回归无破。
- [ ] **AC5** (out-of-box 不破): 默认（不设 `CONSOLE_API_JOBS_STORE`）`go run` + phase-3 §6 mock smoke 零 PG 跑通不回归；`go vet ./...` + `go build` 过。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.6.1 | TEST-1.6.1 | - | unit-test | Done |
| AC2 | SCEN-1.6.1 | - | TEST-1.6.2 (integration) | runtime-smoke | Done |
| AC3 | SCEN-1.6.1 | - | TEST-3.4.1/3.4.2 (integration, 复用) | runtime-smoke | Done |
| AC4 | SCEN-1.6.1 | TEST-1.4.4 (revised) | - | unit-test | Done |
| AC5 | - | - | phase-3 §6 smoke | typecheck + runtime-smoke | Done |

## 8. Risks

- **R-shipped-migration**（改已"应用"的 migration，已评估为安全）：改 `0001_init` 通常危险（migration 应不可变），但本仓 **从未对真 PG 应用过**（fake driver 测试 + 全程 InMemory + 我测试用的临时容器已删）→ 无已部署库会破，现在改安全。**这是修复窗口的核心理由**（见 §1）。
- **R-spec-drift-1.4**（修订 task-1.4 AC，已说明）：删 TEST-1.4.4 的 3 占位断言 = 修正 task-1.4 的一条 AC（该断言编码了 bug）。task-1.4 顶部 Status / 其余 AC 不动；本 task §10 留痕。
- **R-down-order**（down migration 顺序）：`0001.down` 删对 `eval_runs`/`memory_operations`/`index_jobs` 的 DROP 后，全链 down（0004.down→...→0001.down）仍干净（真实 `eval_runs` 由 0004.down 管，`memory_ops`/`jobs` 由各自 down 管）。
- **R-dsn-port**（真 PG smoke，同 task-3.4）：compose postgres 无 host port → smoke 用独立 `docker run -p 5432:5432 postgres:16-alpine`。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh  <!-- AC1/AC4：migration_test 收口 + 全回归 -->
- **Runtime smoke**: 真 docker PG（`docker run -p 5432:5432 postgres:16-alpine`）：① 全量 `migration.Up` 干净 + `\dt` 见真实表无死占位表（AC2）；② `INTEGRATION_TEST=1 go test -tags=integration ./internal/store/`（task-3.4 集成测试经回退后的 `Up()` 跑，AC3）；③ jobs pg 服务重启端到端（AC3）  <!-- 主 Agent 手动跑留证据 -->

> §9 仅列 adapter 已填实字段（install/typecheck/unit）；runtime-smoke 本 task 特有（adapter 槽位 N/A），由本 spec 直列、主 Agent 手动跑（同 task-3.3/3.4 模式）。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-api/internal/store/migration/migrations/0001_init.up.sql`（删 index_jobs/memory_operations/eval_runs 三死占位表；保 console_meta + workspaces）
  - `console-api/internal/store/migration/migrations/0001_init.down.sql`（同步删对那 3 张的 DROP）
  - `console-api/internal/store/migration/migration_test.go`（TEST-1.4.4 删 3 占位断言；加 TEST-1.6.1 负向断言 0001 不 CREATE 它们）
  - `console-api/internal/store/select.go`（jobs pg 回退标准 `migration.Up`；删 `jobsMigrationVersion` const）
  - `console-api/internal/store/migration/upto.go`（**删除** —— 回退后无 caller）
  - `console-api/internal/store/pg_jobs_integration_test.go`（migrate 调用 `UpTo(2)`→`Up()`）
  - `console-api/internal/store/migrate_full_integration_test.go`（**新增** TEST-1.6.2 全链 migrate 集成测试）
- **commit 列表**：
  - `33f567b` test(store): 收口 TEST-1.4.4 占位断言 + 加 TEST-1.6.1 RED
  - `0c4251f` feat(store): 修 0001 占位表 collision + 回退 jobs UpTo→标准 Up
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet + tsc）
  - unit-test: ✅ console-api go test ./... 全包 ok / 0 failed（含 TEST-1.6.1 + 收口后 TEST-1.4.4）+ console-web vitest 107 passed / 24 文件
  - runtime-smoke: ✅ 真 docker PG（`postgres:16-alpine` -p 5432:5432）实测 —— ① **TEST-1.6.2 全链 `migration.Up`（0001→0004）干净**，`\dt` 见 console_meta/workspaces/jobs/memory_ops/eval_runs 真实表、**无 index_jobs/memory_operations 死占位表**、eval_runs 有 started_at（0004 真表生效）；② TEST-3.4.1/3.4.2 jobs（经标准 `Up()`）8 方法 round-trip + 重启持久化全 PASS；③ 服务重启端到端（`CONSOLE_API_JOBS_STORE=pg` POST job → 重启 → GET /jobs 仍含）
- **剩余风险 / 未做项**：
  - 0004 collision 根治 —— 全量 `migration.Up` 在真 PG 现已干净；memory_ops/eval_runs 将来切 pg 无 migration 障碍（各自未来 issue）
  - `console_meta` / `workspaces` 占位表保留（前者 meta、后者未被同名真实表取代；保守不删 —— 它们不撞名、无害）
  - migration 现已对真 PG 验证（之前仅 fake driver）；后续改 migration 须保持真 PG 全链可 Up
- **下游 task 影响**：
  - **task-3.4**：其 `UpTo(2)` workaround 已由本 task 回退为标准 `Up()`；task-3.4 §10「剩余风险」中"0004 collision 待修"项现已 closed（本 task 修复）
  - **task-1.4**：TEST-1.4.4 占位断言由本 task 收口（SPEC-DRIFT，§8 R-spec-drift-1.4）；task-1.4 顶部 Status / 其余 AC 不动
  - 未来 memory_ops/eval_runs 切 pg：可直接用全量 `Up()`，无需 workaround
