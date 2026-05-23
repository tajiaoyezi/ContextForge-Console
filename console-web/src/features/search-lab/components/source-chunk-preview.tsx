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
        className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800"
        data-testid="preview-disabled-placeholder"
      >
        Preview 已禁用，开启见 Settings
      </div>
    );
  }
  // 按行渲染 + 行号锚点（lineStart 起，文本切行）
  const lines = chunkText.split("\n");
  return (
    <pre
      className="overflow-x-auto rounded border border-gray-200 bg-gray-50 px-3 py-2 text-xs font-mono leading-relaxed text-gray-900"
      data-testid="chunk-preview"
      aria-label={`source chunk lines ${lineStart}-${lineEnd}`}
    >
      {lines.map((line, i) => (
        <div key={i} className="flex">
          <span className="mr-3 inline-block w-10 select-none text-right text-gray-400">
            {lineStart + i}
          </span>
          <code>{line || " "}</code>
        </div>
      ))}
    </pre>
  );
}
