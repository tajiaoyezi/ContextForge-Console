import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import DashboardPage from "./page";

// SCEN-1.5.1 / AC1
describe("TEST-1.5.1: Dashboard page renders without error", () => {
  it("renders Dashboard text", () => {
    render(<DashboardPage />);
    expect(screen.getByTestId("dashboard-page")).toHaveTextContent("Dashboard");
  });
});
