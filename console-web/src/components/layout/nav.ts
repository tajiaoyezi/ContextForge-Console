// 集中维护 sidebar nav + cmd+K + breadcrumb 共用的导航项。
// label 字面值保持 sidebar.test TEST-1.5.5 锁定的 8 项序（task-5.1 后用
// "Memory" 而非设计稿 "Memory Ops"，PR #47 决议保留）。
import {
  LayoutDashboard,
  FolderTree,
  Layers,
  SearchCheck,
  BrainCircuit,
  BarChart3,
  Activity,
  Settings,
  type LucideIcon,
} from "lucide-react";

export type NavItem = {
  href: string;
  label: string;
  kbd: string;
  icon: LucideIcon;
  badge?: string;
};

export const NAV_ITEMS: NavItem[] = [
  { href: "/", label: "Dashboard", kbd: "1", icon: LayoutDashboard },
  { href: "/workspaces", label: "Workspaces", kbd: "2", icon: FolderTree },
  { href: "/jobs", label: "Index Jobs", kbd: "3", icon: Layers },
  { href: "/search-lab", label: "Search Lab", kbd: "4", icon: SearchCheck },
  { href: "/memory", label: "Memory", kbd: "5", icon: BrainCircuit },
  { href: "/eval-reports", label: "Eval Reports", kbd: "6", icon: BarChart3 },
  { href: "/observability", label: "Observability", kbd: "7", icon: Activity },
  { href: "/settings", label: "Settings", kbd: "8", icon: Settings },
];

export const NAV_BY_HREF = Object.fromEntries(
  NAV_ITEMS.map((n) => [n.href, n])
);
