# Task `1.4`: `store`

**Status**: In Progress

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：agy — 2026-05-22 派工 / 评审 agent：droid）
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1, task-1.3（聚合脚本 + console-api 骨架）

## 1. Background

D3 决策：PostgreSQL 存 Console 元数据 + migration 管理；领域持久数据带 `schema_version`；Redis 存任务状态/日志流/轻量队列。Phase 1 需要 store 层骨架——migration 可执行、Redis 连接可用——为 Phase 3/5/6 的 trigger_source、memory operation record、eval run 持久化打地基。

## 2. Goal

`console-api/internal/store` 提供 PostgreSQL migration 框架（可执行、可回滚）与 Redis 接入；持久化领域数据预留 `schema_version` 列约定。

## 3. Scope

### In Scope
- `console-api/internal/store/migration/`：PostgreSQL migration 框架封装（up/down/version 三个公开函数，按文件序号执行，幂等）
- `console-api/internal/store/migration/0001_init.up.sql` + `0001_init.down.sql`：首版 schema 骨架（含 schema_versions 跟踪表 + 一张示例领域表 `console_meta` 演示 `schema_version` 列约定）
- `console-api/internal/store/redis/`：Redis client 封装（`NewClient` + `Ping` 健康检查；连接参数从 env / config 注入）
- `console-api/internal/store/schemaversion/`：`schema_version` 列约定 helper（领域记录写入 `schema_version` 列、读取时校验）
- 单元测试覆盖：migration up/down 行为、Redis 连接健康检查（用 miniredis 或 dockertest 启 local Postgres/Redis）、`schema_version` 写入/读取契约
- AC5 反指标证伪测试：grep 验证 `internal/store` 包不 import Core 内部包（D1 边界保护）

### Out Of Scope
- 各 feature 业务表的具体字段（search trace / eval result / memory operation record 等——随 Phase 3/5/6 增量 migration）
- migration 回滚验证压测、大数据量 migration（v1.0 单机部署不必）
- Redis 集群 / 哨兵模式（v1.0 单实例 — ADR-003）
- 数据加密 at-rest（v1.0 PRD §Constraints 不要求）
- store 接入 console-api `/healthz` 聚合（待 task-2.2 observability 引入统一健康聚合时再接）

## 4. Users / Actors

- **console-api 后端**：通过 `internal/store/*` 包做元数据 CRUD + 任务状态读写
- **平台运维**：执行 migration up / down（生产 / 测试环境）
- **ContextForge Core Adapter（Mock + 未来 Real）**：**不直接访问 store**（ADR-001 D1 反指标 — store 仅承载 Console 元数据）

## 5. Behavior Contract

migration up/down 行为；Redis 连接健康检查；持久化记录的 `schema_version` 写入/读取契约。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Decisions Log D3 + §Constraints（兼容性：元数据走 DB migration，持久化数据带 `schema_version`）
- `docs/decisions/adr-003-postgres-redis-persistence.md`（D3 数据持久化）
- `docs/specs/tasks/task-1.3-console-api.md`（上游：BFF 骨架接入 store）
- 对应 BDD：`test/features/store.feature`

### 5.2 Imports
- 标准库：`database/sql` / `context` / `time` / `errors` / `embed`（migration SQL 用 `//go:embed` 内嵌）
- 三方库（具体小版本由 worker 写 `NEEDS-DEP-task-1.4.md` 求助主 agent 加依赖 — R7）：
  - Postgres driver：`github.com/jackc/pgx/v5/stdlib`（v5 系列；通过 `database/sql` 接入避免锁定 pgx 原生 API）
  - Redis client：`github.com/redis/go-redis/v9`（v9 — 与 Core 已用版本对齐）
  - Migration 框架：`github.com/golang-migrate/migrate/v4` + `migrate/v4/database/postgres` + `migrate/v4/source/iofs`
  - 测试辅助：`github.com/stretchr/testify/require`（断言） + `github.com/alicebob/miniredis/v2`（Redis 单测替身）+ `github.com/ory/dockertest/v3`（可选，Postgres migration 集成测试用）

### 5.3 函数签名

```go
// console-api/internal/store/migration/migration.go
package migration

import (
    "context"
    "database/sql"
    "io/fs"
)

// Up 应用所有未执行的 up migration（按文件名序号升序）
func Up(ctx context.Context, db *sql.DB, sources fs.FS) error

// Down 回滚 steps 个 migration（按文件名序号降序）；steps=-1 表示回滚到 0
func Down(ctx context.Context, db *sql.DB, sources fs.FS, steps int) error

// Version 返回当前 migration 版本号 + dirty 标志（true 表示上次 migration 中断）
func Version(ctx context.Context, db *sql.DB) (version uint, dirty bool, err error)
```

```go
// console-api/internal/store/redis/redis.go
package redis

import (
    "context"

    goredis "github.com/redis/go-redis/v9"
)

// Config 是 Redis client 配置，从 env / config 注入
type Config struct {
    Addr     string // host:port
    Password string // 可空
    DB       int    // db number, default 0
}

// NewClient 构造 *goredis.Client（lazy 连接 — 真实连接发生在首次命令）
func NewClient(cfg Config) *goredis.Client

// Ping 健康检查（context deadline 控制超时）
func Ping(ctx context.Context, client *goredis.Client) error
```

```go
// console-api/internal/store/schemaversion/schemaversion.go
package schemaversion

// Column 是领域持久化记录上的 schema_version 列名常量
const Column = "schema_version"

// Versioned 是带 schema_version 的领域记录接口
type Versioned interface {
    SchemaVersion() uint
}

// WithVersion 把 record 的 SchemaVersion 写入 fields map 的 `schema_version` 键
func WithVersion(record Versioned, fields map[string]any)

// ValidateRead 校验 fields 中的 schema_version 与 expected 一致；
// dirty=true（不一致）→ 返回 error 含 expected / actual 上下文
func ValidateRead(fields map[string]any, expected uint) error
```

> ⚠️ worker 可在不破坏语义的前提下调整签名（如改变参数顺序、加可选 functional option）；改变语义（如增减返回值、改变错误处理路径）须走 §8.5 SPEC-DRIFT。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 1 验收): Postgres migration 可执行（up 应用首版 schema，down 可回滚）
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): Redis 连接可用（连接健康检查通过）
- [ ] **AC3** (PRD §Decisions Log D3 / §Constraints 兼容性): 领域持久化记录（search trace / eval result / memory operation record）预留并写入 `schema_version` 列
- [ ] **AC4** (PRD §Decisions Log D3): Console 元数据用 PostgreSQL（非 SQLite/纯内存）；Redis 用于任务状态/日志流/轻量队列
- [ ] **AC5** (PRD §Decisions Log D1 反指标): store 仅承载 Console 自身元数据，不读写 Core 内部数据库/索引文件

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.4.1 | TEST-1.4.1 | - | unit-test | **Waived** |
| AC2 | SCEN-1.4.2 | TEST-1.4.2 | - | unit-test | **Done** |
| AC3 | SCEN-1.4.3 | TEST-1.4.3 | - | unit-test | **Done** |
| AC4 | SCEN-1.4.4 | TEST-1.4.4 | - | unit-test | **Done** |
| AC5 | SCEN-1.4.5 | TEST-1.4.5 | - | unit-test | **Done** |

## 8. Risks

- **R5**（任务状态一致性，中·中）：Redis 任务状态须为后续 reconcile/心跳/TTL 留结构。
- **关联 Open Question**（Memory 治理数据策略）：memory operation record 保留期/软删除/可恢复影响 `schema_version` 设计——Ready 前与 Core owner/安全相关方确认。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-22
- **改动文件**：
  - `console-api/internal/store/migration/migration.go` (NEW)
  - `console-api/internal/store/migration/migration_test.go` (NEW)
  - `console-api/internal/store/migration/migrations/0001_init.up.sql` (NEW)
  - `console-api/internal/store/migration/migrations/0001_init.down.sql` (NEW)
  - `console-api/internal/store/redis/redis.go` (NEW)
  - `console-api/internal/store/redis/redis_test.go` (NEW)
  - `console-api/internal/store/schemaversion/schemaversion.go` (NEW)
  - `console-api/internal/store/schemaversion/schemaversion_test.go` (NEW)
  - `console-api/go.mod` (MODIFY)
  - `console-api/go.sum` (MODIFY)
- **commit 列表**：
  - `4df2d3a` feat(store): 实现 migration + redis + schemaversion 通过全部 5 个测试
  - `aad7b7c` test(store): 加 SCEN-1.4.1~1.4.5 共 5 个 RED 测试 + §5.3 函数签名骨架
  - `fda2021` chore(store): NEEDS-DEP-task-1.4 R7 处置归档（PR #13）
- **§9 Verification 结果**：
  - install: ✅ (console-api: go mod download ✅)
  - typecheck: ✅ (go vet ✅)
  - unit-test: 16 passed / 0 failed
- **剩余风险 / 未做项**：无
- **下游 task 影响**：无
- **Waiver 登记**：
  - **AC1 Waived**（TEST-1.4.1 真实 Postgres up/down container 测试）：
    - 豁免对象：AC1 / SCEN-1.4.1 / TEST-1.4.1 真实 Postgres migration up/down 容器测试（含 schema 实际应用 to Postgres 与回滚验证）
    - 原因：task-1.4 是 Phase 1 骨架阶段，真实 Postgres dockertest 测试需 docker daemon，CI 设置门槛高超出 "Phase 1 骨架可运行" 目标范围（主 agent 2026-05-22 裁决）
    - 替代验证：① TEST-1.4.4 grep `migrations/0001_init.up.sql` 内容（验证 5 张表 console_meta / workspaces / index_jobs / memory_operations / eval_runs + schema_version 列均存在）② TEST-1.4.5 静态 import 边界检查（D1 反指标）③ `migration.go` 函数签名 + `//go:embed migrations/*.sql` 实现到位（编译通过即证明 FS 链路就绪）
    - 补齐条件：task-7.3 integration 阶段引入 docker-compose CI 环境时补真测；或 task-2.2 observability 启 Postgres 健康检查时一并补
    - 负责人：主 agent (Claude Code) — 关联：task-7.3 spec §3 Scope 已注 docker-compose；本 Waiver 由 PR #12 主 agent 裁决评论锁定（issuecomment-4514034567）
