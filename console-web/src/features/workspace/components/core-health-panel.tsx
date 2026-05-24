// task-3.2 §5.3 共享组件：CoreHealthPanel（R5 异常流 UI）。
// 自管 TanStack Query 拉 getCoreHealth + "重试" 按钮触发 invalidate（不真
// 触发 Core 探针，只重 fetch BFF snapshot — task-2.2 probe 内部 ticker 自动
// 周期探，UI 只需重 fetch 缓存）。Core offline → 红色 banner 提示"缓存的
// workspace + jobs 列表仍可只读浏览"。
"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { getCoreHealth } from "@/lib/api/core-health";

export function CoreHealthPanel() {
  const qc = useQueryClient();
  const { data, error, isLoading } = useQuery({
    queryKey: ["core-health"],
    queryFn: getCoreHealth,
    refetchInterval: 15_000,
  });

  if (isLoading) {
    return (
      <div data-testid="core-health-panel" className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-2)] p-3 text-[12px] text-[var(--fg-3)]">
        正在加载核心健康状态…
      </div>
    );
  }

  const status = data?.status ?? "unknown";
  const isOffline = status === "offline";
  const isUnknown = status === "unknown" || !!error;

  const bg = isOffline
    ? "border-[var(--err)] bg-[var(--err-soft)]"
    : isUnknown
      ? "border-[var(--line-1)] bg-[var(--bg-2)]"
      : "border-[var(--ok)] bg-[var(--ok-soft)]";
  const statusColor = isOffline
    ? "text-[var(--err)]"
    : isUnknown
      ? "text-[var(--fg-3)]"
      : "text-[var(--ok)]";

  const statusLabel =
    status === "online" ? "在线" :
    status === "offline" ? "离线" :
    status === "unknown" ? "未知" : status;

  return (
    <div data-testid="core-health-panel" className={`rounded-[var(--radius-md)] border ${bg} p-3 text-[12px] space-y-1`}>
      <div className="flex items-center justify-between">
        <span className={`font-medium ${statusColor}`}>核心: {statusLabel}</span>
        <button
          type="button"
          onClick={() => qc.invalidateQueries({ queryKey: ["core-health"] })}
          className="rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 py-0.5 text-[11px] text-[var(--fg-2)] hover:bg-[var(--bg-3)]"
          data-testid="core-health-retry"
        >
          重试
        </button>
      </div>
      {data && (
        <>
          <div className="mono text-[11px] text-[var(--fg-3)]">最近成功: {data.last_success}</div>
          {data.last_error && <div className="mono text-[11px] text-[var(--err)]">错误: {data.last_error}</div>}
          <div className="mono text-[11px] text-[var(--fg-4)]">更新时间: {data.updated_at}</div>
        </>
      )}
      {isOffline && (
        <div className="mt-2 text-[11px] text-[var(--err)]">
          核心离线 — 缓存的工作区 + 任务列表仍可只读浏览
        </div>
      )}
    </div>
  );
}
