// task-7.2 §5.3 <LinkBadge>：5 链路色编（i18n 2026-05-24 加中文 label 映射）。
export type ChainKey = "jobs" | "search" | "memory" | "eval" | "agent";

export interface LinkBadgeProps {
  chain: ChainKey | string;
}

// 5 chain 色编 - 直接用 oklch 半透明色块，保留 chain 间识别度
const CHAIN_COLORS: Record<string, string> = {
  jobs: "bg-[var(--accent-soft)] text-[var(--accent-hi)] border-[var(--accent)]",
  search: "bg-[var(--ok-soft)] text-[var(--ok)] border-[var(--ok)]",
  memory: "bg-[oklch(0.32_0.10_290_/0.35)] text-[oklch(0.78_0.16_290)] border-[oklch(0.55_0.18_290_/0.55)]",
  eval: "bg-[var(--warn-soft)] text-[var(--warn)] border-[var(--warn)]",
  agent: "bg-[var(--err-soft)] text-[var(--err)] border-[var(--err)]",
};

const CHAIN_LABEL: Record<string, string> = {
  jobs: "任务",
  search: "搜索",
  memory: "记忆",
  eval: "评测",
  agent: "代理",
};

export function LinkBadge({ chain }: LinkBadgeProps) {
  const cls = CHAIN_COLORS[chain] ?? "bg-[var(--bg-2)] text-[var(--fg-3)] border-[var(--line-1)]";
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
