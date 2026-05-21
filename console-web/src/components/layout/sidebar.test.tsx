import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { Sidebar } from "./sidebar";

vi.mock("next/navigation", () => ({
  usePathname: () => "/",
}));

// SCEN-1.5.5 / AC5
describe("TEST-1.5.5: Sidebar contains 8 navigation entries", () => {
  it("renders all 8 page links", () => {
    render(<Sidebar />);
    const links = screen.getAllByRole("link");
    expect(links).toHaveLength(8);
    expect(links.map((l) => l.textContent)).toEqual([
      "Dashboard",
      "Workspaces",
      "Index Jobs",
      "Search Lab",
      "MemoryOps",
      "Eval Reports",
      "Observability",
      "Settings",
    ]);
  });
});
