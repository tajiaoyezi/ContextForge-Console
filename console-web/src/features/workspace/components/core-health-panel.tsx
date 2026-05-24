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
      <div data-testid="core-health-panel" className="rounded border bg-gray-50 p-3 text-sm">
        正在加载核心健康状态…
      </div>
    );
  }

  const status = data?.status ?? "unknown";
  const isOffline = status === "offline";
  const isUnknown = status === "unknown" || !!error;

  const bg = isOffline ? "bg-red-50 border-red-300" : isUnknown ? "bg-gray-50 border-gray-300" : "bg-green-50 border-green-300";
  const statusColor = isOffline ? "text-red-700" : isUnknown ? "text-gray-700" : "text-green-700";

  const statusLabel =
    status === "online" ? "在线" :
    status === "offline" ? "离线" :
    status === "unknown" ? "未知" : status;

  return (
    <div data-testid="core-health-panel" className={`rounded border ${bg} p-3 text-sm space-y-1`}>
      <div className="flex items-center justify-between">
        <span className={`font-medium ${statusColor}`}>核心: {statusLabel}</span>
        <button
          type="button"
          onClick={() => qc.invalidateQueries({ queryKey: ["core-health"] })}
          className="rounded border px-2 py-0.5 text-xs hover:bg-white"
          data-testid="core-health-retry"
        >
          重试
        </button>
      </div>
      {data && (
        <>
          <div className="text-xs text-gray-600">最近成功: {data.last_success}</div>
          {data.last_error && <div className="text-xs text-red-600">错误: {data.last_error}</div>}
          <div className="text-xs text-gray-500">更新时间: {data.updated_at}</div>
        </>
      )}
      {isOffline && (
        <div className="mt-2 text-xs text-red-700">
          核心离线 — 缓存的工作区 + 任务列表仍可只读浏览
        </div>
      )}
    </div>
  );
}
