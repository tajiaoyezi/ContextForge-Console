// task-5.1 §7 — lib/api/memory.ts Zod schema fail-closed + confirm:true 自动
// 双因子注入测试。
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import {
  listMemory,
  getMemory,
  pinMemory,
  deprecateMemory,
  softDeleteMemory,
  MemoryItemSchema,
} from "./memory";
import { SchemaValidationError } from "./_fetch";

const validMem = {
  memory_id: "mem-1",
  agent_scope: "agent-x/global",
  content_preview: "",
  source_type: "conversation",
  source_ref: "session-1",
  created_at: "2026-01-02T03:04:05.000Z",
  updated_at: "2026-01-02T03:04:05.000Z",
  hit_count: 5,
  status: "active",
};

describe("TEST-5.1-lib-memory: lib/api/memory.ts Zod + confirm 注入", () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("MemoryItemSchema 接受 9 字段全 valid 对象", () => {
    const parsed = MemoryItemSchema.safeParse(validMem);
    expect(parsed.success).toBe(true);
  });

  it("MemoryItemSchema fail-closed: 缺 memory_id → 解析失败", () => {
    const bad = { ...validMem, memory_id: undefined };
    const parsed = MemoryItemSchema.safeParse(bad);
    expect(parsed.success).toBe(false);
  });

  it("MemoryItemSchema fail-closed: hit_count 类型不对 → 解析失败", () => {
    const bad = { ...validMem, hit_count: "abc" };
    const parsed = MemoryItemSchema.safeParse(bad);
    expect(parsed.success).toBe(false);
  });

  // ADR-022 D4 兼容路径回归
  it("MemoryItemSchema legacy 响应（v0.9 daemon 缺 is_pinned key）→ fallback false", () => {
    // validMem 本来就不含 is_pinned，等价于 v0.9 daemon 响应
    const parsed = MemoryItemSchema.safeParse(validMem);
    expect(parsed.success).toBe(true);
    if (parsed.success) {
      expect(parsed.data.is_pinned).toBe(false);
    }
  });

  it("MemoryItemSchema new 响应（v0.10+ daemon 含 is_pinned: true）→ 读到 true", () => {
    const fresh = { ...validMem, is_pinned: true };
    const parsed = MemoryItemSchema.safeParse(fresh);
    expect(parsed.success).toBe(true);
    if (parsed.success) {
      expect(parsed.data.is_pinned).toBe(true);
    }
  });

  it("listMemory 注入 agent_id + scope query；fail-closed on schema drift", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
      json: async () => [validMem],
    } as Response);

    const got = await listMemory({ agent_id: "agent-x", scope: "session" });
    expect(got).toHaveLength(1);

    const calls = (global.fetch as ReturnType<typeof vi.fn>).mock.calls;
    expect(String(calls[0][0])).toContain("/api/v1/memory");
    expect(String(calls[0][0])).toContain("agent_id=agent-x");
    expect(String(calls[0][0])).toContain("scope=session");
  });

  it("listMemory schema drift → 抛 SchemaValidationError (fail-closed)", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
      json: async () => [{ memory_id: 123 }], // 字段类型错
    } as Response);

    await expect(listMemory({ agent_id: "x" })).rejects.toThrow(SchemaValidationError);
  });

  it("pinMemory **不**注入 X-Confirm / ?confirm=true（非破坏性）", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
    } as Response);

    await pinMemory("mem-1");

    const calls = (global.fetch as ReturnType<typeof vi.fn>).mock.calls;
    const [url, init] = calls[0];
    expect(String(url)).not.toContain("confirm=true");
    const headers = (init?.headers ?? {}) as Record<string, string>;
    expect(headers["X-Confirm"]).toBeUndefined();
  });

  it("deprecateMemory 自动注入 X-Confirm + ?confirm=true（破坏性）", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
    } as Response);

    await deprecateMemory("mem-1");

    const calls = (global.fetch as ReturnType<typeof vi.fn>).mock.calls;
    const [url, init] = calls[0];
    expect(String(url)).toContain("/api/v1/memory/mem-1/deprecate");
    expect(String(url)).toContain("confirm=true");
    const headers = (init?.headers ?? {}) as Record<string, string>;
    expect(headers["X-Confirm"]).toBe("yes");
  });

  it("softDeleteMemory 自动注入 X-Confirm + ?confirm=true（破坏性）", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
    } as Response);

    await softDeleteMemory("mem-1");

    const calls = (global.fetch as ReturnType<typeof vi.fn>).mock.calls;
    const [url, init] = calls[0];
    expect(String(url)).toContain("/api/v1/memory/mem-1/soft-delete");
    expect(String(url)).toContain("confirm=true");
    const headers = (init?.headers ?? {}) as Record<string, string>;
    expect(headers["X-Confirm"]).toBe("yes");
  });

  it("getMemory 调 GET /memory/:id", async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      status: 200,
      text: async () => "",
      json: async () => validMem,
    } as Response);

    const got = await getMemory("mem-1");
    expect(got.memory_id).toBe("mem-1");

    const calls = (global.fetch as ReturnType<typeof vi.fn>).mock.calls;
    expect(String(calls[0][0])).toContain("/api/v1/memory/mem-1");
  });
});
