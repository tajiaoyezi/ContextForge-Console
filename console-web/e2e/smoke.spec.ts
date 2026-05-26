// v1.1 backlog #3 Phase 1 smoke e2e — 真浏览器验证核心 UI flow
//
// 跑前提：docker compose up -d 起 stack（console-web :3000 + console-api :8080
// + contextforge :48181 + postgres + redis + core-mock 全 healthy）
// 跑法：pnpm test:e2e
import { test, expect } from "@playwright/test";

// Sidebar 8 nav link 跳转 — 守门 PR #74 redesign + 5/24 i18n 后 nav 契约
test.describe("Sidebar 8 nav 跳转", () => {
  test("从首页能跳到 8 个 nav 目标页面", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByTestId("sidebar")).toBeVisible();

    // 序: 仪表盘 / 工作区 / 索引任务 / 搜索实验室 / 记忆 / 评测报告 / 可观测性 / 设置
    const navItems = [
      { label: "工作区", path: "/workspaces" },
      { label: "索引任务", path: "/jobs" },
      { label: "搜索实验室", path: "/search-lab" },
      { label: "记忆", path: "/memory" },
      { label: "评测报告", path: "/eval-reports" },
      { label: "可观测性", path: "/observability" },
      { label: "设置", path: "/settings" },
      { label: "仪表盘", path: "/" }, // 回到首页
    ];

    for (const { label, path } of navItems) {
      await page.getByRole("link", { name: label }).click();
      await expect(page).toHaveURL(path);
    }
  });
});

// CmdK 弹窗 + fuzzy 搜索 + Enter 跳转 — PR #80 + #94 ship 守门
test.describe("CmdK 命令面板", () => {
  test("Ctrl+K 触发弹窗 + 'ws' fuzzy → 工作区 + Enter 跳转", async ({ page }) => {
    await page.goto("/");

    // Ctrl+K (Win/Linux) 或 Meta+K (Mac) 触发
    await page.keyboard.press("Control+K");
    await expect(page.getByTestId("command-palette")).toBeVisible();

    // fuzzy "ws" → 工作区
    await page.keyboard.type("ws");
    const workspaceItem = page.getByRole("option", { name: /工作区/ });
    await expect(workspaceItem).toBeVisible();

    // Enter 跳转 → /workspaces
    await page.keyboard.press("Enter");
    await expect(page).toHaveURL("/workspaces");
  });

  test("Esc 关闭命令面板", async ({ page }) => {
    await page.goto("/");
    await page.keyboard.press("Control+K");
    await expect(page.getByTestId("command-palette")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("command-palette")).not.toBeVisible();
  });
});

// Dashboard 真接 BFF — PR #93 ship 守门（CoreCard / ActiveJobsKpi / LiveEvents 真接）
test.describe("Dashboard 真接 BFF", () => {
  test("Dashboard 渲染 + 显 '仪表盘' 标题 + 5 KPI 卡片", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByTestId("dashboard-page")).toBeVisible();
    await expect(page.getByRole("heading", { name: "仪表盘" })).toBeVisible();

    // 5 KPI 标签：核心 / 活跃任务 / 已索引块 / 记忆条目 / 平均召回率@10
    for (const label of ["核心", "活跃任务", "已索引块", "记忆条目", "平均召回率"]) {
      await expect(page.getByText(label).first()).toBeVisible();
    }
  });

  test("Sidebar CoreHealthCard 显示真接状态（在线/离线/加载中）", async ({ page }) => {
    await page.goto("/");
    // role="status" + aria-label="核心服务连接状态"
    const card = page.getByRole("status", { name: "核心服务连接状态" });
    await expect(card).toBeVisible();
    // 应含"核心 ·" 前缀
    await expect(card).toContainText("核心");
  });
});
