// task-5.1 §3 共享组件：OperationHistoryList — 列 memory operation records
// （op_type badge / actor / created_at / schema_version 标）。spec §6 AC5：
// schema_version 显式 badge 以便审计前后端约束一致性。
"use client";

import type { MemoryOperation } from "@/lib/api/memory-ops";

export interface OperationHistoryListProps {
  records: MemoryOperation[];
}

function opTypeStyle(opType: string): string {
  switch (opType) {
    case "pin":
      return "bg-[var(--accent-soft)] text-[var(--accent-hi)]";
    case "unpin":
      return "bg-[var(--bg-2)] text-[var(--fg-2)]";
    case "deprecate":
      return "bg-[var(--warn-soft)] text-[var(--warn)]";
    case "soft_delete":
      return "bg-[var(--err-soft)] text-[var(--err)]";
    default:
      return "bg-[var(--bg-2)] text-[var(--fg-3)]";
  }
}

function opTypeLabel(opType: string): string {
  switch (opType) {
    case "pin": return "置顶";
    case "unpin": return "取消置顶";
    case "deprecate": return "弃用";
    case "soft_delete": return "软删除";
    default: return opType;
  }
}

export function OperationHistoryList({ records }: OperationHistoryListProps) {
  if (!records || records.length === 0) {
    return (
      <div data-testid="operation-history-empty" className="text-[12px] text-[var(--fg-3)]">
        暂无操作历史
      </div>
    );
  }
  return (
    <ul data-testid="operation-history-list" className="flex flex-col divide-y divide-[var(--line-1)] rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      {records.map((r) => (
        <li
          key={r.id}
          data-testid="operation-history-item"
          className="flex items-center justify-between gap-2 px-3 py-2 text-[12px]"
        >
          <div className="flex items-center gap-2">
            <span className={`inline-block rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[10px] font-medium ${opTypeStyle(r.op_type)}`}>
              {opTypeLabel(r.op_type)}
            </span>
            <span className="mono text-[11px] text-[var(--fg-2)]">{r.memory_id}</span>
            <span className="text-[11px] text-[var(--fg-4)]">操作者：{r.actor}</span>
          </div>
          <div className="flex shrink-0 items-center gap-2 text-[11px] text-[var(--fg-4)]">
            <span
              data-testid="schema-version-badge"
              className="mono inline-block rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 py-0.5 text-[10px]"
              title="schema_version (D3 ADR)"
            >
              schema {r.schema_version}
            </span>
            <span className="mono">{new Date(r.created_at).toLocaleString()}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}
