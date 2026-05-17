# SPEC-DRIFT — task-1.5 `console-web`

> 状态：**待主 agent / 用户裁决**。task agent 如实记录，不自行解决、不伪造证据、
> 不重写 git 历史、不自行 Waive 任何 AC。裁决前不改 §6 AC、不改 §7 AC2 状态、
> 不改顶部 Status。

---

## (A) RED commit `3f22c8b` 非真红 —— 违反 S2V TDD 铁律

### 事实

- commit `3f22c8b test(console-web): 加 TEST-1.5.1 ~ 1.5.5 的 RED 测试`
  仅新增 5 个文件（`git show 3f22c8b --stat` 实证）：
  - `console-web/src/app/page.test.tsx`
  - `console-web/src/components/layout/sidebar.test.tsx`
  - `console-web/src/hooks/use-health-query.test.tsx`
  - `console-web/src/test/setup.ts`
  - `console-web/src/test/stack-verification.test.ts`
- 该 commit **不含** `console-web/package.json`、`console-web/vitest.config.ts`、
  任何被测源码 stub（`src/app/page.tsx` / `src/lib/api-client.ts` / `src/hooks/use-health-query.ts` 等）。
- 后果：这些 .test 文件 import 的模块（`./use-health-query`、`@tanstack/react-query`、
  被测组件等）在该 commit 时全部不存在，且无 vitest 配置/依赖 → 即便跑测试也是
  「找不到文件 / 无法解析模块 / runner 起不来」，**不是断言失败的真 RED**。
- S2V TDD 铁律要求 RED commit 必须是「测试能跑起来、因断言/行为未实现而失败」。
  本 RED 是「编译/解析期就崩」，不构成有效失败基线。
- commit `1ca90e9 feat(console-web): 实现 Next.js 骨架通过全部 7 个测试`（GREEN）
  已覆盖该状态；git 历史是已发布 commit，**不可回写**（R6 禁 rebase -i / amend 旧 commit /
  reset --hard / push --force）。task agent 不重写历史。

### 交主 agent 裁决（二选一，task agent 不自决）

- **接受并留痕**：承认 RED 非真红属流程瑕疵，记录在案（本文件 + §10），
  作为 baseline 接受，不要求重做（GREEN 已证 7 测试现真实通过：
  `bash tools/s2v-unit-test.sh` → console-web 7 passed / 0 failed）。
- **要求重做 TDD**：主 agent 指示在**新** commit 上补一段可正确 RED→GREEN 的
  增量（不改旧历史），或新开 chore 分支重建 TDD 链。

---

## (B) AC2 假绿 —— mock 验证，端到端空链路未真验

### 事实

- §6 AC2 原文：「前端经 TanStack Query 调 `console-api` 最小读路径并渲染返回数据，
  **证明端到端空链路连通**」。
- §7 追踪表当前：`| AC2 | SCEN-1.5.2 | TEST-1.5.2 | - | unit-test | Done |`。
- TEST-1.5.2 实现 = `console-web/src/hooks/use-health-query.test.tsx`：第 21-25 行
  `global.fetch = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ status: "ok" }) })`
  —— 用 mock 替身，**未真实打到 console-api**。测试文件自身注释（第 17-18 行）已声明
  「task-1.3 尚未 merge，先用 mock 验证 TanStack Query 链路 / TODO: task-1.3 merge 后
  替换为真实 console-api 调用测试」。
- task-1.5 §Dependencies = task-1.1, task-1.3；adapter §Task 总索引中 **task-1.3 Status=Draft**
  （未实施，事实上对 task-1.5 形成 BLOCKED：真端到端链路无后端可连）。
- 结论：AC2「证明端到端空链路连通」**未被真实验证**，§7 AC2 标 Done 为**假绿**
  （仅证明 TanStack Query + fetch wrapper 在 mock 下的客户端行为，未证 console-web↔console-api 连通）。

### 交主 agent / 用户裁决（二选一，task agent 不自决）

- **AC2 → Waived**：主 agent 按 standard §12.3 / AGENTS「Waive 后留痕要求」五项登记
  （豁免对象 / 原因 / 替代验证 / 补齐条件 / 负责人），由主 agent 改 §7 AC2 状态与
  §10 Waiver 登记并走自 PR 自 merge。
- **保持 PR 开放**：本 PR 挂起，待 task-1.3 merge 后本 task agent rebase + 把
  TEST-1.5.2 替换为真实 `/healthz` 端点调用测试，真绿后再合。

> ⚠️ **裁决前 task agent 不做的事**：不改 §7 AC2 的 `Done`、不改顶部 `**Status**: Done`、
> 不改 §6 AC2、不自行 Waive、不删/改 TEST-1.5.2 的 mock。
> （注：§10「剩余风险」已有「AC2 真连 console-api 待 task-1.3 merge 后 rebase 收尾」
> 一条原始记录，本次硬化未改其措辞，仅在此 SPEC-DRIFT 升交裁决。）

---

## (C) 跨 task 改动 task-1.1 交付物 —— 应经 SPEC-DRIFT 收编

### 事实

- commit `4f6e2d9 refactor(tools): pnpm 11 兼容 …` 在 task-1.5 分支上修改了
  **task-1.1 `tooling` 的交付物**（`git show 4f6e2d9 --stat` 实证）：
  - `tools/s2v-typecheck.sh`：console-web 腿 `pnpm -C console-web tsc --noEmit`
    → `pnpm -C console-web exec tsc --noEmit`（pnpm 11 移除了隐式 `pnpm <bin>`，
    须 `pnpm exec`，否则 typecheck 腿报错）
  - `tools/test/s2v-scripts.test.sh`：TEST-1.1.2 期望同步为 `pnpm -C console-web exec tsc --noEmit`
  - `console-web/.npmrc`（+2 行，本次硬化已移除其中弱化项 `verify-deps-before-run=false`）
  - `console-web/pnpm-workspace.yaml`（-4 行）
- 功能正确性已验证：`bash tools/s2v-unit-test.sh` 的 leg0 tooling self-test
  **10 passed / 0 failed**（含 TEST-1.1.2 走新 `exec` 子命令断言通过），task-1.1
  自测未被破坏。
- 但 `tools/` 属 task-1.1（adapter §Task 总索引 task-1.1=tooling，Source areas `tools/`），
  task-1.5 跨 task 改其交付物，在 team 档下应经 **SPEC-DRIFT 交主 agent 确认收编**，
  而非由 task-1.5 直接夹带。本 task agent 据实登记，不重写该 commit（R6 禁改旧历史）。
- 另：本次硬化已同步消除由此引出的 adapter §Commands HTML 注释漂移
  （`docs/s2v-adapter.md` 注释里 `pnpm -C console-web tsc --noEmit` →
  `pnpm -C console-web exec tsc --noEmit`，与 4f6e2d9 实际脚本一致；该注释非 §6 AC
  业务字段，属允许修改范围）。

### 交主 agent 裁决（task agent 不自决）

- **确认收编**：主 agent 认可 4f6e2d9 对 `tools/s2v-typecheck.sh` /
  `tools/test/s2v-scripts.test.sh` 的 pnpm 11 兼容改动并入 task-1.5 PR（功能正确、
  task-1.1 self-test 仍 10/0），在 task-1.1 spec 留收编痕迹（如需）。
- **或拆分**：主 agent 要求把该 tools 改动拆到独立 chore/spec-fix 分支单独走 R6，
  task-1.5 PR rebase 后剔除该跨 task 改动。

---

## 汇总：交主 agent / 用户裁决清单

| 项 | 问题 | task agent 已做 | 待裁决 |
|---|---|---|---|
| A | RED `3f22c8b` 非真红（无 stub/config，import 全空） | 如实登记，不重写历史 | 接受留痕 / 要求重做 TDD |
| B | AC2 假绿（mock fetch，task-1.3 BLOCKED 未真验端到端） | 如实登记，不改 §7/Status/AC，不自 Waive | AC2→Waived / 保持 PR 开放待 task-1.3 |
| C | 跨 task 改 task-1.1 `tools/` 交付物（4f6e2d9） | 如实登记，已消 adapter 注释漂移 | 确认收编 / 拆分独立 PR |
