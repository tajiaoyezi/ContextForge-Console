# Search Lab BFF Baseline — 2026-05-23 (Mock Adapter)

- **Commit**: TBD（task-4.2 PR merge 时填实；当前 worktree 内首次本地跑产出 + commit）
- **Iterations**: 50
- **Mode**: Mock Adapter (0ms Core 耗时基线)
- **Endpoint**: POST /api/v1/search （body: hybrid + top_k=10）

## 耗时分布 (ms) — 占位 / 待真实跑产出覆盖

| Metric | Value (ms) | 备注 |
|---|---|---|
| mean | TBD | console-api 启动后跑 `bash tools/bench/search-lab-bff.sh 50` 重生本表 |
| P50  | TBD | |
| P95  | TBD | 目标 < 300ms（Mock 路径预期 << 50ms） |
| P99  | TBD | |
| max  | TBD | |
| min  | TBD | |

## 阈值与上下文 (PRD §Constraints / R2)

- v1.0 BFF 额外开销目标：P95 < 300ms（不含 Core 检索耗时）
- 本 baseline 为 Phase 7 task-7.3 真 Core 验收对比基线（Mock=0ms Core）
- 真 Core 验收脚本：`tools/bench/search-lab-bff.sh 500` （task-7.3 §3）

## 自动化重生

```bash
# 1. 跑 console-api（mock 模式默认）
go -C console-api run ./cmd/console-api &

# 2. 等待 token 文件生成（首次启动会自动写）
sleep 3

# 3. 跑 bench 脚本（自动覆盖本文件）
bash tools/bench/search-lab-bff.sh 50

# 4. kill console-api
kill %1
```

## 当前状态

- ✅ bench 脚本就绪（`tools/bench/search-lab-bff.sh`）
- ✅ baseline 报告模板就绪
- 🔲 真实数据待 task-4.2 merge 后由 task-7.3 启 docker compose 全栈跑（脚本会自动覆盖本文件）
