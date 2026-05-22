# BLOCKED — issue-14

## 卡住的步骤

dispatch §任务步骤 step 3「基线绿（§3 step 3）」：

```bash
bash -c 'source docs/s2v/scripts/lib/preflight.sh; source docs/s2v/scripts/lib/verify.sh; s2v_baseline_green "console-api/ console-web/"'
```

`s2v-install.sh` 在 `console-web` 腿 `pnpm install` 阶段失败（先于任何 typecheck / test 腿）。

## 失败证据

```
[s2v-install] console-web: pnpm -C console-web install
 ERR_PNPM_UNSUPPORTED_ENGINE  Unsupported environment (bad pnpm and/or Node.js version)

Your pnpm version is incompatible with "console-web".
Expected version: >=10.0.0 <12.0.0
Got: 9.15.9

Your Node version is incompatible with "console-web".
Expected version: >=20.0.0 <26.0.0
Got: v26.1.0
```

## 当前环境实测

| 工具 | 实际 | console-web/package.json engines | 状态 |
|---|---|---|---|
| pnpm | 9.15.9 | `>=10.0.0 <12.0.0` | ❌ 低于下限 |
| node | v26.1.0 | `>=20.0.0 <26.0.0` | ❌ 越过上限 |

## 已尝试方案

无 — dispatch 硬约束「任何环境/工具链问题 → 写 BLOCKED 退出，不修复」。未尝试 `pnpm i -g pnpm@11` / `nvm install 25` / 任何环境改动。

## 当前假设

- **根因**：本地 dev 环境的 pnpm / Node 版本与 `console-web` 在 phase-1 task-1.3 或近期 chore 中提升后的 engines 范围不兼容；与 issue #14 修复内容（`console-api/internal/store/migration/migration.go` Go 代码）**无关**。
- **影响范围**：仅 `console-web` install 腿；`console-api`（Go）腿独立可跑，本次修复全部工作都在 Go 端。
- **证据**：错误来自 `pnpm install` 严格 engines 校验；console-api `go mod download` 未失败（错误在 console-web 腿打印之前已通过）。

## 主 agent 决策需求

请在以下选项中择一裁决并通知 worker 继续：

- **选项 A**：主 agent / 用户升级本地工具链（建议 `pnpm i -g pnpm@11` + `nvm install 22 && nvm use 22`），再 dispatch 重新派工 → 我重跑 `s2v_baseline_green` 全套绿后正常 RED→GREEN
- **选项 B**：允许 chore 仅跑 `console-api` 腿基线（issue #14 是纯 Go 修复，console-web 不在 scope；类似 R7 chore/dep 不需要 console-web 验证），dispatch 写"`s2v_baseline_green console-api/`"（去掉 `console-web/`）→ 我继续
- **选项 C**：放弃 issue #14（不在 Phase 3 实施前修复，task-3.1/3.2 dispatch 时直接含修复 + 测试）

## 当前测试 / 代码状态

- **未触动任何文件**：未创建 `migration_version_test.go`、未改 `migration.go`、未 commit / push（本 md 为唯一改动）
- 红测试预期位置：`console-api/internal/store/migration/migration_version_test.go`（待 unblock 后创建）
- 实施代码位置：`console-api/internal/store/migration/migration.go:89-101`（待 unblock 后改 `Version()`）

## 设计预案（供主 agent 参考，确认方案后即可继续）

- 测试基础设施：stdlib-only `database/sql/driver` fake driver（无 sqlmock / testcontainers 等新依赖；不动 go.sum，符合 R7）
- TEST-14.1：fake driver 捕获 SQL 字符串 → 断言含 `ORDER BY` + `DESC`
- TEST-14.2：fake driver 返空 rows → `sql.ErrNoRows` 路径 → 期望 `(0, false, nil)`（注：pre-fix 也满足，属regression-lock test）
- TEST-14.3：fake driver 返 sentinel error → 期望 wrapped error 含 `query schema_migrations` + `errors.Is(err, sentinel)`

## 协议出口

按 AGENTS.md §8 + dispatch §"卡住" → 写 BLOCKED + 退出 worktree + 等主 agent。
本 BLOCKED md 已 commit + push 到 `chore/issue-14-migration-version` 分支（不开 PR — 无业务代码改动；主 agent 通过 `gh api repos/tajiaoyezi/ContextForge-Console/contents/BLOCKED-issue-14.md?ref=chore/issue-14-migration-version` 或 fetch 后读取）。
