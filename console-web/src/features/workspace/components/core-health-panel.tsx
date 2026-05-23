// task-3.2 §5.3 共享组件：CoreHealthPanel（R5 异常流 UI）。
// 自管 TanStack Query 拉 getCoreHealth + "重试" 按钮触发 invalidate（不真
// 触发 Core 探针，只重 fetch BFF snapshot — task-2.2 probe 内部 ticker 自动
// 周期探，UI 只需重 fetch 缓存）。Core offline → 红色 banner 提示"缓存的
// workspace + jobs 列表仍可只读浏览"。
"use client";

export function CoreHealthPanel() {
  // RED 占位
  return <div data-testid="core-health-panel">CoreHealthPanel</div>;
}
