import { describe, it, expect, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { CommandPalette } from "./command-palette";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));
vi.mock("next-themes", () => ({
  useTheme: () => ({ setTheme: vi.fn() }),
}));

// cmdk 内置 command-score fuzzy 算法 + Command.Item keywords prop 注入别名
// 守门 nav.ts / command-palette.tsx 中文 ↔ 英文 ↔ 缩写双向匹配契约
describe("CommandPalette · CmdK fuzzy keyword 匹配", () => {
  function renderPalette() {
    render(<CommandPalette open onOpenChange={() => {}} />);
    return screen.getByPlaceholderText(/搜索命令/);
  }

  it("默认 open 显 8 个 nav + 3 个 theme 共 11 项", () => {
    renderPalette();
    expect(screen.getByText("仪表盘")).toBeInTheDocument();
    expect(screen.getByText("工作区")).toBeInTheDocument();
    expect(screen.getByText("索引任务")).toBeInTheDocument();
    expect(screen.getByText("搜索实验室")).toBeInTheDocument();
    expect(screen.getByText("记忆")).toBeInTheDocument();
    expect(screen.getByText("评测报告")).toBeInTheDocument();
    expect(screen.getByText("可观测性")).toBeInTheDocument();
    expect(screen.getByText("设置")).toBeInTheDocument();
    expect(screen.getByText("切换为深色主题")).toBeInTheDocument();
    expect(screen.getByText("切换为浅色主题")).toBeInTheDocument();
    expect(screen.getByText("跟随系统主题")).toBeInTheDocument();
  });

  it("英文缩写 'ws' 匹配 工作区（keywords: workspaces / ws）", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "ws" } });
    expect(screen.getByText("工作区")).toBeInTheDocument();
  });

  it("英文 'eval' 匹配 评测报告（keywords: eval / evaluation / reports）", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "eval" } });
    expect(screen.getByText("评测报告")).toBeInTheDocument();
  });

  it("英文 'obs' 匹配 可观测性（keywords: observability / obs / telemetry）", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "obs" } });
    expect(screen.getByText("可观测性")).toBeInTheDocument();
  });

  it("英文 'mem' 匹配 记忆（keywords: memory / mem）", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "mem" } });
    expect(screen.getByText("记忆")).toBeInTheDocument();
  });

  it("英文 'dark' 匹配 切换为深色主题（keywords: dark / theme / 夜间）", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "dark" } });
    expect(screen.getByText("切换为深色主题")).toBeInTheDocument();
  });

  it("中文 '索引' 匹配 索引任务", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "索引" } });
    expect(screen.getByText("索引任务")).toBeInTheDocument();
  });

  it("不匹配字符串 'xyznomatch' 显 Empty 文案", () => {
    const input = renderPalette();
    fireEvent.change(input, { target: { value: "xyznomatch" } });
    expect(screen.getByText("未找到匹配项")).toBeInTheDocument();
  });
});
