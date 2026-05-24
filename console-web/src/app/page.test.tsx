import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import DashboardPage from "./page";

// SCEN-1.5.1 / AC1 (i18n 2026-05-24: Dashboard → 仪表盘)
describe("TEST-1.5.1: Dashboard page renders without error", () => {
  it("renders 仪表盘 text", () => {
    render(<DashboardPage />);
    expect(screen.getByTestId("dashboard-page")).toHaveTextContent("仪表盘");
  });
});
