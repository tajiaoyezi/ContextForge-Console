// 集中维护 sidebar nav + cmd+K + breadcrumb 共用的导航项。
// label 字面值保持 sidebar.test TEST-1.5.5 锁定的 8 项序（task-5.1 后用
// "记忆" 而非设计稿 "Memory Ops"，PR #47 决议保留）。i18n: 2026-05-24 全 UI 中文化。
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
  /** CmdK fuzzy 搜索别名（中英文 + 缩写）。cmdk@1.0+ Command.Item keywords prop 注入。 */
  keywords?: string[];
};

export const NAV_ITEMS: NavItem[] = [
  {
    href: "/",
    label: "仪表盘",
    kbd: "1",
    icon: LayoutDashboard,
    keywords: ["dashboard", "home", "overview", "首页", "主页"],
  },
  {
    href: "/workspaces",
    label: "工作区",
    kbd: "2",
    icon: FolderTree,
    keywords: ["workspaces", "workspace", "ws", "项目", "repo"],
  },
  {
    href: "/jobs",
    label: "索引任务",
    kbd: "3",
    icon: Layers,
    keywords: ["jobs", "indexing", "index", "tasks", "任务", "ji"],
  },
  {
    href: "/search-lab",
    label: "搜索实验室",
    kbd: "4",
    icon: SearchCheck,
    keywords: ["search", "lab", "search-lab", "retrieval", "搜索", "ss"],
  },
  {
    href: "/memory",
    label: "记忆",
    kbd: "5",
    icon: BrainCircuit,
    keywords: ["memory", "mem", "记忆", "mm"],
  },
  {
    href: "/eval-reports",
    label: "评测报告",
    kbd: "6",
    icon: BarChart3,
    keywords: ["eval", "evaluation", "reports", "report", "评测", "评估", "metrics"],
  },
  {
    href: "/observability",
    label: "可观测性",
    kbd: "7",
    icon: Activity,
    keywords: ["observability", "obs", "telemetry", "monitoring", "events", "事件", "监控"],
  },
  {
    href: "/settings",
    label: "设置",
    kbd: "8",
    icon: Settings,
    keywords: ["settings", "config", "preferences", "prefs", "设置", "偏好"],
  },
];

export const NAV_BY_HREF = Object.fromEntries(
  NAV_ITEMS.map((n) => [n.href, n])
);
