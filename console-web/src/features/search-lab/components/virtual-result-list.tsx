// task-4.2 §5.3 <VirtualResultList>：top_k > 50 时虚拟滚动包 SearchResultCard 列表
// （R6 内存压力缓解；TanStack Virtual 兑现 PRD §User Flow 1000+ 条边界场景）。
"use client";

import { useRef } from "react";
import { useVirtualizer } from "@tanstack/react-virtual";
import type { SearchResult } from "@/lib/api/search";
import { SearchResultCard } from "./search-result-card";

export interface VirtualResultListProps {
  results: SearchResult[];
  // 对齐 spec §5.3 签名契约：preview 开关传给内层 SearchResultCard。v1.0 真正
  // 决策仍以后端 D5 redaction 后 chunk_text_preview === "" 为准（前端 fail-closed
  // 占位渲染），本字段当前仅 informational + 兼容 task-4.x trace viewer 同款 props。
  previewEnabled?: boolean;
}

// estimateSize=200px 单卡片估高（实际渲染时 TanStack Virtual 会用真实高度修正）
// overscan=5 渲染视口外缓冲，滚动顺畅 + 减少 layout thrash
export function VirtualResultList({ results, previewEnabled: _previewEnabled }: VirtualResultListProps) {
  // _previewEnabled 暂未传给 SearchResultCard（card 内部按 chunk_text_preview === ""
  // 视为 disabled — 与 task-4.1 行为一致）。spec 契约保留 prop 防 task-7.2 跨链路
  // 聚合时 drilldown 视图按 settings.preview_enabled 显式控制。
  void _previewEnabled;
  const parentRef = useRef<HTMLDivElement>(null);

  const virtualizer = useVirtualizer({
    count: results.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 200,
    overscan: 5,
  });

  return (
    <div
      ref={parentRef}
      className="h-[600px] overflow-auto rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)]"
      data-testid="virtual-result-list"
    >
      <div style={{ height: `${virtualizer.getTotalSize()}px`, position: "relative", width: "100%" }}>
        {virtualizer.getVirtualItems().map((vi) => {
          const result = results[vi.index];
          return (
            <div
              key={result.result_id}
              style={{
                position: "absolute",
                top: 0,
                left: 0,
                width: "100%",
                transform: `translateY(${vi.start}px)`,
                padding: "0.5rem",
              }}
            >
              <SearchResultCard result={result} />
            </div>
          );
        })}
      </div>
    </div>
  );
}
