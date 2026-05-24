import * as React from "react";

import { cn } from "@/lib/utils";

const Input = React.forwardRef<
  HTMLInputElement,
  React.InputHTMLAttributes<HTMLInputElement>
>(({ className, type, ...props }, ref) => (
  <input
    type={type}
    ref={ref}
    className={cn(
      "flex h-7 w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 py-1 text-[13px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)]",
      "focus-visible:outline-none focus-visible:border-[var(--line-focus)] focus-visible:ring-1 focus-visible:ring-[var(--line-focus)]",
      "disabled:cursor-not-allowed disabled:opacity-50",
      className
    )}
    {...props}
  />
));
Input.displayName = "Input";

const Textarea = React.forwardRef<
  HTMLTextAreaElement,
  React.TextareaHTMLAttributes<HTMLTextAreaElement>
>(({ className, ...props }, ref) => (
  <textarea
    ref={ref}
    className={cn(
      "flex min-h-16 w-full rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-1)] px-2 py-1.5 text-[13px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)]",
      "focus-visible:outline-none focus-visible:border-[var(--line-focus)] focus-visible:ring-1 focus-visible:ring-[var(--line-focus)]",
      "disabled:cursor-not-allowed disabled:opacity-50 resize-none",
      className
    )}
    {...props}
  />
));
Textarea.displayName = "Textarea";

export { Input, Textarea };
