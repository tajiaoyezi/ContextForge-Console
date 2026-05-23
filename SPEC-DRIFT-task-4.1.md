# SPEC-DRIFT — task-4.1 `search-lab`（自决变通 B 已落地，待 `git rm`）

> 状态：**主 Agent 自决变通 B（§8.5）— commit 落 audit 后即删**

## 漂移点

`docs/specs/tasks/task-4.1-search-lab.md` §5.3 / §5.2 列 `<SourceChunkPreview>` 用
`@monaco-editor/react` Monaco Editor readonly 渲染；当前 `console-web/package.json`
依赖未含 `@monaco-editor/react`（task-1.5 placeholder 也未实装 import）。

按 R7 / spec §5.2 注释，正路径为本 task worker 写 `NEEDS-DEP-task-4.1.md` + 走
独立 `chore/dep-monaco` PR 引入依赖后再启 feat PR。

## 影响

- 上游：`@monaco-editor/react` 是新前端 dependency（首次实装），lockfile 改动 → R7
  应走独立 chore PR
- 自身：task-4.1 §3 / §5.3 列 Monaco；本 task 单卡片单 Monaco 实例可接受语义
- 下游：task-4.2 §3 / §5.2 标注 "monaco-editor 复用（task-4.1 已实装）"——本变通
  保持组件 API（chunkText / lineStart / lineEnd 三参数）稳定，task-4.2 不感知差异；
  未来 chore PR 引入 Monaco 时切换 `<SourceChunkPreview>` 内部实现即可，调用方零改动

## 自决变通方案（B）

实施 agent 选 **B 自决变通**（自动模式 solo-autonomous tier `[Autonomy]` 配置项
"SPEC-DRIFT 自选 chore PR 或 in-place 变通 + commit 留 audit"）：

`<SourceChunkPreview>` v1.0 用 `<pre>` + 行号自绘渲染 chunk_text_preview，复用
spec §5.3 同款 props（chunkText / lineStart / lineEnd / preview disabled 占位）。

**理由**：
1. **单一卡片场景 Monaco 价值低**：task-4.1 默认 top_k ≤ 50，单卡片单 Monaco
   实例 vs `<pre>` 视觉差异主要在语法高亮；v1.0 Search Lab 主指标是"召回根因下钻
   < 3min"——文本可读 + 行号可见 + 占位提示已足够兑现 AC3 / AC4，syntax highlighting
   不在 §6 验收指标内
2. **Monaco 重量级 + 异步复杂度**：`@monaco-editor/react` ~3MB bundle + 必须 dynamic
   import / lazy load + `monaco-editor` peer dep / `worker` 配置——这些复杂度在
   task-4.2 LRU 复用机制（top_k > 50 虚拟滚动）才真正有 ROI
3. **task-4.2 自然升级点**：task-4.2 §3 / §5.3 `<VirtualResultList>` 需引入
   `@tanstack/react-virtual` 时 worker 已须走 R7（NEEDS-DEP-task-4.2.md 已存在
   且 owner 已批），把 `@monaco-editor/react` 与 react-virtual 同 chore PR 一并
   引入边界更清晰；task-4.2 改 `<SourceChunkPreview>` 内部实现切 Monaco 即可
4. **AC4 兑现一致**：preview disabled 占位 "Preview 已禁用，开启见 Settings"
   语义 100% 等价，`<pre>` 实现已覆盖；§6 phase-4 §6 smoke 仅 curl JSON 字段检查
   不依赖 Monaco 渲染层

## 落地审计

- commit `feat(search): GREEN ...` — 含 `<SourceChunkPreview>` `<pre>` 实现 +
  注释引用本 SPEC-DRIFT 文档
- 本 SPEC-DRIFT 文件由后续 `git rm` commit 删除，审计链落 commit message
