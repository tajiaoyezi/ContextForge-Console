// task-5.1 §3 — MemoryDetailPage：route /memory/[id]。
// <MemorySourcePreview> 显示 source_type / source_ref / content_preview（preview
// 默认 disabled 时显示"Preview 已禁用"占位）+ pin / deprecate / soft-delete
// 三按钮 → 后两者点击触发 <ConfirmDialog> 二次确认。
//
// D5 安全语义：deprecate / soft-delete mutation 经 lib/api/memory.ts 自动注入
// X-Confirm + ?confirm=true 双因子（task-2.1 ConfirmMiddleware 412 if missing）；
// pin 非破坏性不触发 ConfirmDialog 也不注入双因子。
// reskin 2026-05-24: dark + design tokens；保 data-testid + button text 契约。
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Pin, ArchiveX, Trash2 } from "lucide-react";
import {
  getMemory,
  pinMemory,
  deprecateMemory,
  softDeleteMemory,
} from "@/lib/api/memory";
import { ConfirmDialog } from "@/features/workspace/components/confirm-dialog";
import { MemorySourcePreview } from "./components/memory-source-preview";

export interface MemoryDetailPageProps {
  params: { id: string };
}

type ConfirmKind = "deprecate" | "soft-delete" | null;

export default function MemoryDetailPage({ params }: MemoryDetailPageProps) {
  const { id } = params;
  const qc = useQueryClient();
  const [confirmKind, setConfirmKind] = useState<ConfirmKind>(null);

  const { data: mem, isLoading, error } = useQuery({
    queryKey: ["memory", id],
    queryFn: () => getMemory(id),
  });

  const pinMut = useMutation({
    mutationFn: () => pinMemory(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["memory", id] }),
  });

  const deprecateMut = useMutation({
    mutationFn: () => deprecateMemory(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["memory", id] });
      setConfirmKind(null);
    },
  });

  const softDeleteMut = useMutation({
    mutationFn: () => softDeleteMemory(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["memory", id] });
      setConfirmKind(null);
    },
  });

  if (isLoading)
    return (
      <div data-testid="memory-detail-page" className="p-6 text-[12px] text-[var(--fg-3)]">
        加载中…
      </div>
    );
  if (error)
    return (
      <div data-testid="memory-detail-page" className="p-6 text-[12px] text-[var(--err)]">
        加载失败：{(error as Error).message}
      </div>
    );
  if (!mem)
    return (
      <div data-testid="memory-detail-page" className="p-6 text-[12px] text-[var(--fg-3)]">
        未找到记忆条目
      </div>
    );

  return (
    <div data-testid="memory-detail-page" className="-m-6 flex h-[calc(100vh-3rem)] flex-col">
      <header className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--line-1)] bg-[var(--bg-1)] px-4">
        <div>
          <h1 className="mono flex items-center gap-2 text-[14px] font-semibold leading-tight text-[var(--fg-1)]">
            {mem.memory_id}
            {mem.is_pinned ? (
              <span
                data-testid="memory-pinned-badge"
                className="inline-flex items-center gap-1 rounded-[var(--radius-sm)] bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--accent-hi)]"
              >
                <Pin size={10} /> 已置顶
              </span>
            ) : null}
          </h1>
          <div className="mt-0.5 text-[11px] text-[var(--fg-3)]">
            <span className="mono">{mem.agent_scope}</span> · 状态：
            <span className="font-medium text-[var(--fg-2)]">{mem.status}</span> · 命中：
            <span className="num text-[var(--fg-2)]">{mem.hit_count}</span>
          </div>
        </div>
        <Link
          href="/memory"
          className="inline-flex items-center gap-1 text-[12px] text-[var(--accent)] hover:text-[var(--accent-hi)]"
        >
          <ArrowLeft size={12} /> 返回列表
        </Link>
      </header>

      <div className="scroll-y flex-1 p-4">
        <div className="mx-auto flex max-w-4xl flex-col gap-4">
          <section className="flex flex-col gap-2">
            <h2 className="text-[12px] font-medium text-[var(--fg-2)]">来源</h2>
            <MemorySourcePreview memory={mem} />
          </section>

          <section className="rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]">
            <header className="border-b border-[var(--line-1)] px-4 py-3">
              <h2 className="text-[13px] font-medium">治理操作</h2>
            </header>
            <div className="flex flex-col gap-3 p-4">
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  data-testid="memory-pin-btn"
                  onClick={() => pinMut.mutate()}
                  disabled={pinMut.isPending}
                  className="inline-flex items-center gap-1.5 rounded-[var(--radius)] bg-[var(--accent)] px-3 py-1.5 text-[12px] font-medium text-[var(--accent-fg)] transition-colors hover:bg-[var(--accent-hi)] disabled:opacity-50"
                >
                  <Pin size={12} /> {pinMut.isPending ? "置顶中…" : "置顶"}
                </button>
                <button
                  type="button"
                  data-testid="memory-deprecate-btn"
                  onClick={() => setConfirmKind("deprecate")}
                  className="inline-flex items-center gap-1.5 rounded-[var(--radius)] bg-[var(--warn)] px-3 py-1.5 text-[12px] font-medium text-[var(--bg-0)] transition-colors hover:opacity-90"
                >
                  <ArchiveX size={12} /> 弃用
                </button>
                <button
                  type="button"
                  data-testid="memory-soft-delete-btn"
                  onClick={() => setConfirmKind("soft-delete")}
                  className="inline-flex items-center gap-1.5 rounded-[var(--radius)] bg-[var(--err)] px-3 py-1.5 text-[12px] font-medium text-[var(--fg-1)] transition-colors hover:opacity-90"
                >
                  <Trash2 size={12} /> 软删除
                </button>
              </div>
              {pinMut.isError && (
                <p className="text-[11px] text-[var(--err)]">{(pinMut.error as Error).message}</p>
              )}
              {deprecateMut.isError && (
                <p className="text-[11px] text-[var(--err)]">{(deprecateMut.error as Error).message}</p>
              )}
              {softDeleteMut.isError && (
                <p className="text-[11px] text-[var(--err)]">{(softDeleteMut.error as Error).message}</p>
              )}
              <p className="text-[11px] text-[var(--fg-4)]">
                弃用 / 软删除为破坏性操作，提交需双因子确认（X-Confirm + ?confirm=true 由
                lib/api 自动注入）；置顶非破坏性，无需确认。硬删除 v1.0 不支持。
              </p>
            </div>
          </section>
        </div>
      </div>

      <ConfirmDialog
        open={confirmKind === "deprecate"}
        title="标记记忆为已弃用"
        body={`确认将记忆 "${mem.memory_id}" 标记为已弃用？该操作会使其在未来召回中被降权，可经 v1.x 批量恢复（v1.0 通过核心后台运维恢复）。`}
        onConfirm={() => deprecateMut.mutate()}
        onCancel={() => setConfirmKind(null)}
      />
      <ConfirmDialog
        open={confirmKind === "soft-delete"}
        title="软删除记忆"
        body={`确认软删除记忆 "${mem.memory_id}"？该操作会使其状态变为 soft_deleted（默认 30 天 TTL 由核心后台清理；硬删除 v1.0 不支持，留 v1.x）。`}
        onConfirm={() => softDeleteMut.mutate()}
        onCancel={() => setConfirmKind(null)}
      />
    </div>
  );
}
