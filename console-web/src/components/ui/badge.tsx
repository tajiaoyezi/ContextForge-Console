import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";

const badgeVariants = cva(
  "inline-flex items-center gap-1 rounded-[var(--radius-sm)] px-1.5 py-0.5 text-[11px] font-medium leading-tight whitespace-nowrap",
  {
    variants: {
      tone: {
        idle: "bg-[var(--idle-soft)] text-[var(--fg-2)]",
        accent: "bg-[var(--accent-soft)] text-[var(--accent-hi)]",
        cyan: "bg-[var(--cyan-soft)] text-[var(--cyan)]",
        ok: "bg-[var(--ok-soft)] text-[var(--ok)]",
        warn: "bg-[var(--warn-soft)] text-[var(--warn)]",
        err: "bg-[var(--err-soft)] text-[var(--err)]",
        outline:
          "bg-transparent border border-[var(--line-1)] text-[var(--fg-2)]",
      },
    },
    defaultVariants: { tone: "idle" },
  }
);

export interface BadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

function Badge({ className, tone, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ tone }), className)} {...props} />;
}

export { Badge, badgeVariants };
