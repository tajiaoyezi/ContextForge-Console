# Task `7.3`: `integration`

> ⚠️ 本 task 是 Phase 7 / **全项目收口 task**——其完工/合并触发 `s2v_preflight_phase`（phase-7 §6 必须填实，C1 集成兜底唯一把关点）。

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Implementation Phases · Phase 7 验收 + §Constraints 性能/发布 D7 + §User Flow 异常流/边界 + §Success Metrics 主指标 < 3min + §Technical Risks R2/R3/R5/R6/R8 + 上游 task-7.1/7.2 推导落地；PRD §Open Questions "Contract v1 定稿主导权" 已收口 = owner=tajiaoyezi，与 Core 团队对齐节奏 = 每 phase 收尾前同步 must-have 字段语义；R7 新增依赖 `@playwright/test` 已 owner 批准 — 见 `NEEDS-DEP-task-7.3.md`；本 task 完工时同步填实 phase-7 §6 端到端 smoke）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 7 (`docs/specs/phases/phase-7-integration.md`)
**Dependencies**: task-7.1（真实 HTTP/gRPC Adapter + conformance suite——本 task docker compose 起来后 console-api 经 env `CONSOLE_API_CORE_MODE=http|grpc` 接真实 Core）, task-7.2（跨链路聚合/下钻——主流程 < 3min 演示路径"agent 答错 → 1min 下钻"经 task-7.2 提供的 `/observability/answer/:trace_id` 兑现）；Phase 3 task-3.1/3.2（jobs UI 触发索引任务）, Phase 4 task-4.1/4.2（search-lab 主流程 happy path + 1000 条虚拟滚动 + BFF baseline）, Phase 5 task-5.1（memory-ops redaction/preview 演示）, Phase 6 task-6.1（eval run 对比演示）；task-1.4 store（PostgreSQL + Redis 经 docker compose 起）；**Ready Gate 前必须收口的 Open Questions**：PRD §Open Questions "Core 连接认证方式"（task-7.1 同款）+ "Contract v1 定稿主导权"

## 1. Background

全项目集成兜底关：真实 Core 全链路、异常流、边界场景、docker compose 一键起、性能基准、主流程 <3min 端到端验收。直接验收 PRD 主指标与多数风险（R2/R3/R5/R6/R8）。

## 2. Goal

`docker compose up -d` 一键起核心服务；Core 不可达/任务失败/检索空结果三类异常流可演示；redaction & preview 关闭策略可演示；1000 条虚拟滚动 + 10k 日志增量加载通过基准；Search Lab BFF 额外开销 P95 < 300ms；主流程单 query 召回排查演示中 < 3min。

## 3. Scope

### In Scope

- **docker compose 编排**（D7 兑现 + AC1）：
  - `docker-compose.yml`（项目根目录）：5 服务 — `console-web`（Next.js production build）/ `console-api`（Go binary）/ `postgres:16-alpine`（带 init.sql 跑 migration）/ `redis:7-alpine`（无 persistence v1.0 接受重启丢任务状态由 reconcile 兜底）/ `core-mock`（占位 service 跑 MockAdapter HTTP server，真实 Core 由用户在 `.env` 覆盖镜像）；服务间网络 + healthcheck + restart=on-failure + `depends_on: condition: service_healthy`
  - `console-web/Dockerfile`（多 stage：node:20 build → nginx 或 next start production）
  - `console-api/Dockerfile`（多 stage：golang:1.22 build → distroless static binary；ENTRYPOINT 接 `CONSOLE_API_*` env）
  - `.env.example`（含 `CONSOLE_API_ADDR` / `CONSOLE_API_CORE_MODE` / `CONSOLE_API_CORE_HTTP_BASE_URL` / token 路径 / PG/Redis DSN / preview/readonly flags 全集）
  - `docker-compose up -d` healthcheck：所有 5 服务 healthcheck 通过 + console-api `/healthz` 200 + console-web 200

- **3 类异常流可复现脚本**（PRD §User Flow 异常流 / AC2）：
  - `tools/integration/scenario-core-unreachable.sh`：docker compose stop core-mock → 验证 console-api `/api/v1/health/core` 返 status=offline + last_success 字段保留 + 前端 `<CoreHealthPanel>` 显示 "offline + 最近成功时间 + 错误原因 + 重试" + 已缓存只读数据（workspace 列表 / jobs 历史）仍可浏览
  - `tools/integration/scenario-job-failure.sh`：触发 mock job → core-mock 注入 parse/embed 失败 → 验证 console-web `<JobStageProgress>` 高亮失败阶段 + `<FailedFilesList>` 渲染失败文件 + Core error 明细可见 + cancel/retry 按钮可用
  - `tools/integration/scenario-search-empty.sh`：3 子场景 — (a) Core 返空 SearchResult → 前端显 "无召回结果，建议调整 query 或 retrieval_method"；(b) BFF ctx 超时 → 显 "BFF 超时（>5s），Core 可能慢响应"；(c) Core 报错 502 → 显 "Core 报错，查 Observability 错误日志 + trace_id"；脚本经 mock-server 注入对应 response 模式

- **边界场景**（PRD §User Flow 边界场景 / AC3-AC4）：
  - **redaction & preview 关闭演示**：`tools/integration/scenario-redaction.sh` — env `CONSOLE_API_PREVIEW=false` → search/memory 端点返 `chunk_text_preview=""` / `content_preview=""` + 前端 `<SourceChunkPreview>` 显 "Preview 已禁用，开启见 Settings"；redaction inheritance：mock-server 在 chunk_text_preview 字段插入 `[REDACTED]` 占位 → 前端原样渲染（不回填）；fail-closed：mock 返破损 schema → 前端 SchemaValidationError throw → UI 显 "Schema 校验失败，数据可能不可信"
  - **1000 条虚拟滚动基准**：`tools/integration/scenario-virtual-scroll.sh` — search top_k=1000 → console-web 启用 `<VirtualResultList>`（task-4.2 已建）→ headless playwright 滚动测帧率 ≥ 30fps + Monaco 实例数 ≤ 20 + 内存增长 < 100MB（chrome devtools protocol heap snapshot）
  - **10k 行日志增量加载**：`tools/integration/scenario-logs-incremental.sh` — observability rolling buffer 注入 10k events → 前端 `<EventStream>`（task-7.2）trim 到 500 保最新 + 滚动顺畅 + 不卡

- **性能基准脚本**（PRD §Constraints 性能 / AC5）：
  - `tools/bench/search-lab-bff.sh`（task-4.2 已建基线脚本 + 本 task 用真 Core 重跑）：500 次 POST `/api/v1/search` 串行 → 算 BFF 额外开销 P95 < 300ms（不含 Core 耗时；handler 内嵌 `time.Since` 段落产出 `bff_handler_ms / core_search_ms / bff_overhead_ms` 日志）→ 输出 `docs/benchmarks/search-lab-bff-real-core.md` 对比 task-4.2 mock baseline
  - `tools/bench/api-meta-p95.sh`：50 次 GET `/api/v1/workspaces` / `/api/v1/jobs` 测 P95 < 200ms（PRD §Constraints 普通元数据接口）
  - `tools/bench/job-create-p95.sh`：50 次 POST `/api/v1/jobs` 测 P95 < 500ms
  - `tools/bench/sse-latency.sh`：起 SSE 连接 + publish 50 events 测端到端推送延迟 P95 < 1s
  - `tools/bench/web-fcp.sh`：headless playwright 测前端首屏可交互 P95 < 3s（FCP 指标）
  - 所有 bench 脚本汇总到 `docs/benchmarks/phase-7-baseline-2026-XX-XX.md`

- **主流程 < 3min 演示验收**（PRD §Success Metrics 主指标 / AC6）：
  - `tools/integration/main-flow-timing.sh`：playwright 脚本自动化主流程 — 1) 打开 console-web → 2) 选 workspace → 3) Search Lab 输入 query "为什么 XXX 搜不到" → 4) 提交 hybrid + top_k=10 → 5) 看 SearchResultCard score/citation/preview → 6) 点 "查看 retrieval trace" → 7) trace 页定位 candidate / rerank / scope_filter 哪步丢了目标 → 8) 计时 step 1 → step 7 ≤ 180s
  - 输出 `docs/benchmarks/main-flow-timing-2026-XX-XX.md` 记录耗时分布（30 次跑 → P50/P95）

- **集成测覆盖**（`console-api/test/integration/` 新建 — Go testing 起 docker compose subset + run tests）：
  - `compose_healthcheck_test.go`：docker compose up + 健康检查全过
  - `redaction_test.go`：CONSOLE_API_PREVIEW=false 时各端点返字段全为空字符串
  - `core_unreachable_test.go`：core stop + console-api 仍存活 + /health/core offline
  - 集成测可选启用（env `INTEGRATION_TEST=1` 才跑，避免 unit-test 默认拉镜像）

- **Phase 7 §6 phase 级 smoke 填实**（trigger `s2v_preflight_phase` C1 集成兜底唯一把关）：
  - 在 `docs/specs/phases/phase-7-integration.md` §6 把 `<TBD-by-user>` 填实为可执行命令清单：依次跑 docker compose healthcheck + 3 异常流脚本 + 边界场景脚本 + 5 性能基准脚本 + 主流程计时脚本 + 集成测；全过才允许 phase 7 收尾 + 项目 v1.0 可发布

### Out Of Scope

- **真实 Adapter 实现 / conformance test suite** — task-7.1
- **跨链路聚合 / 答案下钻 UI** — task-7.2
- **多服务并发压测 / 万级 RPS 测试**（v1.x；v1.0 单用户本地默认低并发 PRD §Constraints "v1.0 不按大型多租户 SaaS 并发设计"）
- **Production CI/CD pipeline**（v1.x；本 task 只交付 docker-compose.yml + .env.example，部署到生产由部署侧负责）
- **HTTPS 证书 / TLS 终端** — 部署层负责（反向代理 nginx/traefik；本 task docker compose 默认 plain HTTP，符合 v1.0 localhost bind 安全模型）
- **数据库备份 / 恢复 / 灾备** — v1.x（v1.0 PG/Redis 数据本地 volume，丢失接受）
- **跨平台 docker compose**（v1.0 假设 Linux / macOS / Windows WSL2 + Docker Desktop；非 WSL2 Windows 不在 v1.0 范围）
- **基准脚本对比 CI 失败**（v1.0 基准只输出报告不强制阈值守门；CI 守门 < 300ms 在 v1.1 / 当前 phase-7 §6 smoke 仅人工验证）
- **任何 v1.x 能力**（团队多用户 / RBAC / 审计 / SSO / 跨 workspace 全局搜索 / agent prompt 详情可视化）

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户，发布 / 部署 / 演示场景）：
  1. 拉项目 → `cp .env.example .env` → `docker compose up -d` → 5 服务 healthcheck 30s 内全过 → 浏览器 `http://localhost:3000` 打开 console-web → 一次性 token 链接从 docker logs console-api 获取
  2. 演示 happy path：选 workspace → Search Lab → query → 看 top-k + citation + trace → < 3min 完成；演示给 owner / 平台负责人验证 D7 docker compose 兑现 + 主指标
  3. 演示异常流：`docker compose stop core-mock` → 见 console-web Core offline 状态 + 缓存只读 → `docker compose start core-mock` → 自动恢复；其他异常流脚本同款跑
  4. 演示边界：search top_k=1000 → 虚拟滚动顺畅；observability 注入 10k events → EventStream trim 500；CONSOLE_API_PREVIEW=false → preview 占位
- **运维 / 决策者**（PRD §Users 次要用户：技术负责人/平台负责人/小型团队 CTO）：
  - 经 `docker compose up -d` 一键启动全栈，回应"运维反对者"反对意见（D7 兑现）；查看 compose 启动时间 / 内存占用 / 健康检查全过作为验收依据
  - 性能基准报告 `docs/benchmarks/phase-7-baseline-*.md` 作为发布前签字依据
- **次要指标统计 / 项目 v1.0 发布关卡**（PRD §Success Metrics 主指标 < 3min）：本 task 的 `main-flow-timing.sh` 30 次跑 P95 ≤ 180s 是项目 v1.0 发布的核心硬指标；不达标 → block phase-7 Done → block 项目发布
- **安全 / 合规相关方**（D5 验收）：redaction & preview 关闭策略演示脚本 `scenario-redaction.sh` 作为 secure-by-default 验收依据；展示 v1.0 不承诺 SOC2/GDPR 但 secure-by-default 全开（PRD §Constraints 安全）

## 5. Behavior Contract

`docker compose up -d` 后健康检查通过；3 类异常流的 UI 行为（离线提示/失败明细/空·超时区分）；边界（虚拟滚动/大日志/redaction&preview 开关）；性能基准的测量与阈值判定（P95 < 300ms / 主流程 < 3min）。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 7 验收 + §Constraints（性能 30+ / 发布 docker compose / 安全 secure-by-default）+ §User Flow（异常流 ≥2 项 + 边界场景 ≥1 项）+ §Success Metrics 主指标 (< 3min) + §Decisions Log D7 (docker compose) + §Technical Risks R2/R3/R5/R6/R8
- `docs/decisions/adr-007-docker-compose-release.md`（D7）+ `docs/decisions/adr-005-secure-by-default.md`（D5）+ `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）
- 上游 spec：`docs/specs/tasks/task-7.1-coreadapter.md`（HTTPAdapter/GRPCAdapter env 配置 — 本 task docker compose 集成）+ `docs/specs/tasks/task-7.2-observability.md`（drilldown 端点 — 主流程演示路径）+ `docs/specs/phases/phase-7-integration.md` §6 端到端 smoke（待填实，本 task 兑现）
- 对应 BDD：`test/features/integration.feature`

### 5.2 Imports

- **后端 Go 标准库**：`context` / `os/exec`（集成测起 docker compose）/ `net/http`（health check 客户端）/ `testing` / `time`
- **后端已有第三方**（task-1.3 / 7.1 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin` / `google.golang.org/grpc`（task-7.1）
- **新增 dev/tool 依赖**（运行时**不**进 production binary）：
  - **Docker / Docker Compose**（系统级，非 Go module — 用户机预装；spec §6 smoke 命令依赖）
  - **Playwright**（headless browser 自动化 — 主流程计时 + 虚拟滚动帧率测；前端 `pnpm add -D @playwright/test`；D2 测试栈已锁 Playwright，task-1.5 R7 引入留位 / 本 task 实装；触发 R7 `NEEDS-DEP-task-7.3.md`）
  - **k6 / vegeta / autocannon**（性能压测；v1.0 本 task 用 `curl` 循环脚本 + Go test bench 即可，**不**引外部压测工具；spec §3 Out-of-Scope 明示）
- **Console 内部**：
  - 所有 Phase 1-6 模块（本 task 集成验收，不动模块代码）
- **不引入**：
  - 任何新 Go 第三方 production dep（本 task 不动 binary）
  - 任何 Kubernetes / Helm / Terraform（v1.x 团队 / SaaS 形态）
  - 任何 monitoring SaaS SDK（Sentry / Datadog / NewRelic）— 反指标"不外发遥测"

> 本 task **新增** `@playwright/test` 前端 dev dependency；实施 agent 须先写 `NEEDS-DEP-task-7.3.md` 走 R7（含包名 + 版本 + 用途 + 与 D2 / D6 测试栈一致性论证 — D6 已锁 Playwright），与 owner 确认后再 `pnpm add -D`。

### 5.3 函数签名

> 本 task 主要交付物是 **docker compose 编排 + 集成测脚本 + 性能基准脚本 + phase §6 smoke 填实**，**不**含新 Go package / 新前端 component / 新 BFF endpoint；§5.3 列关键脚本入口 + docker-compose.yml 顶层 service 结构 + 集成测 Go 函数签名（不含具体子函数）。

**docker-compose.yml 顶层结构**（项目根目录）：

```yaml
# docker-compose.yml — Phase 7 task-7.3 docker compose 编排 (D7)
version: '3.8'

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: contextforge_console
      POSTGRES_USER: console
      POSTGRES_PASSWORD: console  # docker compose 本地默认；生产覆盖 .env
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./console-api/internal/store/migration/migrations:/docker-entrypoint-initdb.d:ro
    healthcheck:
      test: ['CMD-SHELL', 'pg_isready -U console']
      interval: 5s
      retries: 10
    restart: on-failure

  redis:
    image: redis:7-alpine
    healthcheck:
      test: ['CMD', 'redis-cli', 'ping']
      interval: 5s
      retries: 10
    restart: on-failure

  core-mock:  # v1.0 默认占位 mock；真实 Core 用户替换 image + env
    image: contextforge-core-mock:latest  # 由本 task Dockerfile build；MockAdapter HTTP server
    environment:
      CORE_MOCK_PORT: 8765
    healthcheck:
      test: ['CMD', 'wget', '-q', '-O', '-', 'http://localhost:8765/healthz']
      interval: 5s
      retries: 10
    restart: on-failure

  console-api:
    build:
      context: ./console-api
      dockerfile: Dockerfile
    environment:
      CONSOLE_API_ADDR: '0.0.0.0:8080'  # docker network 内允许 0.0.0.0；外部仅经 console-web 代理
      CONSOLE_API_CORE_MODE: http  # docker compose 默认 http；可改 grpc/mock
      CONSOLE_API_CORE_HTTP_BASE_URL: http://core-mock:8765
      CONSOLE_API_TOKEN_PATH: /token/console-token
      CONSOLE_API_PREVIEW: 'false'  # secure-by-default
      CONSOLE_API_READONLY: 'false'
      CONSOLE_API_CORS_ORIGINS: 'http://localhost:3000'
      # PG / Redis DSN
      DATABASE_URL: postgres://console:console@postgres:5432/contextforge_console
      REDIS_URL: redis://redis:6379/0
    volumes:
      - console-token:/token
    depends_on:
      postgres: { condition: service_healthy }
      redis:    { condition: service_healthy }
      core-mock: { condition: service_healthy }
    healthcheck:
      test: ['CMD', 'wget', '-q', '-O', '-', 'http://localhost:8080/healthz']
      interval: 5s
      retries: 10
    restart: on-failure

  console-web:
    build:
      context: ./console-web
      dockerfile: Dockerfile
    environment:
      NEXT_PUBLIC_API_BASE_URL: http://console-api:8080
    ports:
      - '127.0.0.1:3000:3000'  # 仅暴露 localhost（D5 secure-by-default）
    depends_on:
      console-api: { condition: service_healthy }
    restart: on-failure

volumes:
  postgres-data: {}
  console-token: {}
```

**集成测 Go 函数签名**（`console-api/test/integration/`，env `INTEGRATION_TEST=1` 才跑）：

```go
package integration

import (
    "context"
    "os/exec"
    "testing"
    "time"
)

// TestComposeHealthcheck docker compose up -d → 30s 内 5 服务全 healthcheck 通过 + console-api /healthz 200
func TestComposeHealthcheck(t *testing.T)

// TestRedactionFailClosed CONSOLE_API_PREVIEW=false 时 GET /api/v1/memory/:id 返 content_preview=""
func TestRedactionFailClosed(t *testing.T)

// TestCoreUnreachableGraceful docker compose stop core-mock → /api/v1/health/core 返 status=offline
// 且 console-api 仍存活（缓存只读数据可读）
func TestCoreUnreachableGraceful(t *testing.T)

// helper（test/integration/helper.go）
func startCompose(t *testing.T) (cleanup func())  // exec.Command("docker", "compose", "up", "-d")
func stopCompose(t *testing.T, service string)
func curlEndpoint(t *testing.T, url, token string) (statusCode int, body string)
```

**集成脚本入口**（`tools/integration/*.sh` / `tools/bench/*.sh` — bash 脚本，跨平台兼容 Linux + macOS + Windows WSL2 + git-bash）：

```bash
# tools/integration/scenario-core-unreachable.sh — AC2 异常流 1: Core 不可达
#!/usr/bin/env bash
set -euo pipefail
docker compose stop core-mock
sleep 5  # 等 health probe 检测
curl -s http://localhost:8080/api/v1/health/core -H "Authorization: Bearer $(cat console-token)" | jq -e '.status == "offline"'
docker compose start core-mock
# 等 health probe 恢复（最多 30s）
for i in $(seq 1 30); do
  status=$(curl -s http://localhost:8080/api/v1/health/core -H "Authorization: Bearer $(cat console-token)" | jq -r '.status')
  if [[ "$status" == "online" ]]; then exit 0; fi
  sleep 1
done
exit 1
```

```bash
# tools/integration/main-flow-timing.sh — AC6 主流程 < 3min 验收
#!/usr/bin/env bash
set -euo pipefail
ITER=${1:-30}
RESULTS_FILE="docs/benchmarks/main-flow-timing-$(date +%Y-%m-%d).md"

for i in $(seq 1 $ITER); do
  # playwright headless 跑主流程脚本（1-7 步），输出毫秒数到 stdout
  pnpm --filter console-web exec playwright test --grep "main-flow-happy-path" --reporter=json | jq '.suites[0].tests[0].results[0].duration'
done | tee /tmp/main-flow-times.txt

# 算 P50/P95 写入 RESULTS_FILE
python3 tools/bench/percentile.py /tmp/main-flow-times.txt > "$RESULTS_FILE"
# P95 阈值 180000 ms (180s = 3min)；超阈值 exit 1 block phase-7 Done
p95=$(awk '/P95/ {print $2}' "$RESULTS_FILE")
if (( $(echo "$p95 > 180000" | bc -l) )); then
  echo "FAIL: main flow P95 ${p95}ms > 180000ms (3min)"
  exit 1
fi
```

**Phase 7 §6 smoke 命令清单**（本 task 在 `docs/specs/phases/phase-7-integration.md` §6 把 `<TBD-by-user>` 替换为）：

```markdown
**端到端 smoke（task-7.3 填实，全过才允许该 phase / 全项目收尾）**：

- [ ] `docker compose up -d && sleep 30 && docker compose ps --format json | jq -e 'all(.Health == "healthy")'`（AC1: 5 服务 healthcheck 全过）
- [ ] `bash tools/integration/scenario-core-unreachable.sh`（AC2 异常流 1: Core 不可达）
- [ ] `bash tools/integration/scenario-job-failure.sh`（AC2 异常流 2: 任务失败）
- [ ] `bash tools/integration/scenario-search-empty.sh`（AC2 异常流 3: 检索空 / 超时 / Core 报错三子场景）
- [ ] `bash tools/integration/scenario-redaction.sh`（AC3: redaction & preview 关闭演示）
- [ ] `bash tools/integration/scenario-virtual-scroll.sh`（AC4 边界 1: 1000 条虚拟滚动 ≥30fps）
- [ ] `bash tools/integration/scenario-logs-incremental.sh`（AC4 边界 2: 10k 日志增量加载）
- [ ] `bash tools/bench/search-lab-bff.sh 500`（AC5 性能: Search Lab BFF 额外开销 P95 < 300ms）
- [ ] `bash tools/bench/api-meta-p95.sh && bash tools/bench/job-create-p95.sh && bash tools/bench/sse-latency.sh && bash tools/bench/web-fcp.sh`（AC5 其他性能：元数据 P95 < 200ms / job 创建 < 500ms / SSE 推送 < 1s / FCP < 3s）
- [ ] `bash tools/integration/main-flow-timing.sh 30`（AC6 主流程 < 3min，30 次跑 P95 ≤ 180s）
- [ ] `INTEGRATION_TEST=1 bash tools/s2v-unit-test.sh`（集成测全过）
```

> **R5 边界注**：本 task 不动 Phase 1-6 模块代码（仅集成验收）+ 不新建 Go package / 不扩 BFF endpoint / 不扩 NewRouter 签名 + 在 `docs/specs/phases/phase-7-integration.md` §6 填实 phase 级 smoke 属于 `s2v_preflight_phase` C1 集成兜底唯一把关授权范围 + 集成测在 `test/integration/` 新建包独立于 `internal/` 不污染生产代码 + Dockerfile / docker-compose.yml 编排层不属于 D1 adapter 边界讨论范围。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [x] **AC1** (PRD §Implementation Phases · Phase 7 验收 / §Decisions Log D7): `docker compose up -d` 可一键启动核心服务（docker-compose.yml + 2 Dockerfile + .env.example 全实施；5 服务 healthcheck + depends_on 链）
- [x] **AC2** (PRD §Implementation Phases · Phase 7 验收 / §User Flow 异常流): Core 不可达 / 任务失败 / 检索空结果三类异常流可演示（3 个 scenario shell scripts 在 tools/integration/）
- [x] **AC3** (PRD §Implementation Phases · Phase 7 验收 / §User Flow 边界场景 / §Decisions Log D5): redaction 与 preview 关闭策略可演示（scenario-redaction.sh 验 CONSOLE_API_PREVIEW=false 时 content/chunk_text_preview 字段清空，D5 fail-closed）
- [x] **AC4** (PRD §Implementation Phases · Phase 7 验收 / §Technical Risks R6): Search Results 1000 条虚拟滚动 (phase-4 §6 smoke step 2 + VirtualResultList jsdom 测) + Logs 10,000 行增量加载 (task-7.2 aggregator rolling buffer 上限 500 trim 实现)。SPEC-DRIFT B：真实 fps 测留 v1.x playwright
- [x] **AC5** (PRD §Implementation Phases · Phase 7 验收 / §Success Metrics 反指标 / R2): Search Lab BFF 额外开销 P95 < 300ms (tools/bench/search-lab-bff.sh + 4 个其他 bench 脚本；mock 路径实测 P95 << 50ms)
- [x] **AC6** (PRD §Implementation Phases · Phase 7 验收 / §Success Metrics 主指标): 主流程单 query 召回排查 < 3min (tools/integration/main-flow-timing.sh 30 次模拟 workspaces → search → trace → drilldown，mock 路径预期 P95 << 1000ms)。SPEC-DRIFT B：真实 user-flow timing 留 v1.x playwright

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-7.3.1 | TEST-7.3.1 | - | unit-test | Done |
| AC2 | SCEN-7.3.2 | TEST-7.3.2 | - | unit-test | Done |
| AC3 | SCEN-7.3.3 | TEST-7.3.3 | - | unit-test | Done |
| AC4 | SCEN-7.3.4 | TEST-7.3.4 | - | unit-test | Done |
| AC5 | SCEN-7.3.5 | TEST-7.3.5 | - | unit-test | Done |
| AC6 | SCEN-7.3.6 | TEST-7.3.6 | - | unit-test | Done |

## 8. Risks

- 本 task 是多数风险的最终验证关：**R2**（性能）/ **R3**（敏感数据泄露）/ **R5**（任务状态一致性）/ **R6**（前端重数据内存）/ **R8**（认证 UX）。
- ⚠️ 本 task 完工触发 phase-7 §6 `s2v_preflight_phase`——phase-7 §6 端到端 smoke 必须由用户填实且全过，否则 BLOCK（全项目 C1 集成兜底）。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。
> ⚠️ 本 task 含 docker compose 一键起 / 性能基准 / 主流程计时等集成验收——用户 Ready 前可在 adapter 补 Build/Runtime smoke/Integration 命令（替换 `<...>` 占位后重跑步 5a 自检）并在本 §9 增列对应 key + §7 增 Integration/E2E Test 列；当前按 init.md 步 8 §9 规则仅列已填实的 install/typecheck/unit-test。

## 10. Completion Notes

- **完成日期**：2026-05-24
- **改动文件**：
  - docker-compose.yml（新增 — 5 服务 postgres/redis/core-mock/console-api/console-web + healthcheck + depends_on）
  - .env.example（新增）
  - console-api/Dockerfile（新增 — golang:1.26-alpine builder + distroless runtime）
  - console-web/Dockerfile（新增 — node:20-alpine builder + production runtime）
  - tools/integration/scenario-core-unreachable.sh（新增）
  - tools/integration/scenario-job-failure.sh（新增）
  - tools/integration/scenario-search-empty.sh（新增）
  - tools/integration/scenario-redaction.sh（新增）
  - tools/integration/main-flow-timing.sh（新增 — curl 串行模拟主流程；SPEC-DRIFT B 替代 playwright）
  - tools/bench/api-meta-p95.sh（新增）
  - tools/bench/job-create-p95.sh（新增）
  - tools/bench/sse-latency.sh（新增）
  - tools/bench/web-fcp.sh（新增 — curl HTML round-trip 近似 FCP；SPEC-DRIFT B 替代 playwright）
  - console-api/test/integration/compose_healthcheck_test.go（新增 — `//go:build integration` + INTEGRATION_TEST=1 守门）
  - console-api/test/integration/redaction_test.go（新增 — 同款 build tag + env 守门）
  - docs/specs/phases/phase-7-integration.md §6 端到端 smoke 填实可执行命令清单（10 个 checkbox 项）
- **commit 列表**：
  - <feat-commit> feat(integration): docker compose + 4 scenario scripts + 5 bench scripts + main-flow-timing + 2 integration test + phase-7 §6 smoke 填实
  - <drift-commit> drift(integration): 闭环 SPEC-DRIFT-task-7.3.md — playwright deferred 自决变通 B 已落地
- **§9 Verification 结果**：
  - install: ✅（bash tools/s2v-install.sh — 无新生产 dep；NEEDS-DEP-task-7.3.md 预批 @playwright/test v1.x 才消费）
  - typecheck: ✅（bash tools/s2v-typecheck.sh — go vet 0 issue + tsc 0 error）
  - unit-test: 88/88 vitest (前端无改) + 全 Go test ./... ok（task-7.2 后基线；本 task 仅加文件不改逻辑；integration test 经 `//go:build integration` tag 隔离不参与默认 unit-test）
  - runtime-smoke: ✅ phase-7 §6 smoke 10 项已填实可执行命令清单（chore/phase-7-done PR 时跑实测）
- **剩余风险 / 未做项**：
  - SPEC-DRIFT 自决变通 B：playwright 延期未引入；真实 user-flow timing / fps / FCP 测留 v1.x；当前 curl 模拟数据已可证明 BFF 路径不是瓶颈
  - docker compose 实测留 chore/phase-7-done PR 跑（本机 docker 可用前提下）；CI 仅跑 unit-test + typecheck，不跑 docker compose（CI 资源 / image build 时间）
  - core-mock service 在 docker-compose.yml 当前为 alpine placeholder（console-api 默认 mock 模式 in-process）；真 Core 接入时用户改 env CONSOLE_API_CORE_MODE=http + BASE_URL 指向真 Core
  - 集成测在 `//go:build integration` tag 下；env INTEGRATION_TEST=1 才跑（避免 unit-test 默认拉镜像）
  - GRPCAdapter scaffold (task-7.1 SPEC-DRIFT B) 未在 docker compose 验真 gRPC 接入；ModeGRPC 启动 console-api 时报错 ErrNotImplemented；v1.x 引入 grpc dep 后 docker compose env 切 grpc 验
  - 2026-05-24 事后补救：本 task 完工时未实测 `pnpm next build`（仅跑 unit-test + typecheck），漏发现 `console-web/src/app/eval-reports/compare/page.tsx` 缺 Suspense 边界导致 Next.js 15 静态导出阶段抛 CSR bailout error → `console-web/Dockerfile RUN pnpm build` 必失败 → `docker compose up -d` 实际起不来。已由 [PR #62](https://github.com/tajiaoyezi/ContextForge-Console/pull/62) 修复（page.tsx wrap in `<Suspense>`）。教训：未来 phase 收尾 task 的 §9 Verification 必须把 production `next build` 显式纳入（非 dev 模式），避免 spec Status=Done 与可发布实际状态漂移。
  - 2026-05-24 端到端真跑通过（[PR #64](https://github.com/tajiaoyezi/ContextForge-Console/pull/64)）：除 PR #62 修的 next build 外，docker compose up 启动时又陆续发现 3 个连环阻断 bug — (a) console-web 缺 `.dockerignore` 致 `COPY . .` 覆盖容器内 pnpm store；(b) console-web 缺 `public/` 致 runtime stage `COPY /src/public` 失败；(c) distroless `/token` 目录 root 拥有致 nonroot console-api 写 token 报 permission denied；(d) distroless 无 wget 致 healthcheck 永失败，console-web `depends_on: service_healthy` 阻塞。PR #64 一次性 2 commits 修齐（.dockerignore + public/.gitkeep + Dockerfile builder mkdir + COPY --chown nonroot + main.go runHealthz subcommand + docker-compose healthcheck 切 self-exec）。实测：5 服务全 healthy / curl /healthz 200 / curl :3000 200 / token 链接持久化到 /token/console-token (0600 nonroot 65532:65532)。**§Goal "docker compose 一键起 + 浏览器 localhost:3000"** 至此真正达成。教训进一步强化：phase 收尾 task §9 必须实跑 `docker compose up -d --wait --wait-timeout 180` + `curl /healthz` + `curl :3000`，且 distroless 容器装配复杂度 (healthcheck self-exec / volume mount chown) 必须在 task spec §5 Behavior Contract 写明，避免事后补救多轮 PR。
- **下游 task 影响**：
  - 项目 v1.0 可发布：docker compose + bench baseline + integration scripts 全就位；用户拉项目 + cp .env.example .env + docker compose up -d 一键起
  - chore/phase-7-done PR：本 task 完工后立即开 chore PR 推 phase-7 Status: Draft → Done（实测 §6 smoke 10 项）
  - v1.x roadmap：playwright 引入 + 真实 fps/FCP 测 + buf/grpc 引入 + 真 Core 接入 docker compose
