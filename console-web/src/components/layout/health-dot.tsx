import { cn } from "@/lib/utils";

type Tone = "ok" | "warn" | "err" | "idle";

const TONE_CLASS: Record<Tone, { bg: string; shadow: string }> = {
  ok: {
    bg: "bg-[var(--ok)]",
    shadow: "shadow-[0_0_0_3px_var(--ok-soft)]",
  },
  warn: {
    bg: "bg-[var(--warn)]",
    shadow: "shadow-[0_0_0_3px_var(--warn-soft)]",
  },
  err: {
    bg: "bg-[var(--err)]",
    shadow: "shadow-[0_0_0_3px_var(--err-soft)]",
  },
  idle: {
    bg: "bg-[var(--idle)]",
    shadow: "shadow-[0_0_0_3px_var(--idle-soft)]",
  },
};

interface HealthDotProps {
  tone?: Tone;
  pulse?: boolean;
  className?: string;
}

export function HealthDot({ tone = "ok", pulse = false, className }: HealthDotProps) {
  const t = TONE_CLASS[tone];
  return (
    <span
      role="status"
      aria-label={`status: ${tone}`}
      className={cn(
        "relative inline-flex size-2 shrink-0 rounded-full",
        t.bg,
        t.shadow,
        className
      )}
    >
      {pulse && (
        <span
          aria-hidden
          className={cn(
            "absolute inset-0 rounded-full opacity-40 motion-safe:animate-ping",
            t.bg
          )}
        />
      )}
    </span>
  );
}
