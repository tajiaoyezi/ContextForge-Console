// ADR-022 D1 visual closure AC —— pin-sort util 单测：
//   (a) 混合 pinned/unpinned 数组排序正确；
//   (b) is_pinned 缺省（老 daemon fallback false）不 throw + 合理 fallback。
import { describe, it, expect } from "vitest";
import { sortMemoriesByPin } from "./memory-sort";
import type { MemoryItem } from "@/lib/api/memory";

function mk(memory_id: string, is_pinned: boolean, updated_at: string): MemoryItem {
  return {
    memory_id,
    agent_scope: "agent-default:session",
    content_preview: "",
    source_type: "fixture",
    source_ref: "memstore:1",
    created_at: "2026-01-01T00:00:00Z",
    updated_at,
    hit_count: 0,
    status: "active",
    is_pinned,
  };
}

describe("sortMemoriesByPin (ADR-022 visual closure)", () => {
  it("(a) 混合数组：pinned 排前，组内按 updated_at 降序", () => {
    const items = [
      mk("u-old", false, "2026-05-01T00:00:00Z"),
      mk("p-old", true, "2026-05-02T00:00:00Z"),
      mk("u-new", false, "2026-05-10T00:00:00Z"),
      mk("p-new", true, "2026-05-09T00:00:00Z"),
    ];
    expect(sortMemoriesByPin(items).map((m) => m.memory_id)).toEqual([
      "p-new", // pinned, updated_at 最新
      "p-old", // pinned
      "u-new", // unpinned, updated_at 较新
      "u-old", // unpinned
    ]);
  });

  it("(b) 全部 is_pinned=false（老 daemon fallback）不 throw，纯按 updated_at 降序", () => {
    const items = [
      mk("a", false, "2026-05-01T00:00:00Z"),
      mk("b", false, "2026-05-03T00:00:00Z"),
    ];
    expect(() => sortMemoriesByPin(items)).not.toThrow();
    expect(sortMemoriesByPin(items).map((m) => m.memory_id)).toEqual(["b", "a"]);
  });

  it("全部 pinned：仍按 updated_at 降序", () => {
    const items = [
      mk("x", true, "2026-05-01T00:00:00Z"),
      mk("y", true, "2026-05-05T00:00:00Z"),
    ];
    expect(sortMemoriesByPin(items).map((m) => m.memory_id)).toEqual(["y", "x"]);
  });

  it("不可变：不改原入参数组顺序", () => {
    const items = [mk("a", false, "2026-05-01T00:00:00Z"), mk("b", true, "2026-05-01T00:00:00Z")];
    const before = items.map((m) => m.memory_id);
    sortMemoriesByPin(items);
    expect(items.map((m) => m.memory_id)).toEqual(before);
  });

  it("空数组：返回空数组", () => {
    expect(sortMemoriesByPin([])).toEqual([]);
  });
});
