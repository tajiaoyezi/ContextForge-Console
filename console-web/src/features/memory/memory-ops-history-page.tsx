// task-5.1 §3 — MemoryOpsHistoryPage：route /memory/ops-history。
// <OperationHistoryList> 列 operation records + 显示 schema_version badge
// （AC5 审计 trace）。可选 filter: memory_id / op_type。
// reskin 2026-05-24: dark + design tokens；保 data-testid 契约。
"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { RefreshCw } from "lucide-react";
import { listOperationHistory, type OpsHistoryFilter } from "@/lib/api/memory-ops";
import { OperationHistoryList } from "./components/operation-history-list";

const OP_TYPES = ["", "pin", "deprecate", "soft_delete"] as const;

export default function MemoryOpsHistoryPage() {
  const [memoryID, setMemoryID] = useState("");
  const [opType, setOpType] = useState<(typeof OP_TYPES)[number]>("");

  const filter: OpsHistoryFilter = {
    ...(memoryID ? { memory_id: memoryID } : {}),
    ...(opType ? { op_type: opType as "pin" | "deprecate" | "soft_delete" } : {}),
  };

  const { data: records, isLoading, error, refetch, isFetching } = useQuery({
    queryKey: ["memory-ops-history", filter],
    queryFn: () => listOperationHistory(filter),
  });

  return (
    <div data-testid="memory-ops-history-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">记忆操作历史</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            schema_version 审计追溯 · 按记忆 ID 或操作类型过滤
          </p>
        </div>
        <button
          type="button"
          onClick={() => refetch()}
          disabled={isFetching}
          className="inline-flex items-center gap-1.5 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-3 py-1 text-[12px] text-[var(--fg-2)] hover:bg-[var(--bg-2)] disabled:opacity-50"
        >
          <RefreshCw size={12} className={isFetching ? "animate-spin" : ""} />
          {isFetching ? "刷新中…" : "刷新"}
        </button>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-4xl flex-col gap-4">
          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">过滤</h2>
            </header>
            <div className="grid grid-cols-2 gap-3 p-4">
              <div>
                <label
                  htmlFor="hist-memory-id"
                  className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
                >
                  记忆 ID
                </label>
                <input
                  id="hist-memory-id"
                  value={memoryID}
                  onChange={(e) => setMemoryID(e.target.value)}
                  placeholder="（留空：不过滤）"
                  className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:border-[var(--line-focus)] focus:outline-none"
                />
              </div>
              <div>
                <label
                  htmlFor="hist-op-type"
                  className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]"
                >
                  操作类型
                </label>
                <select
                  id="hist-op-type"
                  value={opType}
                  onChange={(e) => setOpType(e.target.value as (typeof OP_TYPES)[number])}
                  className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] focus:border-[var(--line-focus)] focus:outline-none"
                >
                  <option value="" className="bg-[var(--bg-1)] text-[var(--fg-1)]">（全部）</option>
                  <option value="pin" className="bg-[var(--bg-1)] text-[var(--fg-1)]">pin</option>
                  <option value="deprecate" className="bg-[var(--bg-1)] text-[var(--fg-1)]">deprecate</option>
                  <option value="soft_delete" className="bg-[var(--bg-1)] text-[var(--fg-1)]">soft_delete</option>
                </select>
              </div>
            </div>
          </section>

          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">记录</h2>
            {isLoading ? (
              <p className="text-[12px] text-[var(--fg-3)]">加载中…</p>
            ) : error ? (
              <p
                className="rounded-[var(--radius)] border border-[var(--err)] bg-[var(--err-soft)] p-3 text-[12px] text-[var(--fg-1)]"
                role="alert"
              >
                加载失败：{(error as Error).message}
              </p>
            ) : (
              <OperationHistoryList records={records ?? []} />
            )}
          </section>
        </div>
      </div>
    </div>
  );
}
