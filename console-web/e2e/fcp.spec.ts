// task-7.5 (审计 P3) —— 真实 First Contentful Paint e2e benchmark。
// 替 tools/bench/web-fcp.sh 的 curl HTML round-trip 近似：用真浏览器（chromium）Performance
// Paint Timing API 取 first-contentful-paint startTime，断言 < 3s（task-7.3 AC5 / PRD §Constraints）。
// manual-only：需 stack 起（playwright.config baseURL :3000），不进 CI。

import { test, expect } from "@playwright/test";

const FCP_BUDGET_MS = 3000; // PRD §Constraints：前端首屏可交互 < 3s
const ROUTES = ["/", "/observability"];

// 预热服务端：production server 首次访问某路由有冷启动（serve/hydrate）开销，不代表稳态 FCP。
// 先用独立 page 各路由跑一遍丢弃，使后续测量落在 warm server 上（代表真实首屏）。
test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage();
  for (const path of ROUTES) {
    await page.goto(path, { waitUntil: "load" }).catch(() => {});
  }
  await page.close();
});

for (const path of ROUTES) {
  test(`FCP < ${FCP_BUDGET_MS}ms @ ${path}`, async ({ page }) => {
    await page.goto(path, { waitUntil: "load" });
    // 真实浏览器 First Contentful Paint（paint timing；非 curl HTML round-trip）。
    // evaluate 内轮询 paint entry（≤6s > 3s budget）防 race —— `load` 不保证 paint entry
    // 已可查（PerformanceObserver 异步注册 / hydration 可能晚于 load），直读可能返 null。
    const fcp = await page.evaluate(async () => {
      for (let i = 0; i < 120; i++) {
        const e = performance
          .getEntriesByType("paint")
          .find((p) => p.name === "first-contentful-paint");
        if (e) return e.startTime;
        await new Promise((r) => setTimeout(r, 50));
      }
      return null;
    });
    // 脚本 tools/bench/web-fcp.sh 解析此行写 benchmark doc
    console.log(`[fcp] ${path} = ${fcp}ms`);
    expect(fcp, "first-contentful-paint paint entry 应存在").not.toBeNull();
    expect(fcp as number).toBeLessThan(FCP_BUDGET_MS);
  });
}
