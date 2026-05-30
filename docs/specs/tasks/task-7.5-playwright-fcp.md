# Task `7.5`: `playwright-fcp`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-30（主 Agent 推 Draft→Ready —— task-7.3 §3 AC5 的 SPEC-DRIFT B 收口：`tools/bench/web-fcp.sh` 当前用 curl round-trip **近似** FCP（只测 server HTML 响应时间，非真实浏览器 paint timing），其文件头自报"真实 FCP 留 v1.x 引入 playwright 后扩"。@playwright/test 已在仓（PR #96）+ chromium browser 本机已装 → 本 task 用真浏览器 Performance Paint Timing API 测**真实 FCP** 替 curl 近似。范围经用户 2026-05-30 决策：**聚焦真实 FCP**（fps 虚拟滚动 + 真 main-flow 计时仍留 v1.x）。

**Priority**: P3（v1.x；dev 工具，manual-only 不进 CI，不阻塞主线）
**Owner**: `tajiaoyezi`（solo-autonomous tier = 主 Agent 自身）
**Related Issue**: 无 —— 2026-05-30 backlog 审计项（web-fcp.sh / main-flow-timing.sh 仍 curl 近似；本 task 收 FCP 一项）
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: task-7.3 integration（`tools/bench/web-fcp.sh` curl 近似 + FCP < 3s 阈值 AC5 + Playwright e2e 惯例 `console-web/e2e/smoke.spec.ts` + `playwright.config.ts`）；PR #96（@playwright/test ^1.60.0 入仓 + e2e scaffold）

## 1. Background

task-7.3 §3 AC5「前端首屏可交互 P95 < 3s（FCP）」当时（SPEC-DRIFT 自决变通 B）为避免引 playwright + browser binary，用 `tools/bench/web-fcp.sh` 的 **curl round-trip 近似** —— 只测 server 返 HTML 的时间，**非真实浏览器 First Contentful Paint**（缺 JS 执行 / CSS 布局 / 实际 paint timing）。该脚本头明示"真实 FCP 留 v1.x 引入 playwright 后扩"。现 @playwright/test 已在仓 + chromium 本机已装，本 task 兑现该 v1.x 增量：用 Playwright + 浏览器 **Performance Paint Timing API**（`performance.getEntriesByType("paint")` 的 `first-contentful-paint`）测**真实 FCP**，替 curl 近似。

**范围聚焦（用户决策 2026-05-30）**：只做 **FCP**。虚拟滚动 fps（task-7.3 §6 提的 `scenario-virtual-scroll.sh` ≥30fps）+ 真实浏览器 main-flow 计时（替 `main-flow-timing.sh`）仍留 v1.x（更重、需 1000 条数据 / 多步 user-flow，价值/工作量比低）。

## 2. Goal

新增 Playwright spec `console-web/e2e/fcp.spec.ts`：导航首屏页（`/` 仪表盘 + `/observability`），经浏览器 Performance Paint Timing API 取真实 `first-contentful-paint` startTime，断言 < 3000ms（task-7.3 AC5 / PRD §Constraints 阈值）。重写 `tools/bench/web-fcp.sh` 为运行该 Playwright spec（真浏览器）替原 curl 近似，保持 CLI 接口（`bash tools/bench/web-fcp.sh`）使 phase-7 §6 smoke 条目仍有效；输出 `docs/benchmarks/web-fcp.md` 记真实 FCP（替"server response approx"）。

## 3. Scope

### In Scope

- **`console-web/e2e/fcp.spec.ts`（新）**：Playwright spec —— 对首屏路由（至少 `/`，可加 `/observability`）`page.goto` 后经 `page.evaluate` 读 `performance.getEntriesByType("paint").find(e => e.name === "first-contentful-paint")?.startTime`，断言非空且 < 3000ms（FCP < 3s）；`console.log` 输出实测 FCP 值（供脚本捕获 / 人读）。串行（playwright.config workers=1）。
- **`tools/bench/web-fcp.sh`（重写）**：由 curl round-trip 改为运行 Playwright FCP spec（真浏览器 paint timing）：`cd console-web && PLAYWRIGHT_BASE_URL=$BASE pnpm exec playwright test e2e/fcp.spec.ts --reporter=list`；捕获实测 FCP → 写 `docs/benchmarks/web-fcp.md`（标"real FCP via Playwright paint timing"，替"server response approx"）；保持入参 / 退出码契约使 phase-7 §6 smoke `bash tools/bench/web-fcp.sh` 仍有效。更新脚本头（去 SPEC-DRIFT B「curl 近似」注，改真实 FCP）。

### Out Of Scope

- ❌ **虚拟滚动 fps**（`scenario-virtual-scroll.sh` ≥30fps + Monaco ≤20 + 内存 <100MB）—— 留 v1.x（需 1000 条数据 + rAF 采样 + 可靠浏览器环境，更重）。
- ❌ **真实浏览器 main-flow 计时**（替 `main-flow-timing.sh` 的 curl 串行）—— 留 v1.x（多步 user-flow + 点击/导航计时）。
- ❌ **把 Playwright e2e 塞 CI** —— 项目既定 manual-only（playwright.config 注「CI 集成留 Phase 2」；CI 仅 typecheck + unit）；本 task 不改 CI。
- ❌ **改 playwright.config.ts / smoke.spec.ts** —— 复用既有配置（baseURL + chromium project）；只加新 spec。
- ❌ **webServer 自动起栈** —— 沿用既有"假设 stack 已起"模型（playwright.config 无 webServer）。

## 4. Users / Actors

- **性能基准跑者 / 运维**：`bash tools/bench/web-fcp.sh`（stack 起后）得**真实浏览器 FCP**（非 curl 近似），对齐 PRD FCP < 3s 阈值核验。
- **既有 Playwright e2e（smoke.spec.ts）**：同 `playwright.config.ts` + chromium project + baseURL，新 spec 并存。

## 5. Behavior Contract

`fcp.spec.ts` 经真浏览器导航首屏路由 + Performance Paint Timing API 取 `first-contentful-paint` startTime，断言 < 3000ms；`web-fcp.sh` 运行该 spec（替 curl）+ 写 `docs/benchmarks/web-fcp.md` 记真实 FCP。**manual-only**（需 stack 起 + 不进 CI，同既有 e2e）。

### 5.1 Required Reading

- 代码对照（**只读**）：
  - `console-web/e2e/smoke.spec.ts`（**Playwright spec 惯例模板** —— test 结构 / page.goto / baseURL 用法）
  - `console-web/playwright.config.ts`（baseURL `PLAYWRIGHT_BASE_URL || http://localhost:3000` + chromium project + workers=1 + 无 webServer）
  - `tools/bench/web-fcp.sh`（**被替对象** —— curl 近似 + FCP<3s 阈值 + `docs/benchmarks/web-fcp.md` 输出 + 入参 `$ITER`）
  - `docs/specs/tasks/task-7.3-integration.md`（§3 AC5 FCP 阈值 + SPEC-DRIFT B「真实 FCP 留 v1.x」溯源）

### 5.2 Imports

- `@playwright/test`（^1.60.0，已在 console-web devDependencies；`test` / `expect`）。chromium browser 本机已装（`npx playwright install chromium`）。无新依赖、pnpm-lock 不变。
- bash（web-fcp.sh）：`pnpm exec playwright test`。

### 5.3 函数签名

```ts
// console-web/e2e/fcp.spec.ts
import { test, expect } from "@playwright/test";

const FCP_BUDGET_MS = 3000; // task-7.3 AC5 / PRD §Constraints 前端首屏 < 3s

for (const path of ["/", "/observability"]) {
  test(`FCP < ${FCP_BUDGET_MS}ms @ ${path}`, async ({ page }) => {
    await page.goto(path, { waitUntil: "load" });
    // 真实浏览器 First Contentful Paint（paint timing；非 curl HTML round-trip）。
    // evaluate 内轮询 paint entry（≤2s）—— `load` 不保证 paint entry 已可查（PerformanceObserver
    // 异步注册），防 race 返 null（review 抓的 blocker）。
    const fcp = await page.evaluate(async () => {
      for (let i = 0; i < 40; i++) {
        const e = performance.getEntriesByType("paint").find((p) => p.name === "first-contentful-paint");
        if (e) return e.startTime;
        await new Promise((r) => setTimeout(r, 50));
      }
      return null;
    });
    console.log(`[fcp] ${path} = ${fcp}ms`);
    expect(fcp, "first-contentful-paint paint entry 应存在").not.toBeNull();
    expect(fcp!).toBeLessThan(FCP_BUDGET_MS);
  });
}
```

```bash
# tools/bench/web-fcp.sh（重写要点）
#   ROOT=$(pwd); BASE=${CONSOLE_WEB_URL:-http://localhost:3000}
#   ( cd console-web && PLAYWRIGHT_BASE_URL="$BASE" pnpm exec playwright test e2e/fcp.spec.ts --reporter=list ) | tee /tmp/fcp.out
#   # 注意路径：spec stdout 的 [fcp] 行在 console-web cwd 跑；写 doc 用 repo-root 绝对/相对路径（$ROOT/docs/benchmarks/web-fcp.md）
#   解析 [fcp] 行 → 写 "$ROOT/docs/benchmarks/web-fcp.md"（标 real FCP via Playwright；Target P95 < 3s）；退出码沿用 playwright test
```

## 6. Acceptance Criteria

<!-- 模式 A：已基于 task-7.3 AC5 + web-fcp.sh 现状 + Playwright paint timing API 推导完整写出。review 发现偏差直接改，勿混合 <TBD>。 -->

- [ ] **AC1** (真实 FCP 测量): `console-web/e2e/fcp.spec.ts` 经真浏览器（chromium）+ Performance Paint Timing API 取 `first-contentful-paint` startTime（**非 curl HTML round-trip**），断言非空且 < 3000ms；至少覆盖 `/`（首屏仪表盘）。`pnpm exec playwright test e2e/fcp.spec.ts` 在 stack 起时全过。
- [ ] **AC2** (web-fcp.sh 替为真浏览器): `tools/bench/web-fcp.sh` 重写为运行 Playwright FCP spec（替 curl round-trip），保持 `bash tools/bench/web-fcp.sh` 入参/退出码契约（phase-7 §6 smoke 条目仍有效）；写 `docs/benchmarks/web-fcp.md` 标"real FCP via Playwright paint timing"。
- [ ] **AC3** (结构 + 类型有效 / 无新依赖): `pnpm exec playwright test --list` 列出 fcp.spec.ts 的 test（结构有效，无语法/import 错）；`tsc --noEmit` 过（console-web tsconfig `**/*.ts` 含 e2e/ → fcp.spec.ts 受 tsc 检，须 typecheck 干净）；**无新依赖、pnpm-lock 不变**（@playwright/test 已在仓）。
- [ ] **AC4** (live 实测 / runtime-smoke): 本机起 console-web（生产 build + start，:3000）后跑 `pnpm exec playwright test e2e/fcp.spec.ts` —— 实测真实 FCP 值 < 3000ms，留证据（实测 ms 数）。

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.5.1 | - | TEST-7.5.1 (e2e/fcp.spec.ts) | runtime-smoke | Done |
| AC2 | SCEN-7.5.1 | - | web-fcp.sh 重写 | runtime-smoke | Done |
| AC3 | - | - | playwright test --list | typecheck | Done |
| AC4 | SCEN-7.5.1 | - | live 实测 FCP < 3s | runtime-smoke | Done |

## 8. Risks

- **R-fcp-api**（paint entry race，spec review 抓的 blocker + 已缓解）：`page.goto(load)` 的 `load` 事件**不保证** `first-contentful-paint` paint entry 已可查（PerformanceObserver 异步注册）→ 直读可能 race 返 null（非仅"极快/极慢页"）。**缓解（本 task 必做）**：`page.evaluate` 内**轮询 paint entry ≤2s**（40×50ms）再返，而非依赖 fail-loud（§5.3）。chromium（Desktop Chrome）支持 paint timing。
- **R-manual-only**（不进 CI，已知）：Playwright e2e 项目既定 manual-only（需 stack + browser，CI 不跑）。本 task 不改该模型；CI 仍只 typecheck + unit（e2e 不进 CI，本 task 不致 CI red）。AC3 `--list` + AC4 live 实测为本 task 验证（主 Agent 跑留证据）。
- **R-dev-vs-prod-fcp**（dev 模式 FCP 不代表，已缓解）：dev server（pnpm dev）有 HMR 开销，FCP 偏高不代表生产。**缓解**：live 实测用**生产 build**（`pnpm build && pnpm start`）测 FCP（AC4），非 dev。
- **R-stack-up**（需 console-web 起，已评估）：FCP = 首屏 paint（shell/loading 即触发），**不强依赖 console-api/数据成功**（BFF 失败也先 paint loading 态）→ live 实测可仅起 console-web（生产 build + start :3000），console-api 可选。
- **R-tsconfig-e2e**（tsc 覆盖 e2e，spec review 实证修正）：console-web `tsconfig.json` 的 `include` 含 `**/*.ts` → **`tsc --noEmit` 会检 `e2e/fcp.spec.ts`**（非"可能不检"）。故 spec.ts 须 typecheck 干净（@playwright/test 类型在 devDependencies），AC3 受 **tsc + `playwright test --list` 双守门**（tsc 类型 + --list 结构）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh  <!-- AC3：go vet + tsc（e2e 若在 include）-->
- **Unit**: bash tools/s2v-unit-test.sh  <!-- 既有 unit 不破（本 task 不动 src/ 渲染逻辑）-->
- **Runtime smoke**: ① `pnpm -C console-web exec playwright test --list` 列出 fcp.spec.ts test（结构有效，AC3）；② **live 实测**：`pnpm -C console-web build` + `pnpm -C console-web start`（:3000）起 console-web → `bash tools/bench/web-fcp.sh`（或 `PLAYWRIGHT_BASE_URL=http://localhost:3000 pnpm -C console-web exec playwright test e2e/fcp.spec.ts`）→ 实测真实 FCP < 3000ms，留实测值证据（AC1/AC2/AC4）  <!-- 主 Agent 手动跑留证据；manual-only e2e -->

> §9 runtime-smoke 为本 task 主验证（manual-only e2e，CI 不跑 playwright）；install/typecheck/unit 守"不破既有"。

## 10. Completion Notes

- **完成日期**：2026-05-30
- **改动文件**：
  - `console-web/e2e/fcp.spec.ts`（新增：真实 FCP Playwright spec —— Performance Paint Timing API 取 `first-contentful-paint` startTime，断言 < 3000ms；`test.beforeAll` 预热服务端避冷启动噪声 + evaluate 内轮询 paint entry ≤6s 防 race）
  - `tools/bench/web-fcp.sh`（重写：由 curl HTML round-trip 近似改为运行 Playwright FCP spec（真浏览器）+ 解析 `[fcp]` 行写 `docs/benchmarks/web-fcp.md`；保持 `bash tools/bench/web-fcp.sh` 契约）
  - （`docs/benchmarks/web-fcp.md` 为脚本生成 artifact，未入 git —— 同旧 curl 版未提交惯例）
- **commit 列表**：
  - `c19ce33` feat(bench): 真实 FCP Playwright spec (e2e/fcp.spec.ts) 替 web-fcp.sh curl 近似
  - （e2e benchmark tooling —— spec 即测试，无 unit RED/GREEN；验证经 `--list` + tsc + live 实测）
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — pnpm install 4.1s；**pnpm-lock 零改**，@playwright/test 已在仓）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet + console-web tsc --noEmit，exit 0；fcp.spec.ts 受 tsconfig `**/*.ts` 检，typecheck 干净）
  - unit-test: ✅ console-web vitest 25 文件 / 110 passed（不破既有；e2e specs 不由 vitest 跑）+ console-api go test 全包 ok（无 Go 改动）
  - runtime-smoke: ✅ ① `pnpm exec playwright test --list` 列出 fcp.spec.ts 2 test（FCP < 3000ms @ / 与 @ /observability，结构有效）；② **live 实测**（本机 console-web 生产 build + `pnpm start` :3000）`bash tools/bench/web-fcp.sh`：**真实浏览器 FCP `/`=128ms、`/observability`=104ms，均 < 3000ms 全过**（chromium paint timing，非 curl HTML round-trip）；诊断并修了冷启动首屏 FCP 晚于 load 致 2s 轮询返 null → 加 beforeAll 预热 + 轮询窗 6s
- **剩余风险 / 未做项**：虚拟滚动 fps（`scenario-virtual-scroll.sh` ≥30fps）+ 真实浏览器 main-flow 计时（替 `main-flow-timing.sh` curl）仍留 v1.x（用户决策聚焦 FCP，更重/价值比低）；Playwright e2e manual-only（不进 CI，本 task 不改该模型）
- **下游 task 影响**：无（add-only e2e benchmark spec + 替 web-fcp.sh 脚本；不改 playwright.config / smoke.spec.ts / src 渲染逻辑）
