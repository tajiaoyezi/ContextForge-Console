// task-5.1 §3 — MemoryListPage：route /memory。
// <MemoryScopeFilter> 选 agent_id + scope（默认 "session"）→ 列表渲染
// <MemoryListItem>（badge / hit_count / source_type）→ 点 item 跳详情。
// 默认 include_deleted=false（隐藏 soft_deleted）。
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { listMemory } from "@/lib/api/memory";
import { MemoryScopeFilter, type MemoryScopeFilterValue } from "./components/memory-scope-filter";
import { MemoryListItem } from "./components/memory-list-item";

export default function MemoryListPage() {
  const [filter, setFilter] = useState<MemoryScopeFilterValue>({
    agent_id: "agent-mock",
    scope: "session",
    namespace: "",
    include_deleted: false,
  });

  const { data: memories, isLoading, error, refetch, isFetching } = useQuery({
    queryKey: ["memory", filter],
    queryFn: () =>
      listMemory({
        agent_id: filter.agent_id,
        scope: filter.scope,
        namespace: filter.namespace || undefined,
        include_deleted: filter.include_deleted,
      }),
    enabled: filter.agent_id.length > 0,
  });

  return (
    <div data-testid="memory-list-page" className="space-y-6">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Memory</h1>
        <Link
          href="/memory/ops-history"
          className="text-sm text-blue-700 hover:underline"
        >
          查看 Operation History →
        </Link>
      </header>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">按 agent scope 过滤</h2>
        <MemoryScopeFilter value={filter} onChange={setFilter} />
      </section>

      <section className="rounded border p-4">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">Memory 列表</h2>
          <button
            type="button"
            onClick={() => refetch()}
            disabled={isFetching}
            className="text-xs text-gray-600 hover:underline disabled:opacity-50"
          >
            {isFetching ? "刷新中…" : "刷新"}
          </button>
        </div>
        {isLoading ? (
          <p className="text-sm text-gray-500">加载中…</p>
        ) : error ? (
          <p className="text-sm text-red-600">加载失败：{(error as Error).message}</p>
        ) : memories && memories.length > 0 ? (
          <ul className="divide-y">
            {memories.map((m) => (
              <MemoryListItem key={m.memory_id} memory={m} />
            ))}
          </ul>
        ) : (
          <p className="text-sm text-gray-500">暂无 memory（按 agent scope 过滤后无结果）</p>
        )}
      </section>
    </div>
  );
}
