// task-5.1 §3 — MemoryOpsHistoryPage：route /memory/ops-history。
// <OperationHistoryList> 列 operation records + 显示 schema_version badge
// （AC5 审计 trace）。可选 filter: memory_id / op_type。
"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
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
    <div data-testid="memory-ops-history-page" className="space-y-6">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Memory Operation History</h1>
        <button
          type="button"
          onClick={() => refetch()}
          disabled={isFetching}
          className="text-xs text-gray-600 hover:underline disabled:opacity-50"
        >
          {isFetching ? "刷新中…" : "刷新"}
        </button>
      </header>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">过滤</h2>
        <div className="grid grid-cols-2 gap-3">
          <div>
            <label htmlFor="hist-memory-id" className="block text-xs font-medium text-gray-600">
              Memory ID
            </label>
            <input
              id="hist-memory-id"
              value={memoryID}
              onChange={(e) => setMemoryID(e.target.value)}
              placeholder="（留空：不过滤）"
              className="mt-1 block w-full rounded border px-2 py-1 text-sm"
            />
          </div>
          <div>
            <label htmlFor="hist-op-type" className="block text-xs font-medium text-gray-600">
              Op Type
            </label>
            <select
              id="hist-op-type"
              value={opType}
              onChange={(e) => setOpType(e.target.value as (typeof OP_TYPES)[number])}
              className="mt-1 block w-full rounded border bg-white px-2 py-1 text-sm"
            >
              <option value="">（全部）</option>
              <option value="pin">pin</option>
              <option value="deprecate">deprecate</option>
              <option value="soft_delete">soft_delete</option>
            </select>
          </div>
        </div>
      </section>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">Records</h2>
        {isLoading ? (
          <p className="text-sm text-gray-500">加载中…</p>
        ) : error ? (
          <p className="text-sm text-red-600">加载失败：{(error as Error).message}</p>
        ) : (
          <OperationHistoryList records={records ?? []} />
        )}
      </section>
    </div>
  );
}
