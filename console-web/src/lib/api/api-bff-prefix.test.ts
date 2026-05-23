// task-3.2 §7 TEST-3.2.5 (AC5): lib/api 全经 /api/v1/* BFF，不直 fetch Core
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import {
  listWorkspaces,
  createWorkspace,
  getWorkspace,
  updateWorkspaceConfig,
} from "./workspace";
import { listJobs, createJob, cancelJob, retryJob, getJob } from "./jobs";
import { getCoreHealth } from "./core-health";

const okResponse = (data: unknown): Response =>
  ({
    ok: true,
    status: 200,
    text: async () => "",
    json: async () => data,
  } as Response);

const mockWorkspace = {
  workspace_id: "ws-1",
  name: "test-ws",
  root_path: "/tmp/test",
  status: "ready",
  config_snapshot: {},
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
};

const mockJob = {
  job_id: "job-1",
  workspace_id: "ws-1",
  trigger_source: "console",
  status: "running",
  stage: "parse",
  processed_files: 0,
  total_files: 0,
  failed_files: [],
  skipped_files: [],
  error_message: null,
  started_at: null,
  finished_at: null,
  last_heartbeat_at: null,
};

describe("TEST-3.2.5: lib/api 全经 /api/v1/* BFF，不直 fetch Core (AC5)", () => {
  let fetchSpy: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchSpy = vi.fn(async (url: string | URL | Request, init?: RequestInit) => {
      const u = url.toString();
      const method = init?.method ?? "GET";
      // /workspaces 路径
      if (u.includes("/workspaces/") && u.includes("/config")) {
        return okResponse(mockWorkspace); // PATCH config → single
      }
      if (u.match(/\/workspaces\/[^/?]+/)) {
        return okResponse(mockWorkspace); // GET /workspaces/:id → single
      }
      if (u.includes("/workspaces")) {
        // POST /workspaces → single (create); GET /workspaces → array (list)
        return okResponse(method === "POST" ? mockWorkspace : [mockWorkspace]);
      }
      // /jobs 路径
      if (u.match(/\/jobs\/[^/?]+\/cancel/)) {
        return okResponse(null); // cancelJob: void
      }
      if (u.match(/\/jobs\/[^/?]+\/retry/)) {
        return okResponse(mockJob); // retryJob → single
      }
      if (u.match(/\/jobs\/[^/?]+(\?|$)/)) {
        return okResponse(mockJob); // GET /jobs/:id → single
      }
      if (u.includes("/jobs")) {
        // POST /jobs → single (create); GET /jobs → array (list)
        return okResponse(method === "POST" ? mockJob : [mockJob]);
      }
      if (u.includes("/health/core")) {
        return okResponse({
          status: "online",
          last_success: "2026-01-02T03:04:05.000Z",
          last_error: "",
          updated_at: "2026-01-02T03:04:05.000Z",
        });
      }
      return okResponse(null);
    });
    global.fetch = fetchSpy as unknown as typeof fetch;
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  function assertBffPrefix(callIdx: number) {
    const call = fetchSpy.mock.calls[callIdx] as [string | URL, RequestInit | undefined];
    const url = String(call[0]);
    expect(url).toMatch(/\/api\/v1\//);
  }

  it("listWorkspaces 调 /api/v1/workspaces", async () => {
    await listWorkspaces();
    assertBffPrefix(0);
  });

  it("createWorkspace 调 /api/v1/workspaces", async () => {
    await createWorkspace({ name: "x", root_path: "/tmp/x", allowlist: [], denylist: [] });
    assertBffPrefix(0);
  });

  it("getWorkspace 调 /api/v1/workspaces/:id", async () => {
    await getWorkspace("ws-1");
    assertBffPrefix(0);
  });

  it("updateWorkspaceConfig 调 /api/v1/workspaces/:id/config + 双因子", async () => {
    await updateWorkspaceConfig("ws-1", [], []);
    const call = fetchSpy.mock.calls[0] as [string | URL, RequestInit | undefined];
    const url = String(call[0]);
    expect(url).toMatch(/\/api\/v1\/workspaces\/ws-1\/config/);
    expect(url).toContain("confirm=true");
    const headers = call[1]?.headers as Record<string, string>;
    expect(headers["X-Confirm"]).toBe("yes");
  });

  it("listJobs/createJob/cancelJob/retryJob/getJob 全经 /api/v1/jobs", async () => {
    await listJobs();
    assertBffPrefix(0);
    fetchSpy.mockClear();
    await createJob("ws-1");
    assertBffPrefix(0);
    fetchSpy.mockClear();
    await cancelJob("job-1");
    const cancelCall = fetchSpy.mock.calls[0] as [string | URL, RequestInit | undefined];
    expect(String(cancelCall[0])).toContain("confirm=true");
    expect((cancelCall[1]?.headers as Record<string, string>)["X-Confirm"]).toBe("yes");
    fetchSpy.mockClear();
    await retryJob("job-1");
    assertBffPrefix(0);
    fetchSpy.mockClear();
    await getJob("job-1");
    assertBffPrefix(0);
  });

  it("getCoreHealth 调 /api/v1/health/core", async () => {
    await getCoreHealth();
    assertBffPrefix(0);
  });
});
