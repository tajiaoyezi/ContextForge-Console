// task-5.1 §3 共享组件：MemoryScopeFilter — agent_id 必填 + scope dropdown
// 默认 "session" + namespace 可选 + include_deleted 复选。受控组件，由父
// 容器（MemoryListPage）持有 state。
"use client";

export interface MemoryScopeFilterValue {
  agent_id: string;
  scope: string;
  namespace: string;
  include_deleted: boolean;
}

export interface MemoryScopeFilterProps {
  value: MemoryScopeFilterValue;
  onChange: (v: MemoryScopeFilterValue) => void;
}

const SCOPE_OPTIONS = ["session", "project", "global"] as const;

export function MemoryScopeFilter({ value, onChange }: MemoryScopeFilterProps) {
  return (
    <div data-testid="memory-scope-filter" className="grid grid-cols-4 gap-3">
      <div>
        <label htmlFor="mem-agent-id" className="block text-xs font-medium text-gray-600">
          Agent ID（必填）
        </label>
        <input
          id="mem-agent-id"
          value={value.agent_id}
          onChange={(e) => onChange({ ...value, agent_id: e.target.value })}
          placeholder="agent-mock"
          className="mt-1 block w-full rounded border px-2 py-1 text-sm"
        />
      </div>
      <div>
        <label htmlFor="mem-scope" className="block text-xs font-medium text-gray-600">
          Scope
        </label>
        <select
          id="mem-scope"
          value={value.scope}
          onChange={(e) => onChange({ ...value, scope: e.target.value })}
          className="mt-1 block w-full rounded border bg-white px-2 py-1 text-sm"
        >
          {SCOPE_OPTIONS.map((s) => (
            <option key={s} value={s}>
              {s}
            </option>
          ))}
        </select>
      </div>
      <div>
        <label htmlFor="mem-namespace" className="block text-xs font-medium text-gray-600">
          Namespace（可选）
        </label>
        <input
          id="mem-namespace"
          value={value.namespace}
          onChange={(e) => onChange({ ...value, namespace: e.target.value })}
          placeholder=""
          className="mt-1 block w-full rounded border px-2 py-1 text-sm"
        />
      </div>
      <div className="flex items-end">
        <label className="inline-flex items-center gap-2 text-sm text-gray-700">
          <input
            type="checkbox"
            checked={value.include_deleted}
            onChange={(e) => onChange({ ...value, include_deleted: e.target.checked })}
          />
          含 soft_deleted
        </label>
      </div>
    </div>
  );
}
