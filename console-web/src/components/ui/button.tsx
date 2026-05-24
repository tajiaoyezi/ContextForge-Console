"use client";

import * as React from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-[var(--radius)] text-[13px] font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--line-focus)] focus-visible:ring-offset-1 focus-visible:ring-offset-[var(--bg-0)] disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default:
          "bg-[var(--bg-2)] text-[var(--fg-1)] border border-[var(--line-1)] hover:bg-[var(--bg-3)] hover:border-[var(--line-2)]",
        primary:
          "bg-[var(--accent)] text-[var(--accent-fg)] hover:bg-[var(--accent-hi)]",
        ghost:
          "bg-transparent text-[var(--fg-2)] hover:bg-[var(--bg-2)] hover:text-[var(--fg-1)]",
        outline:
          "border border-[var(--line-2)] bg-transparent text-[var(--fg-1)] hover:bg-[var(--bg-2)]",
        destructive:
          "bg-[var(--err)] text-[var(--bg-0)] hover:opacity-90",
        link:
          "bg-transparent text-[var(--accent)] underline-offset-4 hover:underline px-0",
      },
      size: {
        default: "h-7 px-3",
        xs: "h-6 px-2 text-[12px]",
        sm: "h-7 px-2.5 text-[12px]",
        lg: "h-9 px-4 text-[14px]",
        icon: "h-7 w-7",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean;
}

const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant, size, asChild = false, ...props }, ref) => {
    const Comp = asChild ? Slot : "button";
    return (
      <Comp
        className={cn(buttonVariants({ variant, size, className }))}
        ref={ref}
        {...props}
      />
    );
  }
);
Button.displayName = "Button";

export { Button, buttonVariants };
