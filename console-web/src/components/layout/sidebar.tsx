"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const navItems = [
  { href: "/", label: "Dashboard" },
  { href: "/workspaces", label: "Workspaces" },
  { href: "/jobs", label: "Index Jobs" }, // task-3.2: 改 /index-jobs → /jobs（spec §3 + §5.3 路由约定）
  { href: "/search-lab", label: "Search Lab" },
  { href: "/memory", label: "Memory" }, // task-5.1: 新增 memory 治理入口（/memory-ops legacy 路径 redirect → /memory/ops-history）
  { href: "/memory-ops", label: "MemoryOps" },
  { href: "/eval-reports", label: "Eval Reports" },
  { href: "/observability", label: "Observability" },
  { href: "/settings", label: "Settings" },
];

export function Sidebar() {
  const pathname = usePathname();
  return (
    <aside className="w-64 border-r bg-gray-50" data-testid="sidebar">
      <div className="p-4 font-bold text-lg">ContextForge</div>
      <nav className="px-2 space-y-1">
        {navItems.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className={`block rounded px-3 py-2 text-sm ${
              pathname === item.href
                ? "bg-gray-200 font-medium"
                : "hover:bg-gray-100"
            }`}
          >
            {item.label}
          </Link>
        ))}
      </nav>
    </aside>
  );
}
