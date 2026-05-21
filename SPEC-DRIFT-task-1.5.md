# SPEC-DRIFT — task-1.5 `console-web`

> 状态：**已主 agent 裁决归档**（PR #3 review 后定档）。
> 三项流程瑕疵均已按既成事实归档，留痕供后续 audit；git 历史未重写（R6）。
>
> | 项 | 裁决 | 落实位置 |
> |---|---|---|
> | A — RED commit `3f22c8b` 非真红 | **接受留痕** | 本文件 §A + task-1.5 §10 |
> | B — AC2 mock 验证（非真 E2E） | **AC2 → Waived** | task-1.5 §7 / §10 Waiver 五项登记 |
> | C — 跨 task 改 task-1.1 `tools/` 交付物 | **确认收编** | 本文件 §C + 本 PR 内合并 |

---

## (A) RED commit `3f22c8b` 非真红 —— 接受留痕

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

### 裁决 ✅ 接受留痕

承认 RED 非真红属一次性流程瑕疵，作为 baseline 接受，**不要求重做**：
- GREEN 已证 7 测试现真实通过（`bash tools/s2v-unit-test.sh` → console-web 7 passed / 0 failed）；
- 后续 task 的 RED commit 必须含被测模块的可编译 stub + 测试运行配置，确保失败发生在
  「断言/行为未实现」而非「模块解析失败」（已写入本仓库 review 经验，task-1.6+ 适用）。

---

## (B) AC2 假绿 —— AC2 → Waived（已执行）

### 事实

- §6 AC2 原文：「前端经 TanStack Query 调 `console-api` 最小读路径并渲染返回数据，
  **证明端到端空链路连通**」。
- TEST-1.5.2 实现 = `console-web/src/hooks/use-health-query.test.tsx`：第 21-25 行
  `global.fetch = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ status: "ok" }) })`
  —— 用 mock 替身，**未真实打到 console-api**。测试文件自身注释（第 17-18 行）已声明
  「task-1.3 尚未 merge，先用 mock 验证 TanStack Query 链路 / TODO: task-1.3 merge 后
  替换为真实 console-api 调用测试」。
- task-1.5 §Dependencies = task-1.1, task-1.3；adapter §Task 总索引中 **task-1.3 Status=Draft**
  （未实施，事实上对 task-1.5 形成 BLOCKED：真端到端链路无后端可连）。
- 结论：AC2「证明端到端空链路连通」**未被真实验证**，仅证明 TanStack Query + fetch wrapper
  在 mock 下的客户端行为。

### 裁决 ✅ AC2 → Waived

主 agent 按 standard §12.3 / AGENTS「Waive 后留痕要求」五项登记落地：
- §7 追踪表 AC2 Status 改为 `Waived`；
- §10 追加 Waiver 五项（豁免对象 / 原因 / 替代验证 / 补齐条件 / 负责人）；
- 顶部 Status 维持 `Done`（其余 AC 仍 Done，仅 AC2 Waived）；
- TEST-1.5.2 mock 未删改，待 task-1.3 merge 后替换为真实 `/healthz` 调用测试 → AC2 取消 Waived 改为 Done。

---

## (C) 跨 task 改动 task-1.1 交付物 —— 确认收编

### 事实

- commit `4f6e2d9 refactor(tools): pnpm 11 兼容 …` 在 task-1.5 分支上修改了
  **task-1.1 `tooling` 的交付物**（`git show 4f6e2d9 --stat` 实证）：
  - `tools/s2v-typecheck.sh`：console-web 腿 `pnpm -C console-web tsc --noEmit`
    → `pnpm -C console-web exec tsc --noEmit`（pnpm 11 移除了隐式 `pnpm <bin>`，
    须 `pnpm exec`，否则 typecheck 腿报错）
  - `tools/test/s2v-scripts.test.sh`：TEST-1.1.2 期望同步为 `pnpm -C console-web exec tsc --noEmit`
- 功能正确性已验证：`bash tools/s2v-unit-test.sh` 的 leg0 tooling self-test
  **10 passed / 0 failed**（含 TEST-1.1.2 走新 `exec` 子命令断言通过），task-1.1
  自测未被破坏。
- `tools/` 虽属 task-1.1（adapter §Task 总索引 task-1.1=tooling，Source areas `tools/`），
  本次跨 task 改动属 pnpm 11 兼容性 hotfix（task-1.5 首次真跑前端 typecheck 时才暴露），
  在 team 档下经 **SPEC-DRIFT 主 agent 确认收编**。本 task agent 不重写该 commit（R6 禁改旧历史）。
- 已同步消除由此引出的 adapter §Commands HTML 注释漂移
  （`docs/s2v-adapter.md` 注释里 `pnpm -C console-web tsc --noEmit` →
  `pnpm -C console-web exec tsc --noEmit`，与 4f6e2d9 实际脚本一致；该注释非 §6 AC
  业务字段，属允许修改范围）。

### 裁决 ✅ 确认收编

主 agent 认可 `4f6e2d9` 对 `tools/s2v-typecheck.sh` / `tools/test/s2v-scripts.test.sh`
的 pnpm 11 兼容改动并入 task-1.5 PR（功能正确、task-1.1 self-test 仍 10/0）。
本文件作为收编痕迹归档；task-1.1 spec 不另回填（pnpm 11 兼容属环境基线漂移，
非 task-1.1 §6 AC 业务字段变更）。
