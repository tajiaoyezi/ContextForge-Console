// task-6.1 §3 路由 wrapper：/eval-reports/compare?run_ids=a,b,c → EvalCompareView。
import { Suspense } from "react";
import EvalCompareView from "@/features/eval/eval-compare-view";

// Next.js 15: useSearchParams() 在被 prerender 的页面里必须有 Suspense 边界，
// 否则 `next build` 静态导出阶段会抛 CSR bailout 错误（见 nextjs.org/docs/messages/missing-suspense-with-csr-bailout）。
export default function Page() {
  return (
    <Suspense fallback={<p className="p-6 text-[12px] text-[var(--fg-3)]">加载中...</p>}>
      <EvalCompareView />
    </Suspense>
  );
}
