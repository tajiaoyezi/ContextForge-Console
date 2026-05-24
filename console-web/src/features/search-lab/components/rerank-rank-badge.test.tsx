// task-4.2 §6 AC2 TEST-4.2.2: <RerankRankBadge> 视觉变化 (before/after 升降)
import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { RerankRankBadge } from "./rerank-rank-badge";

describe("TEST-4.2.2: RerankRankBadge (AC2)", () => {
  it("after < before → 提升（绿 ↑）", () => {
    render(<RerankRankBadge before={5} after={1} />);
    const badge = screen.getByTestId("rerank-rank-badge");
    // 含 before / after 数字 + ↑ 箭头（提升方向；reskin 2026-05-24: green→--ok）
    expect(badge.textContent).toContain("5");
    expect(badge.textContent).toContain("1");
    expect(badge.textContent).toContain("↑");
    expect(badge.className).toMatch(/--ok|green/);
  });

  it("after > before → 降权（红 ↓）", () => {
    render(<RerankRankBadge before={1} after={8} />);
    const badge = screen.getByTestId("rerank-rank-badge");
    expect(badge.textContent).toContain("1");
    expect(badge.textContent).toContain("8");
    expect(badge.textContent).toContain("↓");
    expect(badge.className).toMatch(/--err|red/);
  });

  it("after === before → 不变（灰 →）", () => {
    render(<RerankRankBadge before={3} after={3} />);
    const badge = screen.getByTestId("rerank-rank-badge");
    expect(badge.textContent).toContain("3");
    expect(badge.textContent).toContain("→");
    expect(badge.className).toMatch(/--bg|--fg|gray/);
  });

  it("before/after 任一 null → '-' 占位 (D5 / R7)", () => {
    const { rerender } = render(<RerankRankBadge before={null} after={1} />);
    expect(screen.getByTestId("rerank-rank-badge").textContent).toContain("-");
    rerender(<RerankRankBadge before={1} after={null} />);
    expect(screen.getByTestId("rerank-rank-badge").textContent).toContain("-");
  });
});
