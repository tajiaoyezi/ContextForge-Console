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
    <div data-testid="memory-scope-filter" className="flex flex-col gap-2.5">
      <div>
        <label htmlFor="mem-agent-id" className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          代理 ID（必填）
        </label>
        <input
          id="mem-agent-id"
          value={value.agent_id}
          onChange={(e) => onChange({ ...value, agent_id: e.target.value })}
          placeholder="agent-mock"
          className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:border-[var(--line-focus)] focus:outline-none"
        />
      </div>
      <div>
        <label htmlFor="mem-scope" className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          范围
        </label>
        <select
          id="mem-scope"
          value={value.scope}
          onChange={(e) => onChange({ ...value, scope: e.target.value })}
          className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] focus:border-[var(--line-focus)] focus:outline-none"
        >
          {SCOPE_OPTIONS.map((s) => (
            <option key={s} value={s} className="bg-[var(--bg-1)] text-[var(--fg-1)]">
              {s}
            </option>
          ))}
        </select>
      </div>
      <div>
        <label htmlFor="mem-namespace" className="mb-1 block text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
          命名空间（可选）
        </label>
        <input
          id="mem-namespace"
          value={value.namespace}
          onChange={(e) => onChange({ ...value, namespace: e.target.value })}
          placeholder=""
          className="mono block w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-0)] px-2 py-1 text-[12px] text-[var(--fg-1)] focus:border-[var(--line-focus)] focus:outline-none"
        />
      </div>
      <label className="mt-1 inline-flex items-center gap-2 text-[12px] text-[var(--fg-2)]">
        <input
          type="checkbox"
          checked={value.include_deleted}
          onChange={(e) => onChange({ ...value, include_deleted: e.target.checked })}
          className="size-3.5 accent-[var(--accent)]"
        />
        含已软删除
      </label>
    </div>
  );
}
