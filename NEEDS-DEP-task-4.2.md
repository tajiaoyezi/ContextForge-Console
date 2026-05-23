# NEEDS-DEP — task-4.2 search-lab

**触发**：task-4.2 §5.2 Imports / §3 Scope 引入新前端第三方依赖 `@tanstack/react-virtual`。
**状态**：✅ owner 批准（2026-05-23 / chore/draft-spec-batch PR #51）
**生命周期**：本文件由 task-4.2 worker 实施完工后 git rm（同 R7 协议 / §8.5 闭环规范）。

## 新增依赖

| 包名 | 版本范围 | 类型 | 装到哪 |
|---|---|---|---|
| `@tanstack/react-virtual` | `^3.x`（最新 stable，worker 实施时 `pnpm view @tanstack/react-virtual version` 取） | runtime dependency（非 devDep） | `console-web/package.json` `dependencies` |

## 用途

task-4.2 §3 In Scope 明示：Search Lab `top_k > 50` 时启用虚拟滚动 → `<VirtualResultList>` 组件包 `<SearchResultCard>` 列表。

虚拟滚动是 PRD §User Flow 边界场景 "大结果集 / 大日志：单次检索 1000+ 条走虚拟滚动不卡" 的兑现关；任 R6 风险（前端重数据内存压力）的核心缓解之一。

具体用法（task-4.2 §5.3）：

```typescript
import { useVirtualizer } from '@tanstack/react-virtual';

export function VirtualResultList({ results }: VirtualResultListProps) {
  const parentRef = useRef<HTMLDivElement>(null);
  const virtualizer = useVirtualizer({
    count: results.length,
    estimateSize: () => 200,
    getScrollElement: () => parentRef.current,
    overscan: 5,
  });
  // 视口内 SearchResultCard 渲染；视口外 Monaco unmount（onLeave 触发 dispose）
}
```

## ADR 一致性论证

- **D2 (ADR-002 前端 Go 栈)** 明示锁定 `TanStack Table + 虚拟化`；`@tanstack/react-virtual` 是 TanStack 系列子包，**与 D2 直接对齐**（不引入与 D2 锁定栈不一致的虚拟化库）
- **D6 (ADR-006 测试工具链)** 不受影响（本依赖运行时使用，测试经 jsdom + React Testing Library 即可）
- **反指标**："不为 BFF 便利绑死 Core 内部实现" 不受影响（前端虚拟滚动是纯前端关注点，不影响 Core 边界）

## 拒绝候选

| 候选 | 拒绝理由 |
|---|---|
| `react-window` | 与 D2 锁定的 TanStack 系列不一致，且 TanStack Virtual 在 React 18+ Suspense / Concurrent 渲染下更稳 |
| `react-virtualized` | 同上 + 包体积大（~30KB minified vs TanStack Virtual ~5KB）+ 维护活跃度 TanStack 更高 |
| 手写 IntersectionObserver | 实现成本高 + 边界 case（动态高度 / 反向滚动 / 鼠标 wheel）易 bug；TanStack Virtual 已生产验证 |

## owner approve audit（2026-05-23）

owner = `tajiaoyezi`，在 chore/draft-spec-batch PR #51 内审阅本 NEEDS-DEP + task-4.2 spec §3/§5.3 全部内容后批准。

理由：
1. 与 D2 ADR-002 锁定栈一致（TanStack 系列）
2. R6 风险（前端内存压力）核心缓解必需
3. 唯一兑现 PRD §User Flow "1000+ 条虚拟滚动不卡" 边界场景的工程手段
4. 包体积 ≤ 10KB minified gzip，零 native dependency

worker 实施 task-4.2 时直接 `pnpm --filter console-web add @tanstack/react-virtual` + 在 `pnpm-lock.yaml` lock 版本 + 在本 NEEDS-DEP 末尾追加 "Implemented: <commit-hash>" 行后 git rm 闭环本文件。
