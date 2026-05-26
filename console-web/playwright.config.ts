import { defineConfig, devices } from "@playwright/test";

// v1.1 backlog #3 Phase 1 — 本地 smoke e2e
// 假设：docker compose up -d 起的 stack (console-web :3000 + console-api :8080)
// CI 集成留 Phase 2（等 GitHub Actions infra 稳）
// Phase 3 扩 coverage（含 X-Confirm dialog / SSE 流 / 等 ContextForge v0.8 S2/S3 fix）

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false, // 串行跑（共享 stack 状态）
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: process.env.CI ? "github" : "list",
  timeout: 30_000,
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || "http://localhost:3000",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    actionTimeout: 5_000,
    navigationTimeout: 15_000,
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
});
