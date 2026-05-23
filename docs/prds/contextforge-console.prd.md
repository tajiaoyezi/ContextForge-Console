# ContextForge Console · 产品需求文档（PRD）

> 本 PRD 由 `/s2v-prd` 生成。
>
> ⚠️ **不要手工重命名章节标题**（`/s2v-init` 按"中文｜English"双语锚点解析）。修改章节内容随时可以；改章节名会让 init 漏读字段。
>
> 解析逻辑：`## Vision` 或 `## 愿景` 任一命中即认；但 `## 产品愿景` / `## Product Vision` 会失败（不在双语模板内）。

**生成日期**：2026-05-17
**作者**：tajiaoyezi
**版本**：v1.0

---

## Vision｜愿景

3-6 个月后，自建 ContextForge Core 的个人开发者与 1-5 人 AI 应用团队，能在一个贴合 ContextForge 领域模型的本地控制台里，把“索引 → 检索 → rerank → memory → Agent 回答 → citation → eval”整条链路可视化、可操作、可观测：单 query 召回排查从 10-20 分钟降到 3 分钟内，Agent 答错时 1 分钟内下钻到对应 retrieval trace / citation / source chunk，新成员半天内跑通 workspace/index/search/eval 基础流程。

其关键差异在于它**不是通用 LLM observability 平台**，而是以 workspace / index job / source file / source chunk / retrieval method / rerank result / memory item / agent scope / citation / eval run / Core adapter 为一等对象的**领域专属控制平面**；配合 local-first 私有化、本地代码/文档/日志混合语料支持、可操作任务编排、Search Lab 检索调试与 MemoryOps 治理，让目标用户在处理 ContextForge 相关的索引、检索、记忆、citation、eval 问题时，优先打开 ContextForge Console，而不是依赖通用 APM、临时脚本、裸 API 或日志文件排查。

---

## Problem Statement｜问题陈述

**谁有这个问题**：
正在自建 ContextForge Core 的个人开发者、AI Agent 工程师、后端 / 平台工程师，以及 1-5 人小型 AI 应用团队。核心使用者是每天需要调试本地 workspace 索引、上下文检索、Agent 记忆与 Eval 结果的工程人员。

**痛点**：
没有 Console 前，用户通过 CLI、裸 API/SDK 脚本、stdout 日志、本地数据库与临时 JSON 文件使用 Core。一次检索质量迭代需手动调 API、格式化 JSON、打开本地文件、肉眼比较 top-k / score / reason 再调参重试，耗时 10-20 分钟，一天试不了几轮。Agent 回答错误时，很难快速判断问题来自索引缺失、召回错误、rerank 异常、memory 污染、agent scope 错误还是模型幻觉。最痛集中在检索调试、索引排障、记忆治理、Eval 对比与统一可观测性五块。

**现状**：
现有应对方式包括 CLI、`curl`/SDK 脚本、查看 Core stdout 日志、直接查 SQLite/JSON、本地临时表格，以及 Grafana / Prometheus / Langfuse / Arize Phoenix / LangSmith / W&B Weave / TruLens / Ragas / Mem0 / Zep / Letta ADE / LangGraph Studio 等通用 LLM observability、RAG eval、Agent memory、向量库 UI（Qdrant / Weaviate / Milvus Attu / Chroma）与搜索相关性工具（Vespa / Elastic / OpenSearch Relevance Workbench）。

这些方案的问题是：CLI 不适合长期观测与横向对比；脚本不可复用、对新成员不友好；日志不理解 ContextForge 的 workspace/chunk/memory/eval 领域模型；直接查存储有误操作风险；通用 APM / 评估工具无法触发索引任务、治理记忆，也不能展示 ContextForge 原生的 retrieval trace / citation / agent scope / eval run。

**为什么是现在**：
ContextForge Core 的领域边界已收敛为 Agent Context Infrastructure / MemoryOps 平台，核心对象稳定为 workspace、index job、search trace、memory item、eval run、observability event。随着 workspace、Agent、记忆与 eval run 数量增长，CLI/API 已无法支撑高频检索调试、记忆治理与评估对比。Console 可在不重写 Core 算法的前提下把 Core 能力转化为可视化、可操作、可观测的控制平面，并反向推动 Core API 契约稳定。

---

## Users & Context｜用户与场景

**主要用户**：
- **个人开发者 / AI Agent 工程师**：自建 Core，每天调试本地 workspace 索引、上下文检索、Agent 记忆与 Eval。
- **后端 / 平台工程师**：负责把 ContextForge 接入 Agent 应用，需排障召回质量与索引/记忆问题。
- **1-5 人小型 AI 应用团队成员**：协作迭代 RAG / Agent，需要可复用、对新成员友好的调试入口。

**v1.0 用户范围说明**：
v1.0 虽面向 1-5 人小团队的使用场景，但产品形态仍是 **Local Console / 单用户模式**。团队成员可以各自在本地运行 Console。共享 workspace、多人权限、RBAC、审计日志、SSO、多租户和团队协作属于 v1.x。

**次要用户 / 利益相关者**：
- **决策者（技术负责人 / 平台负责人 / 小型团队 CTO）**：负责 AI Agent 基础设施选型、私有化部署与研发效率决策；不每天用，但被 Console 的可观测性与上手成本影响。
- **ContextForge Core 维护者**：关心 Console 不绑死 Core 内部实现、不拖慢 Core 迭代。
- **安全 / 合规相关方**：关心 source chunk / memory / log 可视化带来的数据泄露面与访问控制。
- **运维**：关心多服务部署与维护成本。

**关键使用场景**：
1. **召回质量调试**：在 Search Lab 输入 query，对比不同检索方法/参数的 top-k，定位“某文件为什么搜不到”。
2. **索引排障**：触发索引任务，监控 parse/chunk/embed/index 阶段进度，定位失败文件与失败阶段。
3. **Agent 答错根因下钻**：从某次 Agent 回答下钻到对应 retrieval trace / citation / source chunk，判断问题层级。
4. **记忆污染治理**：按 agent scope 浏览 memory item，对污染项执行 deprecate / soft delete，对正确项执行 pin。
5. **Eval 回归对比**：调参后跑 eval，与最近 5 次 run 并排看指标升降与用例级 diff。

---

## Core Capabilities｜核心能力

> ≤ 5 条。多于 5 条说明范围还没收敛 — 拆 v1.0 / v1.1 / v2.0。

1. **Workspace & Index 控制平面**：可视化管理本地单用户 workspace（连接、配置、切换），触发并监控索引任务，展示 parse/chunk/embed/index 阶段进度、失败文件和错误明细。例：对一个本地代码仓库一键触发重建索引，实时看到 1,200 个文件中第 800 个 embed 失败。
2. **Search Lab（端到端检索调试）**：输入 query + 检索方法/参数，可视化 top-k 的 score、rerank 前后排名、source file/chunk、citation、retrieval trace，支持快速迭代对比。例：同一 query 切换 vector/hybrid，并排看 top-5 chunk 差异，定位“某文件为什么搜不到”。
3. **MemoryOps 记忆治理**：按 agent scope 浏览 memory item，执行 inspect / soft delete / pin / deprecate。破坏性操作必须二次确认。v1.0 中 delete 默认语义为 soft delete；若 Core 支持 hard delete，必须通过高级配置显式开启，并再次确认。例：发现某 agent 因一条过期 memory 持续答错，pin 正确项并 deprecate 污染项。
4. **Eval 评估报告**：触发检索评估、持久化 eval run、默认保留并对比最近 5 次 run（指标 + 用例级 diff）。N 值可配置，默认值为 5。例：调参后跑 eval，与上一次 run 并排看 recall@k 升降及回归用例。
5. **统一可观测性与 Core 连接状态**：聚合 Core 在索引/检索/MemoryOps/Eval/Agent 集成五条链路的状态、错误日志、性能指标与连接健康状态，通过 SSE 实时推送到前端；该能力通过版本化 Core Integration Contract + 多 Adapter（HTTP/gRPC/CLI/Mock）隔离 Core。例：Agent 答错时，1 分钟内从某次回答下钻到对应 retrieval trace + citation + source chunk。

**明确不做（Out of Scope，至少列 3 项）**：
- **不重实现 Core 算法**：索引/分块/embedding/向量召回/rerank/记忆存储/eval 算法一律由 Core 提供，Console 只编排与展示。
- **v1.0 不做团队协作面**：多用户、RBAC、审计日志、SSO、多租户、workspace 权限隔离一律 v1.x；v1.0 Workspace 限定本地单用户。
- **不做通用 LLM observability 替代品**：不替代 Langfuse/Phoenix/LangSmith 的全量 LLM trace/prompt 管理；只覆盖 ContextForge 领域链路。
- **不直接触碰 Core 内部存储**：不读写 Core 内部数据库/索引文件/未版本化 schema，只经 Contract v1。
- **不做公网 SaaS / 移动原生 / Electron 桌面**：v1.0 仅 Docker Compose 本地/私有化。
- **v1.0 不承诺企业合规认证**：SOC2/GDPR/等保不在 v1.0 范围；v1.0 只承诺本地优先与安全默认收敛。

---

## User Flow｜用户流程

**主流程（happy path）—— Search Lab 召回调试（v1.0 核心场景）**：
1. 打开 Console（Local，localhost），选择 / 连接一个本地单用户 workspace。
2. 进入 Search Lab，输入 query，选择检索方法（vector / keyword / hybrid）与参数。
3. console-api（BFF）经 `coreadapter` 调用 Core Search 能力，返回 top-k。
4. UI 可视化每条结果的 score / rerank 前后排名 / source file / source chunk / citation / retrieval trace。
5. 用户对比 top-k、调参或定位“某文件为什么搜不到”，重试迭代。
6. 终态：用户在 < 3min 内定位根因（索引缺失 / chunk 错误 / 召回失败 / rerank 异常 / memory 污染 / scope 错误 / 模型幻觉）。

**异常流（≥ 2 项）**：
- **Core 不可达 / Adapter 连接失败**：健康检查探测 Core → UI 显示 Core 离线 + 最近成功连接时间 + 重试入口；已缓存只读数据仍可浏览。
- **索引任务失败**：状态机置 failed → 可观测面板高亮失败阶段（parse/chunk/embed/index）+ 失败文件 + Core 错误明细，用户可重试。
- **检索空结果 / 超时**：区分“Core 返回空” vs “BFF 超时” vs “Core 报错”，分别给诊断提示而非泛化报错。

**边界场景（≥ 1 项）**：
- **大结果集 / 大日志**：单次检索 1000+ 条走虚拟滚动不卡；Logs 页 10,000 行增量加载；超限分页/截断并提示。
- **敏感数据预览**：source chunk / memory / log 含凭证或 PII 时继承 Core redaction，且用户可全局关闭 preview。

**失败诊断分类（保留在 User Flow 内，不新增顶层章节）**：

| 根因类型 | Console 需要展示的证据 | 依赖 Core 字段 / 对象 |
|---|---|---|
| 索引缺失 | 文件不在 index job 产物中，或从未被扫描 | `IndexJob`, `FileIndexStatus` |
| 文件被忽略 | 文件命中 denylist / ignore rule / workspace allowlist 外 | `WorkspaceConfig`, `IndexJob.skipped_files` |
| chunk 错误 | chunk 过大/过小/缺失 line range，导致召回上下文不可用 | `SourceChunk.chunk_id`, `line_start`, `line_end`, `chunk_text_preview` |
| 召回失败 | candidate list 未出现目标 chunk | `RetrievalTrace.candidate_generation_steps` |
| rerank 异常 | rerank 前后排名异常变化，相关 chunk 被降权 | `rank_before_rerank`, `rank_after_rerank`, `RerankStep` |
| memory 污染 | 命中过期、错误、deprecated memory | `MemoryItem.memory_id`, `status`, `source_ref`, `hit_count` |
| scope 错误 | agent_scope 过滤掉目标内容，或错误 scope 命中 | `AgentScope`, `scope_filter_result` |
| 模型幻觉 | final context 无支持 citation，或 citation 与回答不匹配 | `Citation`, `final_context_count` |

---

## Technical Approach｜技术方案

- **项目类型**：Web 控制台 —— Browser Web App + Go BFF API + ContextForge Core Adapter。前端提供可视化控制台 UI，后端负责认证、配置管理、任务编排、状态聚合、日志流转与 OpenAPI 暴露，经 HTTP Adapter / gRPC Adapter / CLI Adapter / Mock Adapter 调用 Core。不是 Mobile / Desktop / 普通 Library，也不是替代 Core 的后端实现。
- **技术栈**：前端 Next.js + React + TypeScript + Tailwind CSS + shadcn/ui + Radix UI + TanStack Query + TanStack Table + Zustand + React Hook Form + Zod + Recharts/ECharts + Monaco Editor；测试 Vitest + Playwright。后端 Go + Gin + OpenAPI；PostgreSQL（Console 元数据）+ Redis（任务状态缓存/日志流/轻量队列）；SSE 实时推送。Core 保持 Go + Rust hybrid，Console 不实现 Core 算法，仅经 Adapter 调用。
- **Adapter 口径**：v1.0 的正式 Adapter 形态为 HTTP Adapter、gRPC Adapter、CLI Adapter、Mock Adapter。Core Go SDK 可作为 Adapter 的内部实现依赖，但不作为 v1.0 独立 Adapter 类型暴露。
- **关键模块边界**（≥ 3 个，越具体越好）：
  - `console-web/features/*`：前端功能域（workspace / search-lab / memory / eval / observability 各为独立 feature 模块）。
  - `console-api/internal/coreadapter`：Core Integration Contract v1 适配层，提供 HTTP / gRPC / CLI / Mock 四种 Adapter，是 Console↔Core 的**唯一边界**；feature 模块禁止绕过 adapter 直连 Core 内部存储或未版本化 API。
  - `console-api/internal/jobs`：索引任务编排与状态机（创建 / 取消 / 进度跟踪 / 失败重试 + `trigger_source` 埋点）。
  - `console-api/internal/observability`：跨 5 链路的状态/错误日志/指标聚合 + SSE 实时推送 + Core 健康检查。
  - `console-api/internal/memory`：MemoryOps 治理代理（inspect / soft delete / pin / deprecate + 二次确认 + operation record 持久化）。
  - `console-api/internal/eval`：eval run 触发 / 持久化（`schema_version`）/ 最近 5 次对比。
  - `console-api/internal/store`：PostgreSQL（Console 元数据 + migration）+ Redis（任务状态/日志流/轻量队列）。
  - `console-api/internal/security`：安全收敛（localhost bind、local token、redaction 继承、readonly、CORS 收敛、workspace allowlist、破坏性操作二次确认框架）。
- **架构风格**：前后端分离 —— 前端 Next.js SPA + 后端模块化单体 BFF（非微服务）+ `coreadapter` 隔离层；Core Integration Contract 作为技术边界，不作为 Console 重新实现 Core 能力的理由。
- **数据流（如适用）**：浏览器 → `console-web`(Next.js) → `console-api`(Gin BFF) → `internal/coreadapter`(HTTP/gRPC/CLI/Mock) → ContextForge Core；Console 元数据 → PostgreSQL；任务状态/日志流/轻量队列 → Redis；进度/日志/状态事件 → SSE 推送回前端。

**页面信息架构（保留在 Technical Approach 内，不新增顶层章节）**：
- Dashboard：Core health、最近 index job、最近错误、最近 eval run、最近 Search Lab query、系统状态摘要。
- Workspaces：workspace 列表、连接、配置、allowlist/denylist、索引状态、最近索引任务。
- Index Jobs：任务列表、任务详情、parse/chunk/embed/index 阶段进度、失败文件、错误明细、重试/取消。
- Search Lab：query 输入、检索参数配置、top-k 结果、score、rerank 前后排名、source chunk preview、citation、retrieval trace、参数对比。
- MemoryOps：agent scope、memory 列表、inspect、pin、deprecate、soft delete、operation history。
- Eval Reports：eval run 列表、默认最近 5 次对比、指标变化、case-level diff、失败 query、回归用例。
- Observability / Logs：Core health、Adapter 连接状态、SSE event、错误日志、性能指标、任务日志。
- Settings：Core Adapter 配置、安全配置、preview 开关、read-only mode、local token/basic auth 配置、CORS、workspace allowlist。

**Core Integration Contract v1 字段分级（保留在 Technical Approach 内，不新增顶层章节）**：
Contract v1 字段分为 `must-have` / `should-have` / `optional`。`must-have` 字段缺失时，Console 应在健康检查或诊断页明确提示“Core 未提供必需字段”，不得静默展示不完整 trace；`should-have` 字段缺失时，UI 应降级展示，并标注该字段缺失影响的诊断能力；`optional` 字段缺失时，UI 可优雅降级，不阻断核心流程。

**Contract v1 must-have 字段**：
- `Workspace`：`workspace_id`、`name`、`root_path`、`status`、`config_snapshot`、`created_at`、`updated_at`
- `IndexJob`：`job_id`、`workspace_id`、`trigger_source`、`status`、`stage`、`processed_files`、`total_files`、`failed_files`、`skipped_files`、`error_message`、`started_at`、`finished_at`、`last_heartbeat_at`
- `SearchRequest`：`query`、`workspace_id`、`agent_scope`、`retrieval_method`、`top_k`、`config_snapshot`
- `SearchResult`：`result_id`、`query_id`、`workspace_id`、`source_file_path`、`source_file_type`、`chunk_id`、`chunk_text_preview`、`line_start`、`line_end`、`score`、`rank_before_rerank`、`rank_after_rerank`、`retrieval_method`、`reason`、`citation`
- `RetrievalTrace`：`trace_id`、`query`、`expanded_query`、`candidate_generation_steps`、`lexical_candidates_count`、`vector_candidates_count`、`rerank_steps`、`scope_filter_result`、`final_context_count`
- `SourceChunk`：`chunk_id`、`workspace_id`、`source_file_path`、`line_start`、`line_end`、`chunk_text_preview`、`chunk_offset_start`、`chunk_offset_end`、`redaction_status`
- `Citation`：`citation_id`、`source_file_path`、`chunk_id`、`line_start`、`line_end`、`confidence`
- `MemoryItem`：`memory_id`、`agent_scope`、`content_preview`、`source_type`、`source_ref`、`created_at`、`updated_at`、`hit_count`、`status`
- `EvalRun`：`eval_run_id`、`workspace_id`、`config_snapshot`、`started_at`、`finished_at`、`metrics`、`case_results`、`schema_version`
- `ObservabilityEvent`：`event_id`、`event_type`、`severity`、`source`、`message`、`timestamp`、`trace_id`、`job_id`

---

## Constraints｜约束

- **运行时**：后端 Go 版本必须在工程初始化时通过 `go.mod` / `toolchain`、Dockerfile 和 CI 显式锁定；PRD 不使用 `Go 1.2x+` 这类模糊表述。前端构建依赖 Node 20+，具体版本通过 `package.json engines`、Dockerfile 和 CI 锁定。
- **平台**：Web 支持 Chrome / Edge / Firefox / Safari 最新稳定版，Desktop-first，不优先适配移动端；Console API 优先 Linux / macOS / Windows WSL2 或 Docker 环境；v1.0 默认运行在开发者本机或 Docker Compose 本地网络，连接同机/同网络的 Core。
- **性能**：普通元数据接口 P95 < 200ms；Search Lab 的 BFF 额外开销 P95 < 300ms（不含 Core 检索耗时）；任务创建接口 P95 < 500ms；日志/进度事件推送延迟 P95 < 1s；前端首屏可交互 < 3s；Search Results 支持 1000 条虚拟滚动；Logs 页支持 10,000 行增量加载；docker compose 首次启动（不含镜像拉取）目标 < 60s。v1.0 不按大型多租户 SaaS 并发设计。
- **安全**：处理源代码 / 内部文档 / 日志 / Agent memory / source chunk / citation / workspace 本地路径等敏感数据。v1.0 不承诺 SOC2/GDPR/等保，但必须 secure-by-default：默认绑定 localhost、启用最小认证、不默认外发遥测、workspace allowlist、继承 Core secret redaction、可关闭 source/memory/log preview、支持只读模式、CORS 默认收敛、破坏性操作（soft delete memory / 取消任务 / 改配置）二次确认。团队多用户/RBAC/审计/SSO/workspace 权限隔离作为 v1.x。
- **最小认证形态**：v1.0 默认采用启动时生成的 local access token。Console API 默认绑定 `127.0.0.1`，首次启动在终端输出一次性访问链接或 token；basic auth 作为配置项可选；不采用“仅信任 localhost 且无 token”的方案。
- **指标采集与遥测**：v1.0 的产品使用指标默认仅本地采集和存储，不自动外发。采集范围包括 Search Lab 调试耗时、query 调试次数、`IndexJob.trigger_source`、Eval run 对比次数、MemoryOps 操作类型和主流程完成时间。若后续需要上传匿名遥测，必须采用显式 opt-in，并不得上传 source chunk、memory body、日志正文、workspace 本地路径或未 redacted 的敏感内容。
- **兼容性**：兼容对象是版本化 Core Integration Contract v1（实现 Contract v1 的 Core），非 Core 内部实现；经 Adapter 兼容 Core HTTP/gRPC Server 或 CLI，不直接读取 Core 内部数据库/索引文件/未版本化 schema；v1.0 至少支持 HTTP Adapter、gRPC Adapter、CLI Adapter、Mock Adapter；核心对象含 Workspace/IndexJob/SearchResult/SourceChunk/MemoryItem/EvalRun/ObservabilityEvent/CoreHealth/AgentScope/Citation；Console 元数据走 DB migration，search trace / eval result / memory operation record 等持久化数据带 `schema_version`；不承诺兼容历史原型版本。
- **发布**：v1.0 主发布 Docker Compose 本地启动（默认 console-web / console-api / PostgreSQL / Redis + Core Server 或 Core Adapter 配置），面向开发者本机或私有化环境；开发模式 `pnpm dev`（前端）+ `go run ./cmd/console-api`（后端），依赖经 docker compose 提供。v1.0 不提供公网 SaaS，不以 npm/PyPI/Electron 为主分发；后续版本可提供 all-in-one Docker 镜像、单二进制 `contextforge-console` 或集成到 `contextforge console` 命令。回滚策略：版本化 compose + Contract 版本固定，回退到上一个已知良好 compose tag。

---

## Implementation Phases｜实施阶段

> `/s2v-init` 会读这张表批量生成 phase spec 和 task spec。要求：
> - `description` 列写“完成后能做什么”，不写 TODO 风格
> - `scope` 列要列出**具体模块名 / 文件名**（不写“全部代码”）
> - `depends_on` 用 phase 编号；零依赖写 `-`
> - `parallel` 标“是 / 否”；写“是”时必须说明“可与谁并行”

| # | Phase 名称（kebab）| 描述（完成后能做什么）| 范围（涉及模块 / 文件）| 依赖 | 可并行 |
|---|---|---|---|---|---|
| 1 | foundation | console-web ↔ console-api ↔ Mock Core 端到端空链路跑通，有可运行外壳 | Contract v1 规格、`internal/coreadapter`（接口 + Mock Adapter）、`console-api`（Gin/OpenAPI 骨架）、`console-web`（Next.js 路由/布局骨架）、`internal/store`（Postgres migration 框架 / Redis 接入）| - | 否（基础设施）|
| 2 | platform-baseline | 安全默认收敛全开 + 实时通道 + Core 健康检查就绪（横切地基）| `internal/security`（localhost bind / local token / redaction 继承钩子 / readonly / CORS 收敛 / workspace allowlist / 破坏性操作二次确认框架）、`internal/observability` 的 SSE 推送基础设施 + Core 健康检查/连接状态 | 1 | 否（横切基础设施，被 3-6 依赖）|
| 3 | workspace-index | 可视化连接本地单用户 workspace，并通过 Mock / CLI / HTTP / gRPC Adapter 中至少一种可执行 Adapter 触发和监控索引任务 | `console-web/features/workspace`、`internal/jobs`（状态机/创建/取消/进度/失败重试 + `trigger_source` 埋点），基于 `coreadapter` Contract v1 开发，可先用 Mock / CLI Adapter | 2 | 是（可与 phase 4/5/6 并行）|
| 4 | search-lab | 核心 happy path：单 query 端到端检索调试与可视化对比 | `console-web/features/search-lab`、结果可视化（score/rerank 前后排名/source file/source chunk/citation/retrieval trace），基于 `coreadapter` Contract v1 开发，可先用 Mock / CLI Adapter | 2 | 是（可与 phase 3/5/6 并行）|
| 5 | memory-ops | MemoryOps 记忆治理闭环（按 scope 浏览 + inspect / soft delete / pin / deprecate）| `console-web/features/memory`、`internal/memory`（agent scope 浏览/inspect/soft delete/pin/deprecate + 二次确认 + operation record 持久化 `schema_version`），基于 `coreadapter` Contract v1 开发，可先用 Mock / CLI Adapter | 2 | 是（可与 phase 3/4/6 并行）|
| 6 | eval-reports | 触发 eval、持久化、默认保留并对比最近 5 次 run | `console-web/features/eval`、`internal/eval`（run 触发/持久化 `schema_version`/指标 + 用例级 diff 对比），基于 `coreadapter` Contract v1 开发，可先用 Mock / CLI Adapter | 2 | 是（可与 phase 3/4/5 并行）|
| 7 | integration | 真实 Core 全链路打通 + 异常/边界 + 验收 + 一键起 | 补全或替换为真实 HTTP/gRPC Adapter 并完成真实 Core 全链路验收、跨 5 链路可观测聚合 + 回答下钻 trace/citation/chunk、异常流（Core 不可达/任务失败/检索空·超时）、边界（1000+ 虚拟滚动/10k 日志增量/redaction & preview 开关）、`docker compose` 一键起、性能基准（P95 目标）、主流程 <3min 验收 | 3, 4, 5, 6 | 否 |

**Phase 验收标准（保留在 Implementation Phases 内，不新增顶层章节）**：

- **Phase 1 · foundation**：`console-web` 能打开基础布局；`console-api /healthz` 可访问；Mock Adapter 可返回 workspace/search/memory/eval 假数据；OpenAPI 文档可生成；Postgres migration 可执行；Redis 连接可用；Contract v1 must-have 字段清单完成首版。
- **Phase 2 · platform-baseline**：Console API 默认绑定 `127.0.0.1`；local access token 生效；CORS 默认收敛；read-only mode 可配置；source/memory/log preview 开关可配置；SSE 连接可建立并接收 mock event；Core health 页面能展示连接状态、最近成功连接时间和错误原因。
- **Phase 3 · workspace-index**：UI 可创建/连接本地 workspace；UI 可触发 index job；Job 状态支持 queued/running/succeeded/failed/cancelled；Index job 记录 `trigger_source`；可展示 parse/chunk/embed/index 阶段进度；可展示失败文件与错误明细；支持取消或重试任务。
- **Phase 4 · search-lab**：Search Lab 可输入 query；支持 vector / keyword / hybrid 三种检索参数；可展示 top-k、score、source file、source chunk preview、citation、retrieval trace；可展示 rerank 前后排名；1000 条 mock result 虚拟滚动不卡；Search Lab BFF 额外开销有基准记录。
- **Phase 5 · memory-ops**：可按 agent scope 浏览 memory item；可 inspect memory source；可 pin / deprecate / soft delete memory；soft delete / deprecate 操作必须二次确认；memory operation record 持久化并带 `schema_version`。
- **Phase 6 · eval-reports**：可触发 eval run；可持久化 eval run metadata 和 case result；可展示 recall@k / precision 或 Core Eval 定义的指标；默认可保留并对比最近 5 次 run；可展示用例级 diff 和失败 query。
- **Phase 7 · integration**：Mock Adapter 与真实 HTTP/gRPC Adapter 均通过 conformance test；`docker compose up -d` 可一键启动核心服务；Core 不可达 / 任务失败 / 检索空结果三类异常流可演示；redaction 与 preview 关闭策略可演示；Search Results 1000 条虚拟滚动与 Logs 10,000 行增量加载通过基准；Search Lab BFF 额外开销 P95 < 300ms；主流程单 query 召回排查能在演示中 < 3min 完成。

---

## Decisions Log｜决策日志

> `/s2v-init` 阶段 9.1 会把每条决策转成一份 ADR（默认 Status=Accepted）。
> 至少 3 条；至少覆盖 S2V 8 类决策中的任 3 类。
> 完整 8 类决策见 S2V `full-standard.md` §16.1。
> **`类别`列取值约束**：从 full-standard.md §16.1「8 类决策类别（唯一权威）」表的 8 个字面值中选其一 —— `架构` / `依赖` / `数据持久化` / `协议接口` / `安全` / `测试工具链` / `部署发布` / `兼容性`（**逐字照抄、勿用同义词**；下游 `/s2v-init` 渲染 ADR `Category` + 做“8 类是否都覆盖”审计按字符串相等匹配，写法不一致会让已覆盖类别被误判为未覆盖）。

| ID (D1, D2...) | 类别 | 决策（一句话）| 选择 | 候选方案 | 拒绝候选的理由 |
|---|---|---|---|---|---|
| D1 | 架构 | Console 作为 Core 之上的控制平面，所有 Core 操作只经版本化 Contract v1 + `coreadapter`，feature 模块禁止绕过 adapter | Contract v1 + `coreadapter` 单一边界（HTTP/gRPC/CLI/Mock 四 Adapter）；feature 模块不直连 Core | A 直读 Core 内部 SQLite/索引文件；B 嵌入 Core SDK 紧耦合 | A 误操作风险 + 绑死未版本化 schema、破坏 SDD 边界（违反反指标）；B 绑死 Core 内部实现拖慢 Core 迭代（Core 维护者反对），且无法 Mock 回归 |
| D2 | 依赖 | 前端 Next.js+React+TS+Tailwind+shadcn/ui+TanStack+Zustand+RHF/Zod+Monaco；后端 Go+Gin+OpenAPI | 上述栈 | 前端 Vue/Svelte 或纯 Vite SPA；后端 Python(FastAPI)/Node | Core 是 Go+Rust，后端用 Go 与 Core 同栈、可在 Adapter 内部复用 Go SDK、降低序列化阻抗与运维分裂；React+TanStack+shadcn/ui+Monaco 更适合本项目 v1.0 的复杂管理台/Search Lab/Trace Viewer/大表格调试场景，Vue/Svelte 亦可行但本项目优先选择 React 生态 |
| D3 | 数据持久化 | PostgreSQL 存 Console 元数据 + migration 管理；领域持久数据带 `schema_version`；Redis 存任务状态/日志流/轻量队列 | PG + 迁移工具 + `schema_version`；Redis 缓存/流 | SQLite 单文件；纯 Redis；纯内存不持久化 | 需保留并对比最近 5 次 eval run + memory operation 记录，需关系查询与 migration；PostgreSQL 更适合作为 v1.0 Docker Compose 默认元数据存储，SQLite 可作为后续 all-in-one/单二进制本地模式的可选存储；纯 Redis 无关系模型；纯内存丢失对比历史 |
| D4 | 协议接口 | BFF 对前端 REST + OpenAPI 契约；v1.0 实时推送用 SSE（非 WebSocket）；WebSocket 作为 v1.x 可选增强不进 v1.0 默认协议 | REST+OpenAPI + SSE | GraphQL；WebSocket 双向；gRPC-web 直暴露 | v1.0 单用户本地，SSE 单向推送（日志/进度/状态）足够且实现/调试/代理穿透简单；WebSocket 双向/重连复杂度对 v1.0 过度（保留为 v1.x 可选）；GraphQL 增前端复杂度；gRPC-web 直暴露破坏 BFF 编排与安全收敛层 |
| D5 | 安全 | 安全默认收敛（secure-by-default）：默认 localhost bind、local token、不外发遥测、workspace allowlist、继承 Core redaction、可关 preview、只读模式、CORS 收敛、破坏性操作二次确认 | secure-by-default 全开 | 默认 0.0.0.0 + 无认证图本地便利；安全项全部默认关 | Console 可视化读取 source chunk/memory/log，默认开放 = 数据泄露面（安全反对者）；反指标明确“安全默认收敛不得为易用性默认关闭”；v1.0 不承诺合规但必须 secure-by-default |
| D6 | 测试工具链 | 前端 Vitest+Playwright；后端 Go test+testify；Mock Adapter 作契约测试/E2E 的 Core 替身 | 上述工具链 + Mock Adapter 作 fixture | Jest+Cypress；只手测 | Vitest 与 Next/Vite 生态对齐启动快，Playwright 多浏览器（目标平台）优于 Cypress；Mock Adapter 复用为 fixture 支撑 Phase 3-6 无真实 Core 并行开发与回归 |
| D7 | 部署发布 | v1.0 主发布 Docker Compose（console-web/console-api/PG/Redis + Core 配置）；开发模式 pnpm dev + go run | Docker Compose 本地/私有化 | 单二进制；npm/PyPI；公网 SaaS | v1.0 本地/私有化优先，多服务依赖（PG/Redis）用 compose 编排 + 健康检查回应运维反对者；单二进制 / all-in-one 镜像作为后续形态（v1.0 主分发仍为 Docker Compose）；SaaS 不在 v1.0 范围 |
| D8 | 兼容性 | 兼容对象是 Core Integration Contract v1（实现 Contract v1 的 Core），非 Core 内部实现；至少支持 HTTP/gRPC/CLI/Mock 四 Adapter；不承诺兼容历史原型 | 锚定 Contract v1 + 四 Adapter 形态 | 兼容所有历史 Core 原型；耦合某 Core 内部 schema | 未版本化 schema 兼容成本无界且绑死 Core 迭代（违反反指标）；Contract v1 给清晰边界并允许 Mock/CLI 多形态适配 |

---

## Success Metrics｜成功指标

**主要指标**（Primary，≥ 1 个，必须可测量）：
- **单 query 召回排查时间**：从 10-20min 降到 **< 3min**（Search Lab 本地埋点计时 + 用户访谈交叉验证）。
- **“某文件为什么搜不到”定位时间**：**< 5min**。

**次要指标**（Secondary，≥ 2 个）：
- **本地索引任务经 Console 触发占比 ≥ 80%**（依据 `IndexJob.trigger_source`：Console 创建任务数 / 总任务数）。
- **核心用户每工作日 Search Lab 调试 query 数 ≥ 5**。
- **可保留、打开并对比最近 ≥ 5 次 eval run**，且能查看指标变化和用例级 diff。
- **新成员完成 workspace/index/search/eval 基础流程时间 < 0.5 天**（原 1-2 天）。
- **核心用户完成 ≥ 1 种 memory 治理操作**（inspect / soft delete / pin / deprecate）。

**指标采集说明**：
- v1.0 的产品使用指标默认仅本地采集和存储，不自动外发。
- 采集范围包括 Search Lab 调试耗时、query 调试次数、`IndexJob.trigger_source`、Eval run 对比次数、MemoryOps 操作类型和主流程完成时间。
- 若后续需要上传匿名遥测，必须采用显式 opt-in，并不得上传 source chunk、memory body、日志正文、workspace 本地路径或未 redacted 的敏感内容。

**反指标**（Anti-metrics — 优化主指标时不能牺牲的，≥ 1 项）：
- 不能为 Console 可视化牺牲 **CLI 一等入口**（CLI 仍可独立完成全流程）。
- 不能为易用性牺牲 **本地安全默认收敛**（localhost + local token + redaction 不得默认关闭）。
- 不能为 BFF 便利**绑死 Core 内部实现**（必须经版本化 Contract；Search Lab BFF 额外开销 P95 不得突破 300ms 上限无限膨胀）。

---

## Open Questions｜开放问题

> ≥ 1 项。零 open question 通常是危险信号 — 说明思考还没到位。

- [x] **Contract v1 定稿主导权与节奏**：谁主导 Core Integration Contract v1 定稿、与 Core 团队对齐节奏如何；需要 PM / Core owner 确认。
  - **收口（2026-05-23，chore/draft-spec-batch PR #51）**：owner = `tajiaoyezi`（项目所有者）；与 Core 团队对齐节奏 = **每 phase 收尾前同步一次 must-have 字段语义**（phase-3 / 4 / 5 / 6 / 7 各自 §6 end-to-end smoke 跑通后 ping Core team review；phase-7 task-7.3 conformance suite 跑过真实 Core 是最终验收关）。破坏性变更走 Contract v2（D8 / task-7.1 AC3 已落），不强升 v1。
- [ ] **反对者抵制缓解需调研**：CLI 死忠 / 已有 LLMOps 平台团队“重复建设”质疑 / 安全团队顾虑的缓解策略需 PM / UR 调研验证；该项属于业务/产品层风险，登记为开放问题而非技术风险。
- [ ] **可视化字段齐备性**：retrieval trace / agent scope / citation / rerank 前后排名 / chunk offset 等 Console 可视化所需字段，Core 是否齐备，需与 Core owner 核对 Contract v1 字段。
- [x] **Eval 指标口径**：eval run 指标口径（recall@k / precision / 自定义）由 Core Eval 定义；Console v1.0 默认对比最近 5 次 run，但指标定义与用例级 diff 粒度仍需 Core owner 确认。
  - **收口（2026-05-23，chore/draft-spec-batch PR #51）**：
    - **指标定义**：Console v1.0 **不强约束 metric 名集**——直接渲染 Core 返的 `EvalRun.metrics map[string]float64`（任意 key），按 key 字典序排表 + 跨 run delta；不假设 recall@k / precision 必存在（缺失时 row 显 `—`）
    - **N 值**：默认 5 / 上限 50 / 经 env `CONSOLE_API_EVAL_DEFAULT_RECENT_N` + `..._MAX_RECENT_N` 配（task-6.1 §5.3 Config struct 已落）
    - **用例级 diff 粒度**：以 `case_id` 作 matching key；比较 `score` / `passed` / `actual_chunks` 三字段；regression（baseline pass → compare fail）+ fix（baseline fail → compare pass）+ stable（同 pass/fail，列计数不列详情）三类（task-6.1 §5.3 BuildComparison 已落）
- [x] **Memory 治理数据策略**：memory operation record 的保留期、soft delete 是否可恢复、hard delete 是否允许开启，需与 Core owner 和安全相关方确认。
  - **收口（2026-05-23，phase-5 task-5.1 实施完成）**：v1.0 默认**仅 soft delete**（30 天 TTL 由 Core enforce，Console 只 publish event）；hard delete 留 v1.x 需 env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED=true` + 再次 ConfirmMiddleware 显式开启；memory_ops 表保留全量（即使 memory 本身 soft-delete）+ `schema_version='v1'` 字段（task-5.1 §5.3 已落）。
- [x] **Core 连接认证方式**：Console BFF 与真实 Core HTTP/gRPC Server 之间是否需要 token/mTLS/API key，v1.0 是否仅支持本地可信网络，需在 Phase 7 前确认。
  - **收口（2026-05-23，chore/draft-spec-batch PR #51 / 触发 task-7.1 Ready Gate）**：
    - **默认**：**trusted-network 模式**（env `CONSOLE_API_CORE_AUTH_MODE=trusted-network` 默认值）— 适用 v1.0 PRD §Constraints "默认运行在开发者本机或 Docker Compose 本地网络"场景；console-api `127.0.0.1` bind + Core 同机/同网，无外部威胁面
    - **可选**：**token-based**（env `CONSOLE_API_CORE_AUTH_MODE=token` + `CONSOLE_API_CORE_AUTH_TOKEN`）— Console BFF 调真 Core 时 HTTP Adapter 注入 `Authorization: Bearer <token>` header / gRPC Adapter 经 `grpc.WithPerRPCCredentials` 注入；适用 docker-compose 网络外访问 / 准生产场景
    - **v1.x 保留**：**mTLS**（env `..._MODE=mtls` + cert/key/ca path） — 高安全场景；v1.0 留接口字段位（task-7.1 §5.3 Config struct 已落 MTLSCertPath/KeyPath/CAPath），不实施 enforce 链路
    - **不外发遥测**：token / cert / 网络配置全部本地 env，符合 PRD §Constraints 安全 + §Success Metrics 反指标

---

## Technical Risks｜技术风险

> ≥ 3 项。

| # | 风险 | 概率 | 影响 | 缓解策略 |
|---|---|---|---|---|
| R1 | Core Integration Contract v1 未冻结 / Core 实际接口与 Contract 漂移 —— 整个架构锚定 Contract v1，Core 尚需“反向推动稳定”，频繁变更冲击 adapter + 全 feature | 高 | 高 | Contract 显式版本化 + Mock Adapter 作契约金标准 + 契约测试守门 + 变更吸收在 adapter 层；破坏性变更走 Contract v2 不强升；Console 以 Contract 反推 Core 收敛 |
| R2 | Search Lab 性能不达标 —— BFF 额外开销 P95<300ms + 1000 条虚拟滚动 + trace 可视化数据量大（核心 happy path + 主指标）| 中 | 高 | BFF 仅编排不重处理；trace 懒加载/分页；虚拟滚动 + 列裁剪；Phase 7 建性能基准用例回归 |
| R3 | 敏感数据泄露面 —— 可视化 source chunk/memory/log 含凭证/PII，redaction 继承不全或 preview 误开 | 中 | 高 | secure-by-default（D5）；redaction 失败 fail-closed；preview 默认可关 + 只读模式 + localhost bind + 不外发遥测；安全项纳入验收 checklist |
| R4 | Mock/CLI Adapter 与真实 HTTP/gRPC Adapter 行为漂移 —— P3-6 基于 Mock 开发，P7 接真实 Core 暴露未覆盖行为（错误码/分页/超时/字段语义），集成期返工 | 中 | 中 | Mock 严格贴 Contract v1 schema；adapter conformance test suite 同时跑 Mock 与真实 Core；Phase 7 预留集成缓冲 |
| R5 | 任务编排与状态一致性 —— 索引任务长耗时，Console 状态机(Redis)与 Core 真实状态不一致（Core 重启/任务丢失/重连），出现幽灵任务/进度卡死 | 中 | 中 | 以 Core 为权威源 + 定期 reconcile 对账；任务状态带心跳/TTL；UI 显示“最后同步时间”+ 手动刷新 |
| R6 | 前端重数据内存压力 —— Search Lab + Trace Viewer + 10k 行日志 + 多 Monaco 实例致浏览器内存膨胀/卡顿 | 中 | 中 | Monaco 实例复用/按需销毁；日志增量虚拟化；trace 分段加载；内存基准纳入 Phase 7 |
| R7 | Core 可视化字段不足或字段语义不一致 —— Console 可视化（retrieval trace span / rerank 前后排名 / chunk offset / citation source / agent scope / eval 用例级 diff）依赖 Core 暴露字段；若 Core 未暴露或字段语义跨版本不一致，UI 能力残缺或误导 | 中 | 高 | Contract v1 显式声明可视化必需字段为契约一部分；缺失字段 UI 优雅降级 + 明确标注“Core 未提供”；与 Core owner 核对字段清单（对应同名开放问题）；契约测试覆盖字段存在性与语义 |
| R8 | 最小认证或本地 token UX 过重，影响本地开发者使用体验 | 中 | 中 | 首次启动输出一次性访问链接；支持配置 basic auth；文档明确本地访问流程；保证 token 不进入远程遥测；不退回无认证方案 |

---

## Next Steps｜后续步骤

1. **审本 PRD 内容**（重点：阶段表 / 决策日志 / 风险 / Contract v1 字段清单）。
2. **关闭 Phase 1 前置问题**：确认 Contract v1 owner、must-have 字段和 conformance test 策略。
3. **关闭 Phase 7 前置问题**：确认 Console BFF 与真实 Core HTTP/gRPC Server 的连接认证方式。
4. **后续路径**：参见 S2V SKILL.md 的“项目识别流程”，按当前项目状态决定接 `/s2v-init`，或用 `/s2v-add` 逐项补增量产物。

> ⚠️ task spec 实施完后留在原地不归档（SDD 单一事实源核心要求）。
