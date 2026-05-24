"use client";

import { ChevronRight } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";
import { NAV_BY_HREF } from "./nav";

type Crumb = { label: string; href?: string };

function deriveCrumbs(pathname: string): Crumb[] {
  if (pathname === "/" || pathname === "") {
    return [{ label: "Dashboard" }];
  }
  // /jobs → root + Index Jobs
  // /search-lab/trace/abc123 → root + Search Lab + trace + abc123
  const segments = pathname.split("/").filter(Boolean);
  const crumbs: Crumb[] = [{ label: "ContextForge", href: "/" }];
  let cumulative = "";
  segments.forEach((seg, i) => {
    cumulative += "/" + seg;
    const known = NAV_BY_HREF[cumulative];
    const isLast = i === segments.length - 1;
    crumbs.push({
      label: known?.label ?? seg,
      href: isLast ? undefined : cumulative,
    });
  });
  return crumbs;
}

export function Breadcrumb() {
  const pathname = usePathname();
  const crumbs = deriveCrumbs(pathname);
  return (
    <nav
      aria-label="Breadcrumb"
      className="flex items-center gap-1.5 text-[12.5px] text-[var(--fg-3)]"
    >
      {crumbs.map((c, i) => (
        <span key={i} className="flex items-center gap-1.5">
          {i > 0 && (
            <ChevronRight
              size={12}
              className="text-[var(--fg-4)] shrink-0"
              aria-hidden
            />
          )}
          {c.href ? (
            <Link
              href={c.href}
              className="hover:text-[var(--fg-1)] transition-colors"
            >
              {c.label}
            </Link>
          ) : (
            <span
              className={cn(
                i === crumbs.length - 1
                  ? "font-medium text-[var(--fg-1)]"
                  : ""
              )}
            >
              {c.label}
            </span>
          )}
        </span>
      ))}
    </nav>
  );
}
