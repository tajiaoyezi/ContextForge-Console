// task-5.1 §3 — MemoryDetailPage：route /memory/[id]。
// <MemorySourcePreview> 显示 source_type / source_ref / content_preview（preview
// 默认 disabled 时显示"Preview 已禁用"占位）+ pin / deprecate / soft-delete
// 三按钮 → 后两者点击触发 <ConfirmDialog> 二次确认。
//
// D5 安全语义：deprecate / soft-delete mutation 经 lib/api/memory.ts 自动注入
// X-Confirm + ?confirm=true 双因子（task-2.1 ConfirmMiddleware 412 if missing）；
// pin 非破坏性不触发 ConfirmDialog 也不注入双因子。
"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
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

  if (isLoading) return <div data-testid="memory-detail-page">加载中…</div>;
  if (error)
    return (
      <div data-testid="memory-detail-page" className="text-sm text-red-600">
        加载失败：{(error as Error).message}
      </div>
    );
  if (!mem)
    return <div data-testid="memory-detail-page">未找到 memory</div>;

  return (
    <div data-testid="memory-detail-page" className="space-y-6">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="font-mono text-2xl font-bold">{mem.memory_id}</h1>
          <div className="mt-1 text-sm text-gray-600">
            <span className="font-mono">{mem.agent_scope}</span> · status:{" "}
            <span className="font-semibold">{mem.status}</span> · hits: {mem.hit_count}
          </div>
        </div>
        <Link href="/memory" className="text-sm text-blue-700 hover:underline">
          ← 回列表
        </Link>
      </header>

      <section>
        <h2 className="mb-2 font-semibold">Source</h2>
        <MemorySourcePreview memory={mem} />
      </section>

      <section className="rounded border p-4">
        <h2 className="mb-3 font-semibold">治理操作</h2>
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            data-testid="memory-pin-btn"
            onClick={() => pinMut.mutate()}
            disabled={pinMut.isPending}
            className="rounded bg-blue-600 px-4 py-1.5 text-sm text-white hover:bg-blue-700 disabled:opacity-50"
          >
            {pinMut.isPending ? "Pinning…" : "Pin"}
          </button>
          <button
            type="button"
            data-testid="memory-deprecate-btn"
            onClick={() => setConfirmKind("deprecate")}
            className="rounded bg-amber-600 px-4 py-1.5 text-sm text-white hover:bg-amber-700"
          >
            Deprecate
          </button>
          <button
            type="button"
            data-testid="memory-soft-delete-btn"
            onClick={() => setConfirmKind("soft-delete")}
            className="rounded bg-red-600 px-4 py-1.5 text-sm text-white hover:bg-red-700"
          >
            Soft Delete
          </button>
          {pinMut.isError && (
            <p className="text-xs text-red-600">{(pinMut.error as Error).message}</p>
          )}
          {deprecateMut.isError && (
            <p className="text-xs text-red-600">{(deprecateMut.error as Error).message}</p>
          )}
          {softDeleteMut.isError && (
            <p className="text-xs text-red-600">{(softDeleteMut.error as Error).message}</p>
          )}
        </div>
        <p className="mt-3 text-xs text-gray-500">
          Deprecate / Soft Delete 为破坏性操作，提交需双因子确认（X-Confirm + ?confirm=true 由
          lib/api 自动注入）；Pin 非破坏性，无需确认。Hard delete v1.0 不支持。
        </p>
      </section>

      <ConfirmDialog
        open={confirmKind === "deprecate"}
        title="标记 memory 为 deprecated"
        body={`确认将 memory "${mem.memory_id}" 标记为 deprecated？该操作会使其在未来 retrieval 中被降权，可经 v1.x bulk un-deprecate 恢复（v1.0 通过 Core 后台运维恢复）。`}
        onConfirm={() => deprecateMut.mutate()}
        onCancel={() => setConfirmKind(null)}
      />
      <ConfirmDialog
        open={confirmKind === "soft-delete"}
        title="软删除 memory"
        body={`确认软删除 memory "${mem.memory_id}"？该操作会使其 status=soft_deleted（默认 30 天 TTL 由 Core 后台清理；hard delete v1.0 不支持，留 v1.x）。`}
        onConfirm={() => softDeleteMut.mutate()}
        onCancel={() => setConfirmKind(null)}
      />
    </div>
  );
}
