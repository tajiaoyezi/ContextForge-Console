// Regression (2026-05-30, found via live functional testing vs the real ContextForge daemon):
// a real index job MUST render on /jobs. Previously the BFF serialized
// failed_files/skipped_files as integer counts while the frontend Zod schema declared
// them as string[]; apiFetch is fail-closed, so EVERY real job failed validation and
// /jobs silently showed "暂无任务" (masked whenever the list was empty). See
// src/lib/api/jobs.test.ts for the deterministic unit guard.
//
// This e2e needs a live stack + auth — set PLAYWRIGHT_TOKEN (the console_api_token value)
// and optionally PLAYWRIGHT_API_BASE (default http://localhost:8080). Skipped otherwise,
// so it never breaks the no-stack run (same assumption as smoke.spec.ts).
import { test, expect } from "@playwright/test";

const TOKEN = process.env.PLAYWRIGHT_TOKEN;
const API = process.env.PLAYWRIGHT_API_BASE || "http://localhost:8080";

test.describe("/jobs 渲染真实 job（failed_files 计数契约回归）", () => {
  test.skip(!TOKEN, "needs a live stack + PLAYWRIGHT_TOKEN (console_api_token value)");

  test("seed 一个真 job 后 /jobs 显示任务行（非『暂无任务』）", async ({ page, context }) => {
    await context.addCookies([
      { name: "console_api_token", value: TOKEN!, domain: "localhost", path: "/", httpOnly: true, secure: false, sameSite: "Strict" },
    ]);
    const auth = { Authorization: `Bearer ${TOKEN}` };

    // ensure a workspace exists, then seed a job through the BFF
    let wsId = "regression-ws";
    const list = await page.request.get(`${API}/api/v1/workspaces`, { headers: auth });
    const wss = list.ok() ? await list.json() : [];
    if (Array.isArray(wss) && wss.length > 0) {
      wsId = wss[0].workspace_id;
    } else {
      const created = await page.request.post(`${API}/api/v1/workspaces`, { headers: auth, data: { name: wsId, root_path: process.cwd() } });
      if (created.ok()) wsId = (await created.json()).workspace_id;
    }
    const job = await page.request.post(`${API}/api/v1/jobs`, { headers: auth, data: { workspace_id: wsId } });
    expect(job.ok()).toBeTruthy();

    await page.goto("/jobs");
    await expect(page.getByTestId("index-jobs-page")).toBeVisible();
    // the regression: the list rejected real jobs and rendered empty.
    await expect(page.locator("tbody tr").first()).toBeVisible({ timeout: 10_000 });
    await expect(page.getByTestId("job-status-badge").first()).toBeVisible();
  });
});
