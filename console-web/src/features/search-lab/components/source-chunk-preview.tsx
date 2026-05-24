// task-4.1 §5.3 <SourceChunkPreview>：chunk_text_preview readonly 渲染。
//
// D5 / AC4：chunkText="" → "Preview 已禁用，开启见 Settings" 占位（不显敏感正文）。
//
// 实施变通（task-4.1 SPEC-DRIFT 自决 B）：spec §5.3 列 Monaco Editor readonly。v1.0
// 单卡片场景用 <pre> + 行号已足够（top_k ≤ 50；Monaco LRU 复用机制属 task-4.2 大
// 结果集场景）。Monaco 升级留 task-4.2 引入 @monaco-editor/react 时统一切换 —
// 本组件 props 保持 chunkText / lineStart / lineEnd 三参数稳定，未来切 Monaco
// 调用方无改动。详见同 PR commit "drift(search): task-4.1 Monaco 自决变通"。
export interface SourceChunkPreviewProps {
  chunkText: string;
  lineStart: number;
  lineEnd: number;
}

export function SourceChunkPreview({ chunkText, lineStart, lineEnd }: SourceChunkPreviewProps) {
  if (chunkText === "") {
    return (
      <div
        className="rounded-[var(--radius-sm)] border border-[var(--warn)] bg-[var(--warn-soft)] px-3 py-2 text-[11px] text-[var(--fg-1)]"
        data-testid="preview-disabled-placeholder"
      >
        预览已禁用，开启请前往设置
      </div>
    );
  }
  // 按行渲染 + 行号锚点（lineStart 起，文本切行）
  const lines = chunkText.split("\n");
  return (
    <pre
      className="mono overflow-x-auto rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-inset)] px-3 py-2 text-[11px] leading-relaxed text-[var(--fg-1)]"
      data-testid="chunk-preview"
      aria-label={`源代码块 第 ${lineStart}-${lineEnd} 行`}
    >
      {lines.map((line, i) => (
        <div key={i} className="flex">
          <span className="mr-3 inline-block w-10 select-none text-right text-[var(--fg-4)]">
            {lineStart + i}
          </span>
          <code>{line || " "}</code>
        </div>
      ))}
    </pre>
  );
}
