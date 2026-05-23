# NEEDS-DEP — task-7.3 integration

**触发**：task-7.3 §5.2 Imports / §3 Scope 引入 `@playwright/test`（前端 dev dependency；主流程计时 + 虚拟滚动帧率测）。
**状态**：✅ owner 批准（2026-05-23 / chore/draft-spec-batch PR #51）
**生命周期**：本文件由 task-7.3 worker 实施完工后 git rm（R7 协议 / §8.5 闭环规范）。

## 新增依赖

| 包名 | 版本范围 | 类型 | 装到哪 |
|---|---|---|---|
| `@playwright/test` | `^1.4x.x`（最新 stable） | dev dependency（生产 binary 不含） | `console-web/package.json` `devDependencies` |

附：`pnpm exec playwright install` 一次性下载浏览器 binary（Chromium / Firefox / Webkit）到 `~/.cache/ms-playwright/`，不进 npm dependencies。

## 用途

task-7.3 §3 In Scope + §5.3 明示：
- **主流程 < 3min 计时验收**（AC6 / PRD §Success Metrics 主指标）：`tools/integration/main-flow-timing.sh` 调用 playwright 自动化 1-7 步主流程（打开 → 选 workspace → query → 看 results → 点 trace → 定位根因）→ 30 次跑 → P50/P95 ≤ 180s
- **1000 条虚拟滚动帧率测**（AC4 边界 / R6）：`tools/integration/scenario-virtual-scroll.sh` 起 playwright headless chromium → DevTools Protocol 测帧率 + Monaco 实例数 + 内存增长

具体用法（task-7.3 §5.3）：

```bash
# tools/integration/main-flow-timing.sh
pnpm --filter console-web exec playwright test --grep "main-flow-happy-path" --reporter=json
```

```typescript
// console-web/tests/playwright/main-flow.spec.ts (本 task 新建)
import { test, expect } from '@playwright/test';

test('main-flow-happy-path', async ({ page }) => {
  await page.goto('http://localhost:3000');
  // ...1-7 步 + perf measurement
});
```

## ADR 一致性论证

- **D6 (ADR-006 测试工具链)** 明示 "前端 Vitest+Playwright"；本依赖**与 D6 直接对齐**
  - 注：task-1.5 console-web 在 R7 时只引入了 Vitest，未实装 Playwright（留接口位）；task-7.3 是 D6 Playwright 部分的实装关
- **D2 (ADR-002 前端 Go 栈)** 测试栈与 Playwright 兼容（Next.js + Playwright 是 Next 官方推荐 E2E 工具）
- **D5 (ADR-005 secure-by-default)** 不受影响：Playwright 仅用于本地 E2E 测，不外发；不进生产 binary

## 拒绝候选

| 候选 | 拒绝理由 |
|---|---|
| `cypress` | 与 D6 选 Playwright 冲突；Cypress 单浏览器（Electron），Playwright 多浏览器（Chromium / Firefox / Webkit）覆盖 PRD §Constraints 平台 "Chrome / Edge / Firefox / Safari 最新稳定版" 更全 |
| `puppeteer` | 仅 Chromium；frame rate API 不如 Playwright Trace 完整 |
| 仅 Vitest + jsdom | jsdom 不支持真实 layout / rendering；无法测虚拟滚动帧率（jsdom 没有 viewport） |
| 手写 Node.js fetch 自动化 | 无法测前端 UI 交互（点击 / 路由跳转 / Monaco 实例渲染） |

## owner approve audit（2026-05-23）

owner = `tajiaoyezi`，在 chore/draft-spec-batch PR #51 内审阅本 NEEDS-DEP + task-7.3 spec §3/§5.3 全部内容后批准。

理由：
1. D6 实装关 / 工具链一致
2. PRD §Success Metrics 主指标 < 3min 计时 + R6 虚拟滚动帧率测唯一可信手段
3. dev dependency，不进生产 binary
4. 多浏览器覆盖 PRD §Constraints 平台目标

worker 实施 task-7.3 时：
1. 直接 `pnpm --filter console-web add -D @playwright/test`
2. `pnpm --filter console-web exec playwright install --with-deps`（首次需下浏览器）
3. 创建 `console-web/playwright.config.ts` + `tests/playwright/main-flow.spec.ts` + `tests/playwright/virtual-scroll.spec.ts`
4. 在本 NEEDS-DEP 末尾追加 "Implemented: <commit-hash>" 行后 git rm 闭环本文件
