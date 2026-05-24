// task-7.2 §5.3 <LinkBadge>：5 链路色编（i18n 2026-05-24 加中文 label 映射）。
export type ChainKey = "jobs" | "search" | "memory" | "eval" | "agent";

export interface LinkBadgeProps {
  chain: ChainKey | string;
}

const CHAIN_COLORS: Record<string, string> = {
  jobs: "bg-blue-100 text-blue-800 border-blue-300",
  search: "bg-green-100 text-green-800 border-green-300",
  memory: "bg-purple-100 text-purple-800 border-purple-300",
  eval: "bg-orange-100 text-orange-800 border-orange-300",
  agent: "bg-red-100 text-red-800 border-red-300",
};

const CHAIN_LABEL: Record<string, string> = {
  jobs: "任务",
  search: "搜索",
  memory: "记忆",
  eval: "评测",
  agent: "代理",
};

export function LinkBadge({ chain }: LinkBadgeProps) {
  const cls = CHAIN_COLORS[chain] ?? "bg-gray-100 text-gray-700 border-gray-300";
  const label = CHAIN_LABEL[chain] ?? chain;
  return (
    <span
      className={`inline-flex items-center rounded border px-2 py-0.5 text-xs font-medium ${cls}`}
      data-testid="link-badge"
    >
      {label}
    </span>
  );
}
