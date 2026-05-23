// task-3.2 §7 TEST-3.2.4 (AC4): v1.0 仅本地单用户，UI 不渲染团队/多用户/权限元素
import { describe, it, expect } from "vitest";
import { render } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import WorkspacesPage from "./workspaces-page";
import WorkspaceDetailPage from "./workspace-detail-page";
import IndexJobsPage from "./index-jobs-page";

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

const forbiddenTerms = ["team", "share", "permission", "role", "sso", "tenant", "组织"];

function assertNoMultitenancy(html: string) {
  for (const term of forbiddenTerms) {
    const re = new RegExp(`\\b${term}\\b`, "i");
    if (re.test(html)) {
      throw new Error(`渲染含多租户/权限元素: term=${term}`);
    }
  }
}

describe("TEST-3.2.4: v1.0 单用户 UI 不渲染团队/权限元素 (AC4)", () => {
  it("WorkspacesPage 不渲染团队/权限元素", () => {
    const { container } = render(<WorkspacesPage />, { wrapper });
    assertNoMultitenancy(container.innerHTML);
    expect(true).toBe(true);
  });

  it("WorkspaceDetailPage 不渲染团队/权限元素", () => {
    const { container } = render(<WorkspaceDetailPage params={{ id: "ws-1" }} />, { wrapper });
    assertNoMultitenancy(container.innerHTML);
    expect(true).toBe(true);
  });

  it("IndexJobsPage 不渲染团队/权限元素", () => {
    const { container } = render(<IndexJobsPage />, { wrapper });
    assertNoMultitenancy(container.innerHTML);
    expect(true).toBe(true);
  });
});
