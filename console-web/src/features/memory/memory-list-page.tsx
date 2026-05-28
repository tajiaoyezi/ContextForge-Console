// task-5.1 §3 — MemoryListPage：route /memory。
// v1.0 redesign (PR #71): 220px scope sidebar + 主列表区 + design tokens；
// 保 MemoryListItem / MemoryScopeFilter 子组件不动保 TEST-5.1.1-fe 契约（data-testid="memory-list-item" / "active" badge 文字 / GET ?agent_id=&scope= URL）。
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { RefreshCw, History } from "lucide-react";

import { listMemory } from "@/lib/api/memory";
import { Button } from "@/components/ui/button";
import {
  MemoryScopeFilter,
  type MemoryScopeFilterValue,
} from "./components/memory-scope-filter";
import { MemoryListItem } from "./components/memory-list-item";

export default function MemoryListPage() {
  const [filter, setFilter] = useState<MemoryScopeFilterValue>({
    agent_id: "agent-mock",
    scope: "session",
    namespace: "",
    include_deleted: false,
  });

  const {
    data: memories,
    isLoading,
    error,
    refetch,
    isFetching,
  } = useQuery({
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
    <div
      data-testid="memory-list-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      {/* PageHead */}
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">记忆运维</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            按代理范围浏览 / 置顶 / 弃用 / 软删除记忆条目
          </p>
        </div>
        <Button variant="ghost" size="sm" asChild>
          <Link href="/memory/ops-history">
            <History size={13} /> 操作历史
          </Link>
        </Button>
      </header>

      {/* 220px scope sidebar + 1fr list */}
      <div
        className="grid min-h-0 flex-1 overflow-hidden"
        style={{ gridTemplateColumns: "260px 1fr" }}
      >
        <aside className="scroll-y border-r border-[var(--line-1)] bg-[var(--bg-1)] p-3">
          <div className="mb-2 text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)]">
            代理范围
          </div>
          <MemoryScopeFilter value={filter} onChange={setFilter} />
        </aside>

        <section className="scroll-y p-4">
          <div className="mb-3 flex items-center justify-between">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">
              记忆列表
              {memories ? (
                <span className="num ml-2 text-[var(--fg-4)]">
                  · {memories.length}
                </span>
              ) : null}
            </h2>
            <Button
              variant="ghost"
              size="xs"
              onClick={() => refetch()}
              disabled={isFetching}
            >
              <RefreshCw size={11} className={isFetching ? "animate-spin" : ""} />
              {isFetching ? "刷新中…" : "刷新"}
            </Button>
          </div>

          {isLoading ? (
            <p className="text-[12px] text-[var(--fg-3)]">加载中…</p>
          ) : error ? (
            <p
              className="rounded-[var(--radius)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]"
              role="alert"
            >
              加载失败：{(error as Error).message}
            </p>
          ) : memories && memories.length > 0 ? (
            <ul className="flex flex-col divide-y divide-[var(--line-1)] rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
              {/* ADR-022 D1 visual closure：pinned 项排前；同 pin 状态内按 updated_at 降序保 v1.0 既有顺序语义 */}
              {[...memories]
                .sort((a, b) => {
                  if (a.is_pinned !== b.is_pinned) return a.is_pinned ? -1 : 1;
                  return b.updated_at.localeCompare(a.updated_at);
                })
                .map((m) => (
                  <MemoryListItem key={m.memory_id} memory={m} />
                ))}
            </ul>
          ) : (
            <p className="text-[12px] text-[var(--fg-3)]">
              暂无记忆条目（按代理范围过滤后无结果）
            </p>
          )}
        </section>
      </div>
    </div>
  );
}
