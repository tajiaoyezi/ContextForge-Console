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
      return "bg-blue-100 text-blue-700";
    case "deprecate":
      return "bg-amber-100 text-amber-700";
    case "soft_delete":
      return "bg-red-100 text-red-700";
    default:
      return "bg-gray-100 text-gray-700";
  }
}

function opTypeLabel(opType: string): string {
  switch (opType) {
    case "pin": return "置顶";
    case "deprecate": return "弃用";
    case "soft_delete": return "软删除";
    default: return opType;
  }
}

export function OperationHistoryList({ records }: OperationHistoryListProps) {
  if (!records || records.length === 0) {
    return (
      <div data-testid="operation-history-empty" className="text-sm text-gray-500">
        暂无操作历史
      </div>
    );
  }
  return (
    <ul data-testid="operation-history-list" className="divide-y">
      {records.map((r) => (
        <li
          key={r.id}
          data-testid="operation-history-item"
          className="flex items-center justify-between py-2 text-sm"
        >
          <div className="flex items-center gap-2">
            <span className={`inline-block rounded px-2 py-0.5 text-xs ${opTypeStyle(r.op_type)}`}>
              {opTypeLabel(r.op_type)}
            </span>
            <span className="font-mono text-xs text-gray-600">{r.memory_id}</span>
            <span className="text-xs text-gray-500">操作者：{r.actor}</span>
          </div>
          <div className="flex items-center gap-2 text-xs text-gray-500">
            <span
              data-testid="schema-version-badge"
              className="inline-block rounded bg-gray-100 px-1.5 py-0.5"
              title="schema_version (D3 ADR)"
            >
              schema {r.schema_version}
            </span>
            <span>{new Date(r.created_at).toLocaleString()}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}
