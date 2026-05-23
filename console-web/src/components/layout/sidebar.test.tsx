import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { Sidebar } from "./sidebar";

vi.mock("next/navigation", () => ({
  usePathname: () => "/",
}));

// SCEN-1.5.5 / AC5 — task-5.1 加 Memory 链接（9 项；MemoryOps 旧路径保留为兼容 link）。
describe("TEST-1.5.5: Sidebar contains 9 navigation entries (含 task-5.1 Memory)", () => {
  it("renders all 9 page links", () => {
    render(<Sidebar />);
    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(9);
    expect(links.map((l) => l.textContent)).toEqual([
      "Dashboard",
      "Workspaces",
      "Index Jobs",
      "Search Lab",
      "Memory",
      "MemoryOps",
      "Eval Reports",
      "Observability",
      "Settings",
    ]);
  });
});
