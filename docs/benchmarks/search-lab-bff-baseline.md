# Search Lab BFF Baseline — 2026-05-24

- **Commit**: 76aaf6b
- **Iterations**: 50
- **Mode**: Mock Adapter (0ms Core 耗时基线)
- **Endpoint**: POST /api/v1/search （body: hybrid + top_k=10）

## 耗时分布 (ms)

| Metric | Value (ms) |
|---|---|
| mean | 1.5 |
| P50  | 0.8 |
| P95  | 1.0 |
| P99  | 13.0 |
| max  | 21.9 |
| min  | 0.7 |

## 阈值与上下文 (PRD §Constraints / R2)

- v1.0 BFF 额外开销目标：P95 < 300ms（不含 Core 检索耗时）
- 本 baseline 为 Phase 7 task-7.3 真 Core 验收对比基线（Mock=0ms Core）
- 真 Core 验收脚本：tools/bench/search-lab-bff.sh 500 （task-7.3 §3）
