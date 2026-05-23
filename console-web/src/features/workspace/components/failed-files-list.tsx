// task-3.2 §5.3 共享组件：失败文件列表 + 错误明细 collapsible。
export interface FailedFilesListProps {
  failedFiles: string[];
  errorMessage: string | null;
}

export function FailedFilesList({ failedFiles, errorMessage }: FailedFilesListProps) {
  // RED 占位
  return (
    <div data-testid="failed-files-list">
      <span>{failedFiles.length} failed</span>
      {errorMessage && <span>{errorMessage}</span>}
    </div>
  );
}
