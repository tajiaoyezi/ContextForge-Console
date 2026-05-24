// v1.0 redesign (PR #74): Settings 从空 stub 升到设计稿 PageSettings 完整 cards 布局
//   - Core Adapter (mode / BASE_URL / auth mode)
//   - Security (preview / readonly / CORS allowlist / workspace allowlist)
//   - Local token (current + regenerate)
//   - Mock 静态展示；真接 BFF 写入留下游 PR
// 保 data-testid="settings-page" + textContent 含 "Settings" 保 hypothetical 契约。
"use client";

import { Database, Key, Shield } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export default function SettingsPage() {
  return (
    <div
      data-testid="settings-page"
      className="-m-6 flex h-[calc(100vh-3rem)] flex-col"
    >
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="text-[15px] font-semibold leading-tight">Settings</h1>
          <p className="text-[11px] text-[var(--fg-3)]">
            Core Adapter · security · local token
          </p>
        </div>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-3xl flex-col gap-4">
          <CoreAdapterCard />
          <SecurityCard />
          <LocalTokenCard />
        </div>
      </div>
    </div>
  );
}

function CoreAdapterCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center gap-2 border-b border-[var(--line-1)] px-4 py-3">
        <Database size={14} className="text-[var(--accent-hi)]" />
        <h2 className="text-[13px] font-medium">Core Adapter</h2>
      </header>
      <div className="flex flex-col gap-3 p-4">
        <Field label="Mode">
          <div className="flex gap-1 rounded-[var(--radius)] border border-[var(--line-1)] bg-[var(--bg-2)] p-0.5">
            {(["mock", "http", "grpc", "cli"] as const).map((m) => (
              <button
                key={m}
                disabled={m !== "mock"}
                className={`flex-1 rounded-[var(--radius-sm)] py-1 text-[12px] capitalize ${m === "mock" ? "bg-[var(--bg-1)] text-[var(--fg-1)]" : "text-[var(--fg-4)]"} disabled:cursor-not-allowed`}
                title={m !== "mock" ? "需 BFF env 切换 — 见 .env.example" : ""}
              >
                {m}
              </button>
            ))}
          </div>
        </Field>
        <Field label="Base URL">
          <Input
            className="mono"
            placeholder="http://core.local:8765"
            defaultValue=""
            disabled
          />
        </Field>
        <Field label="Auth Mode">
          <Input
            className="mono"
            defaultValue="trusted-network"
            disabled
          />
        </Field>
        <p className="text-[11px] text-[var(--fg-4)]">
          通过 BFF env <code className="mono">CONSOLE_API_CORE_MODE</code> /{" "}
          <code className="mono">CONSOLE_API_CORE_HTTP_BASE_URL</code> 配置 — 详
          见 <code className="mono">.env.example</code>
        </p>
      </div>
    </article>
  );
}

function SecurityCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center gap-2 border-b border-[var(--line-1)] px-4 py-3">
        <Shield size={14} className="text-[var(--warn)]" />
        <h2 className="text-[13px] font-medium">Security · ADR-005 secure-by-default</h2>
      </header>
      <div className="flex flex-col gap-3 p-4">
        <Toggle label="Preview" desc="允许 source chunk / memory / log preview 字段显示" enabled={false} />
        <Toggle label="Readonly mode" desc="禁止破坏性写操作 (delete / cancel / etc.)" enabled={false} />
        <Field label="CORS Allowlist">
          <Input
            className="mono"
            defaultValue="http://localhost:3000"
            disabled
          />
        </Field>
        <Field label="Workspace Allowlist">
          <Input
            className="mono"
            placeholder="/Users/me/projects/* · /tmp/test/*"
            defaultValue=""
            disabled
          />
        </Field>
      </div>
    </article>
  );
}

function LocalTokenCard() {
  return (
    <article className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
      <header className="flex items-center justify-between gap-2 border-b border-[var(--line-1)] px-4 py-3">
        <div className="flex items-center gap-2">
          <Key size={14} className="text-[var(--accent-hi)]" />
          <h2 className="text-[13px] font-medium">Local Token</h2>
        </div>
        <Button variant="ghost" size="sm" disabled>
          Regenerate
        </Button>
      </header>
      <div className="flex flex-col gap-2 p-4">
        <Field label="Token (masked)">
          <Input
            className="mono"
            defaultValue="••••••••••••••••••••••••••••••••"
            readOnly
          />
        </Field>
        <Field label="Token File">
          <Input
            className="mono"
            defaultValue="/token/console-token (mounted)"
            disabled
          />
        </Field>
        <p className="text-[11px] text-[var(--fg-4)]">
          一次性访问链接首启输出在 <code className="mono">docker compose logs console-api</code>。
          重启 console-api 服务保留 token；删除 named volume 后会生成新 token。
        </p>
      </div>
    </article>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="flex flex-col gap-1">
      <span className="text-[11px] font-medium uppercase tracking-wide text-[var(--fg-3)]">
        {label}
      </span>
      {children}
    </label>
  );
}

function Toggle({
  label,
  desc,
  enabled,
}: {
  label: string;
  desc: string;
  enabled: boolean;
}) {
  return (
    <div className="flex items-center justify-between gap-3">
      <div>
        <div className="text-[12.5px] font-medium">{label}</div>
        <p className="text-[11px] text-[var(--fg-3)]">{desc}</p>
      </div>
      <div
        role="switch"
        aria-checked={enabled}
        className={`relative h-4 w-7 shrink-0 rounded-full transition-colors ${enabled ? "bg-[var(--accent)]" : "bg-[var(--bg-3)]"}`}
      >
        <span
          className={`absolute top-0.5 size-3 rounded-full bg-[var(--fg-1)] transition-transform ${enabled ? "translate-x-3" : "translate-x-0.5"}`}
        />
      </div>
    </div>
  );
}
