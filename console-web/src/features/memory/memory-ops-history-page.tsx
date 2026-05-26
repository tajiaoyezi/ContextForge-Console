// task-5.1 §3 — MemoryOpsHistoryPage：route /memory/ops-history。
// <OperationHistoryList> 列 operation records + 显示 schema_version badge
// （AC5 审计 trace）。可选 filter: memory_id / op_type。
// reskin 2026-05-24: dark + design tokens；保 data-testid 契约。
//
// PR-D (v0.8 2026-05-27 ADR-021): 数据源主路径切到
// GET /api/v1/observability/events?event_type=memory.* (Core ADR-021 memory.* event
// 桥接消费)；fallback 仍为 GET /api/v1/memory-ops/history 保 daemon 未上 ADR-021 时不退化。
// Event → MemoryOperation 映射：
//   - op_type ← payload_json.op ∨ event_type 后缀 (memory.pin → "pin")
//   - memory_id ← payload_json.memory_id ∨ message 文本兜底抓 "memory=<id>"
//   - actor ← payload_json.actor ∨ event.source
//   - schema_version ← payload_json.schema_version ∨ "v1"
"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { RefreshCw } from "lucide-react";
import {
  listOperationHistory,
  type MemoryOperation,
  type OpsHistoryFilter,
} from "@/lib/api/memory-ops";
import {
  listEvents,
  type ObservabilityEvent,
} from "@/lib/api/observability";
import { OperationHistoryList } from "./components/operation-history-list";

const OP_TYPES = ["", "pin", "unpin", "deprecate", "soft_delete"] as const;
type OpTypeFilter = (typeof OP_TYPES)[number];

export default function MemoryOpsHistoryPage() {
  const [memoryID, setMemoryID] = useState("");
  const [opType, setOpType] = useState<OpTypeFilter>("");

  const filter: OpsHistoryFilter = {
    ...(memoryID ? { memory_id: memoryID } : {}),
    ...(opType ? { op_type: opType as Exclude<OpTypeFilter, "" | "unpin"> } : {}),
  };

  // 主路径：events?event_type=memory.* (ADR-021 桥接消费)
  const eventsQuery = useQuery({
    queryKey: ["memory-events", filter],
    queryFn: () =>
      listEvents({
        source: "memory",
        event_type: "memory.*",
        limit: 200,
      }),
    retry: 0,
  });

  // Fallback：BFF /memory-ops/history (daemon 未上 ADR-021 或 events 桥接断流)
  const fallbackQuery = useQuery({
    queryKey: ["memory-ops-history-fallback", filter],
    queryFn: () => listOperationHistory(filter),
    enabled: eventsQuery.isError,
    retry: 0,
  });

  const records: MemoryOperation[] = eventsQuery.isError
    ? fallbackQuery.data ?? []
    : mapEventsToRecords(eventsQuery.data ?? [], filter, opType);

  const isLoading = eventsQuery.isLoading || (eventsQuery.isError && fallbackQuery.isLoading);
  const isFetching = eventsQuery.isFetching || fallbackQuery.isFetching;
  const error = eventsQuery.isError && fallbackQuery.isError ? fallbackQuery.error : null;
  const usingFallback = eventsQuery.isError && !fallbackQuery.isError;

  const refetch = () => {
    eventsQuery.refetch();
    if (eventsQuery.isError) fallbackQuery.refetch();
  };

  return (
    <div data-testid="memory-ops-history-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">记忆操作历史</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            schema_version 审计追溯 · 按记忆 ID 或操作类型过滤
            {usingFallback ? (
              <span
                data-testid="memory-history-fallback-badge"
                className="ml-2 inline-block rounded-[var(--radius-sm)] bg-[var(--warn-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--warn)]"
                title="events 端点不可达，已降级到 /memory-ops/history"
              >
                fallback
              </span>
            ) : null}
          </p>
        </div>
        <button
          type="button"
          onClick={refetch}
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
                  onChange={(e) => setOpType(e.target.value as OpTypeFilter)}
                  className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] focus:border-[var(--line-focus)] focus:outline-none"
                >
                  <option value="" className="bg-[var(--bg-1)] text-[var(--fg-1)]">（全部）</option>
                  <option value="pin" className="bg-[var(--bg-1)] text-[var(--fg-1)]">pin</option>
                  <option value="unpin" className="bg-[var(--bg-1)] text-[var(--fg-1)]">unpin</option>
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
              <OperationHistoryList records={records} />
            )}
          </section>
        </div>
      </div>
    </div>
  );
}

// mapEventsToRecords — ADR-021 events → MemoryOperation shape (PR-D)。
// payload_json 优先 (Core 端 PR #100 桥接附 op/memory_id/actor)；缺时按 event_type 后缀 +
// message 文本兜底解析。client-side filter (op_type / memory_id) 再筛一道，保 UI 一致。
export function mapEventsToRecords(
  events: ObservabilityEvent[],
  filter: OpsHistoryFilter,
  opTypeRaw: string
): MemoryOperation[] {
  const wanted = opTypeRaw === "" ? null : opTypeRaw;
  return events
    .map((ev): MemoryOperation => {
      const payload = (ev.payload_json ?? {}) as Record<string, unknown>;
      const opFromPayload = typeof payload.op === "string" ? payload.op : "";
      const opFromEventType = ev.event_type.startsWith("memory.")
        ? ev.event_type.slice("memory.".length)
        : "";
      const op_type = opFromPayload || opFromEventType || ev.event_type;
      const memory_id =
        typeof payload.memory_id === "string" && payload.memory_id !== ""
          ? payload.memory_id
          : extractMemoryIDFromMessage(ev.message);
      const actor =
        typeof payload.actor === "string" && payload.actor !== ""
          ? payload.actor
          : ev.source;
      const schema_version =
        typeof payload.schema_version === "string" ? payload.schema_version : "v1";
      return {
        id: ev.event_id,
        memory_id,
        op_type,
        actor,
        created_at: ev.timestamp,
        schema_version,
        metadata: payload,
      };
    })
    .filter((r) => {
      if (wanted && r.op_type !== wanted) return false;
      if (filter.memory_id && r.memory_id !== filter.memory_id) return false;
      return true;
    });
}

function extractMemoryIDFromMessage(message: string): string {
  const m = message.match(/memory(?:_id)?=([^\s]+)/);
  return m ? m[1] : "";
}
