# SPEC-DRIFT — task-1.1 `tooling`（跨 task 收编记录）

> 状态：**待主 agent 确认收编**。task-1.5 实施过程中改动了 task-1.1 已交付的 `tools/` 交付物，
> 功能正确性已验证（task-1.1 self-test 10 passed / 0 failed），现交主 agent 裁决收编方式。

## 漂移事实

- **触发 task**：task-1.5 `console-web`（PR #3）
- **被改交付物**：task-1.1 `tooling` 创建的聚合脚本
  - `tools/s2v-typecheck.sh`（修改 1 行：console-web 腿 `pnpm -C console-web tsc --noEmit` → `pnpm -C console-web exec tsc --noEmit`）
  - `tools/test/s2v-scripts.test.sh`（修改 1 行：TEST-1.1.2 期望同步为 `pnpm -C console-web exec tsc --noEmit`）
- **修改 commit**：`4f6e2d9 refactor(tools): pnpm 11 兼容 …`
- **不在 task-1.5 §3 Scope**：task-1.5 §3 未声明改 `tools/`，属跨 task 改动

## 漂移原因

pnpm 11 弃用了隐式 `pnpm <bin>` 解析（`pnpm -C dir tsc` 不再自动走 `pnpm exec`），
导致 task-1.5 建 `console-web/package.json` 后 typecheck 腿首次真跑时报错：
`[ERR_PNPM_RECURSIVE_EXEC_FIRST_FAIL] Command "console-web" not found`。
修复须显式 `pnpm exec tsc`。

## 功能回归验证

```bash
bash tools/s2v-unit-test.sh
# → tooling self-test: s2v-scripts.test.sh
# ok   - TEST-1.1.1 ~ TEST-1.1.4e 全过（含 TEST-1.1.2 走新 exec 子命令断言通过）
# ---- s2v-scripts.test.sh: 10 passed / 0 failed ----
```

task-1.1 自测语义未被破坏，仅命令字符串对齐 pnpm 11 实际行为。

## 已同步消漂移

- `docs/s2v-adapter.md` §Commands HTML 注释（非业务字段）已同步：
  `pnpm -C console-web tsc --noEmit` → `pnpm -C console-web exec tsc --noEmit`
  （commit `d833079`）。

## 待主 agent 裁决

- **确认收编**：主 agent 认可 `4f6e2d9` 对 `tools/s2v-typecheck.sh` / `tools/test/s2v-scripts.test.sh`
  的 pnpm 11 兼容改动并入 task-1.5 PR（功能正确、未回归），本文件作为留痕归档。
- **或拆分**：主 agent 要求把该 tools 改动拆到独立 `chore/pnpm11-compat` 分支单独走 R6，
  task-1.5 PR rebase 后剔除该跨 task 改动。

> task agent 不自决收编/拆分方式，不重写 `4f6e2d9` 历史，等待主 agent 指令。
