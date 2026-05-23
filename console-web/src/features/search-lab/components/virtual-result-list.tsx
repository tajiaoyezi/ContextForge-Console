// task-4.2 §5.3 <VirtualResultList>：top_k > 50 时虚拟滚动包 SearchResultCard 列表
// （R6 内存压力缓解；TanStack Virtual 兑现 PRD §User Flow 1000+ 条边界场景）。
"use client";

import { useRef } from "react";
import { useVirtualizer } from "@tanstack/react-virtual";
import type { SearchResult } from "@/lib/api/search";
import { SearchResultCard } from "./search-result-card";

export interface VirtualResultListProps {
  results: SearchResult[];
}

// estimateSize=200px 单卡片估高（实际渲染时 TanStack Virtual 会用真实高度修正）
// overscan=5 渲染视口外缓冲，滚动顺畅 + 减少 layout thrash
export function VirtualResultList({ results }: VirtualResultListProps) {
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
      className="h-[600px] overflow-auto rounded border border-gray-200 bg-white"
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
