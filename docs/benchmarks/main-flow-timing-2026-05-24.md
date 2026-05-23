# Main Flow Timing — 2026-05-24

- Iterations: 10
- API call sequence: workspaces → search hybrid top_k=10 → trace → drilldown
- Target: **P95 < 180,000ms (3min)** (PRD §Success Metrics 主指标)
- 注：v1.0 用 curl 串行近似；真实 user-flow timing (含浏览器渲染) 留 v1.x

| Metric | Value (ms) |
|---|---|
| mean | 1000.9 |
| P50  | 1000.2 |
| P95  | 1032.8 |
| P99  | 1032.8 |
| max  | 1032.8 |

✅ P95 (1032.8ms) << 180,000ms target — 主指标兑现
