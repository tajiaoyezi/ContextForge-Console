# Task `2.1`: `security`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-22（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 由主 agent 与 owner 协商裁决落地）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 2 (`docs/specs/phases/phase-2-platform-baseline.md`)
**Dependencies**: Phase 1（task-1.2 coreadapter / task-1.3 console-api / task-1.4 store）

## 1. Background

D5 决策：安全默认收敛（secure-by-default）。Console 可视化读取 source chunk/memory/log，默认开放即数据泄露面（R3）。反指标明确"安全默认收敛不得为易用性默认关闭"。本 task 落地 `internal/security` 横切层，是 Phase 3-6 所有 feature 的安全前提。

## 2. Goal

`console-api/internal/security` 默认收敛全开：默认绑定 `127.0.0.1`、启动生成 local access token（首次启动输出一次性访问链接）、CORS 默认收敛、read-only mode 可配置、source/memory/log preview 开关可配置、workspace allowlist、破坏性操作二次确认框架。

## 3. Scope

### In Scope

- `console-api/internal/security/` 新建包，含 7 个职责模块（同包，不同文件）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | bind | `bind.go` | 启动时绑定 `127.0.0.1`；非 localhost 地址需显式 `CONSOLE_API_ADDR` env 覆盖 + stderr 警告日志 |
  | token | `token.go` | 首启生成 32-byte random base64 token + stdout 一次性访问链接（`http://<bind>/?token=<token>`），写入 `TokenPath`；后续启动从 `TokenPath` 读已有 token |
  | auth | `auth_middleware.go` | Bearer token Gin middleware；白名单 `/healthz` `/openapi.json`；失败 401；首启 query `?token=...` 命中后 set cookie + 重定向去掉 query；比较用 `subtle.ConstantTimeCompare` 防 timing attack |
  | cors | `cors.go` | 默认 deny 跨源（不写 `Access-Control-Allow-Origin`）；env 可配 origin 白名单；命中白名单时回写白名单 origin（非通配） |
  | readonly | `readonly.go` | `CONSOLE_API_READONLY=true` 时拦 POST/PUT/PATCH/DELETE → 403 |
  | preview | `preview_toggle.go` | `CONSOLE_API_PREVIEW=false`（默认）时所有 response 序列化前清空 `chunk_text_preview` / `content_preview` / 类似敏感正文字段；redaction 失败 fail-closed（拒绝返回数据而非降级返原文） |
  | allowlist + confirm | `allowlist.go` + `confirm.go` | workspace root path 白名单 helper + 破坏性操作二次确认 middleware（`X-Confirm: yes` header **和** `?confirm=true` query 双因子，缺一返 412） |

- 装配点修改 `console-api/internal/httpapi/router.go` 的 `NewRouter()`：新增 `secCfg *security.Config` 与 `token string` 参数，按 CORS → Auth → Readonly 顺序挂中间件；`/healthz` `/openapi.json` 不走 token；`/api/v1/*` 走完整安全链。`main.go` 同步注入新参数。

- 配置：env 为主（`CONSOLE_API_*`），token 持久化到文件 `$XDG_CONFIG_HOME/contextforge-console/token` fallback `~/.contextforge-console/token`（0600 权限）。

- Go 单测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC6。

### Out Of Scope

- 团队多用户 / RBAC / 审计日志 / SSO / workspace 权限分级（PRD v1.0 限定单用户本地——v1.x 增量）
- Basic Auth 实装（v1.0 仅留 `BasicAuthUser/Pass` Config 字段位，不挂 middleware；实装推 v1.1，避免 task-2.1 scope 膨胀；PRD"可选配置项"承诺由字段位兑现）
- 具体 feature 的破坏性操作业务调用点（删 memory / 取消 jobs / 改 workspace 配置）——由 task-3.x / 5.x 在各自 handler 处接 `ConfirmMiddleware`
- mTLS / API key 等 Core 连接侧认证——见 task-7.x（PRD 开放问题"Core 连接认证方式"）
- 网络层 firewall / TLS 终端配置——由部署层（docker compose / 反向代理）负责，非应用层
- 短 TTL confirm token 状态机（v1.x 多用户场景方案，v1.0 单用户 + localhost bind 无 CSRF 威胁面，双因子 header+query 已足够防误操作）

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户）：首启从 stdout 拿一次性访问链接（含 `?token=...` query），点击后浏览器 set cookie 自动带；之后日常 API 调用走 Bearer header；非浏览器客户端（curl / SDK）一开始就用 Bearer。
- **运维 / 健康探针**：`GET /healthz` 不经 token 校验，作存活/就绪探针（与 task-1.3 §4 衔接，AC2 token middleware 白名单兜底）。
- **后续 feature 模块**（jobs / memory / search / eval）：经 `internal/security` middleware 链获得 token 校验、readonly 拦截、CORS 收敛、preview 过滤、workspace allowlist 校验、破坏性操作二次确认能力，禁止绕过（D1 / D5 反指标）。

## 5. Behavior Contract

未带 token 请求被拒（401）/ 带 token 放行；非 `127.0.0.1` 绑定默认不开启；CORS 收敛策略；readonly 模式拦写操作；preview 关闭时不返回敏感正文；破坏性操作需二次确认令牌。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Constraints（安全 / 最小认证形态 / 指标采集与遥测）+ §Decisions Log D5 + §Success Metrics 反指标
- `docs/decisions/adr-005-secure-by-default.md`（D5 安全）
- `docs/specs/tasks/task-1.3-console-api.md`（上游：BFF 骨架，安全中间件挂载点 `NewRouter()`）
- 对应 BDD：`test/features/security.feature`

### 5.2 Imports

- **Go 标准库**：`context`、`crypto/rand`、`crypto/subtle`（恒等时间比较防 timing attack）、`encoding/base64`、`encoding/json`、`net/http`、`os`、`path/filepath`、`time`
- **已有第三方**（task-1.3 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin`
- **Console 内部**：本包子模块；`internal/coreadapter/contractv1`（仅在 preview filter 时按字段名清空，非依赖业务逻辑）
- **不引入**：
  - `jwt-go` 等 JWT 库（opaque token + 文件持久化，stateless 校验 v1.0 不需要）
  - `gin-contrib/cors`（自写 30 行更可控，secure-by-default 要求精确控制默认值）
  - `gin-contrib/basicauth`（v1.0 不实装 Basic Auth）

> 本 task 无新第三方依赖；如实施时发现需新增 → 写 `NEEDS-DEP-task-2.1.md` 走 R7。

### 5.3 函数签名

**包内核心类型 + 8 个函数**（精确签名由实施 agent 在 RED 阶段按本骨架落地）。

> **§3 7 模块 vs §5.3 8 函数 对应关系**（reviewer PR #17 FIX-3 明示）：bind 模块由 `main.go` 直接消费 `cfg.BindAddr` 调 `http.Server.ListenAndServe`，**无独立 middleware/函数签名**；其余 6 模块对应 7 函数 + 1 个 `LoadConfig`：token → `EnsureToken`；auth → `AuthMiddleware`；cors → `CORSMiddleware`；readonly → `ReadonlyMiddleware`；preview → `MaybeRedactPreview`；allowlist + confirm 合并对应 `WorkspaceAllowed` + `ConfirmMiddleware`；外加 `LoadConfig` 统一加载 Config（非独立模块）。共 8 函数。

```go
package security

// Config 安全配置 — 由 LoadConfig() 从 env 加载
type Config struct {
    BindAddr           string   // 默认 "127.0.0.1:8080"；env CONSOLE_API_ADDR
    TokenPath          string   // 默认 $XDG_CONFIG_HOME/contextforge-console/token fallback ~/.contextforge-console/token
    Readonly           bool     // 默认 false；env CONSOLE_API_READONLY=true
    PreviewEnabled     bool     // 默认 false（preview 默认关）；env CONSOLE_API_PREVIEW=true
    CORSOrigins        []string // 默认 []（CORS deny all）；env CONSOLE_API_CORS_ORIGINS（`:` 分隔多值）
    WorkspaceAllowlist []string // workspace root path 白名单；env CONSOLE_API_WORKSPACE_ALLOWLIST（`:` 分隔，Windows 注意 path 含冒号场景）
    BasicAuthUser      string   // v1.0 留接口位不实装；空则不启用
    BasicAuthPass      string   // 同上
}

// LoadConfig 从 env 加载安全配置（带 secure-by-default 默认值）
func LoadConfig() (*Config, error)

// EnsureToken 启动时确保 local token 存在：
//   - 首次启动：生成 32-byte random base64 token，写入 TokenPath（0600 权限），stdout 输出一次性访问链接，firstRun=true
//   - 后续启动：从 TokenPath 读已有 token，firstRun=false
func EnsureToken(cfg *Config) (token string, firstRun bool, err error)

// AuthMiddleware Bearer token 校验 Gin middleware
//   - 白名单（/healthz, /openapi.json）跳过校验
//   - Authorization: Bearer <token> 主路径
//   - ?token=<token> query 仅"首次访问"用：命中后 set cookie + 302 重定向到去 query 的 URL
//   - 比较用 subtle.ConstantTimeCompare 防 timing attack
//   - 失败返回 401 {"error":"unauthorized"}
func AuthMiddleware(cfg *Config, token string) gin.HandlerFunc

// CORSMiddleware CORS 收敛
//   - cfg.CORSOrigins 空时 deny all（不写 Access-Control-Allow-Origin）
//   - 请求 origin 命中白名单时回写该 origin（非通配 *）
func CORSMiddleware(cfg *Config) gin.HandlerFunc

// ReadonlyMiddleware readonly 模式
//   - cfg.Readonly=true 时拦 POST/PUT/PATCH/DELETE → 403 {"error":"readonly mode"}
func ReadonlyMiddleware(cfg *Config) gin.HandlerFunc

// MaybeRedactPreview 给 handler 用的 helper：cfg.PreviewEnabled=false 时清空 preview 字段
//   - 调用方在序列化 response 前调用
//   - 适用：SearchResult.chunk_text_preview / MemoryItem.content_preview / SourceChunk.chunk_text_preview / 类似敏感正文
//   - 实现：返回 modified shallow copy（非 mutate 原对象，便于 caller 复用）
//   - redaction 失败 fail-closed：返 nil + error（caller 拒绝返回数据，不降级返原文）
func MaybeRedactPreview(cfg *Config, resp any) (any, error)

// WorkspaceAllowed 校验 workspace root path 是否在白名单
//   - cfg.WorkspaceAllowlist 空时 allow all（不在 secure-by-default 范围内强收敛，符合 PRD「单用户本地默认信任本机文件系统」）
//   - 非空时严格白名单匹配（path/filepath.Clean 规范化后 prefix match）
func WorkspaceAllowed(cfg *Config, rootPath string) bool

// ConfirmMiddleware 破坏性操作二次确认（双因子）
//   - 要求 X-Confirm: yes header **和** ?confirm=true query 同时存在
//   - 缺一返 412 Precondition Required {"error":"confirmation required"}
//   - 仅挂在指定路由（删 memory / 取消 job / 改 workspace 配置等，由 caller 在路由分组挂）
func ConfirmMiddleware(cfg *Config) gin.HandlerFunc
```

**装配点改动**（修改 task-1.3 已实现的 `internal/httpapi/router.go`）：

```go
// 改前（task-1.3）:
//   func NewRouter(adapter coreadapter.CoreAdapter) *gin.Engine

// 改后（task-2.1）:
func NewRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, token string) *gin.Engine {
    r := gin.New()
    r.Use(security.CORSMiddleware(secCfg))

    // 不需 token 的公开端点
    r.GET("/healthz", healthzHandler)
    r.GET("/openapi.json", openapiHandler)

    // /api/v1/* 走完整安全链
    api := r.Group("/api/v1")
    api.Use(security.AuthMiddleware(secCfg, token))
    api.Use(security.ReadonlyMiddleware(secCfg))
    // 后续 feature route 挂这里...

    return r
}
```

`cmd/console-api/main.go` 同步：先 `LoadConfig()` → `EnsureToken()` → `NewRouter(adapter, cfg, token)`。

> **R5 边界注**：本节修改 task-1.3 的 `NewRouter` 函数签名属 Phase 2 在骨架上挂载（task-1.3 §10 下游 task 影响明确"Phase 2 task-2.1 在本 BFF 骨架上挂载"），非 task-1.3 业务字段变更，合规。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Constraints 安全 / Phase 2 验收): Console API 默认绑定 `127.0.0.1`（非 localhost 绑定须显式配置才生效）
- [ ] **AC2** (PRD §Constraints 最小认证形态 / Phase 2 验收): 启动时生成 local access token；首次启动在终端输出一次性访问链接或 token；未带有效 token 的请求被拒（basic auth 作可选配置项；不退回无认证方案）
- [ ] **AC3** (PRD §Constraints 安全 / Phase 2 验收): CORS 默认收敛；read-only mode 可配置（开启时拦截写/破坏性操作）
- [ ] **AC4** (PRD §Constraints 安全 / §User Flow 边界场景): source/memory/log preview 开关可配置，关闭时不返回敏感正文（继承 Core redaction，redaction 失败 fail-closed）
- [ ] **AC5** (PRD §Constraints 安全): workspace allowlist 生效；删除 memory / 取消任务 / 改配置等破坏性操作需二次确认
- [ ] **AC6** (PRD §Constraints 指标采集与遥测 / 反指标): 不默认外发遥测；token 不进入任何远程遥测

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-2.1.1 | TEST-2.1.1 | - | unit-test | Done |
| AC2 | SCEN-2.1.2 | TEST-2.1.2 | - | unit-test | Done |
| AC3 | SCEN-2.1.3 | TEST-2.1.3 | - | unit-test | Done |
| AC4 | SCEN-2.1.4 | TEST-2.1.4 | - | unit-test | Done |
| AC5 | SCEN-2.1.5 | TEST-2.1.5 | - | unit-test | Done |
| AC6 | SCEN-2.1.6 | TEST-2.1.6 | - | unit-test | Done |

## 8. Risks

- **R3**（敏感数据泄露面，中·高）：本 task 是 R3 主要缓解载体——redaction fail-closed、preview 默认可关、readonly、localhost bind、不外发遥测须作为验收 checklist。
- **R8**（最小认证/local token UX 过重，中·中）：首次启动一次性访问链接 + cookie set + redirect；后续 Bearer header；basic auth 留接口位（v1.x）；token 不进遥测。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - console-api/internal/security/bind.go（新增 — Config struct + LoadConfig + isLocalhostBind / env getenv 助手）
  - console-api/internal/security/token.go（新增 — EnsureToken + resolveTokenPath + generateAndPersist：crypto/rand 32 byte + base64.RawURLEncoding + 0600 + stdout 一次性链接）
  - console-api/internal/security/auth_middleware.go（新增 — Bearer / ?token=query+302+cookie / cookie 三路径 + subtle.ConstantTimeCompare + 白名单 /healthz /openapi.json）
  - console-api/internal/security/cors.go（新增 — 自写 deny-all 默认 + 命中白名单回写该 origin，非 *）
  - console-api/internal/security/readonly.go（新增 — Readonly=true 拦 POST/PUT/PATCH/DELETE → 403）
  - console-api/internal/security/preview_toggle.go（新增 — type switch SearchResult/SourceChunk/MemoryItem 及指针/切片，清空 ChunkTextPreview/ContentPreview 返 shallow copy；未知类型 fail-closed）
  - console-api/internal/security/allowlist.go（新增 — filepath.Clean 规范化 + 完全相等或 prefix+sep 边界对齐）
  - console-api/internal/security/confirm.go（新增 — X-Confirm: yes header AND ?confirm=true query 双因子 412）
  - console-api/internal/security/bind_test.go（新增 — TEST-2.1.1 3 子 + 共享 captureStderr/captureStdout/clearSecurityEnv helper）
  - console-api/internal/security/token_test.go（新增 — TEST-2.1.2 EnsureToken 2 子 + AuthMiddleware 7 子）
  - console-api/internal/security/cors_test.go（新增 — TEST-2.1.3 CORS 3 子 + Readonly 3 子）
  - console-api/internal/security/preview_toggle_test.go（新增 — TEST-2.1.4 8 子）
  - console-api/internal/security/allowlist_test.go（新增 — TEST-2.1.5 WorkspaceAllowed 5 子 + ConfirmMiddleware 4 子）
  - console-api/internal/security/telemetry_test.go（新增 — TEST-2.1.6 3 子：静态扫描 + log capture + 401 不回显 token）
  - console-api/internal/httpapi/router.go（修改 — NewRouter 签名扩展 (adapter, secCfg, token)；gin.Recovery + CORSMiddleware 全局；/healthz /openapi.json 公开；api := r.Group("/api/v1") + Auth + Readonly；R5 边界注合规）
  - console-api/internal/httpapi/router_test.go（修改 — 加 newTestRouter + authedGET helper；5 个 TEST-1.3.* 调用迁到 helper，/api/v1/* 路径加 Bearer）
  - console-api/cmd/console-api/main.go（修改 — 启动序 LoadConfig → EnsureToken → NewRouter → http.Server.ListenAndServe；保留 "listening on %s" log.Printf 供 phase-2 §6 smoke）
  - docs/specs/tasks/task-2.1-security.md（流程字段 — 顶部 Status Ready→Done / §7 6 行 Not Started→Done / §10 6 项回填）
- **commit 列表**：
  - `3e4903c` test(security): 加 TEST-2.1.1~2.1.6 RED 覆盖 AC1-AC6 + §5.3 8 函数签名骨架
  - `3a0e0b4` feat(security): 实现 §5.3 8 函数 + 7 模块 覆盖 AC1-AC6 全绿
  - `dc2d1a7` refactor(httpapi): NewRouter 接入 security 中间件链 + main.go 装配 LoadConfig/EnsureToken/启动日志
  - （随后）docs(spec): 回填 task-2.1 §10 Completion Notes + Status → Done — 自引用提交，hash 由 PR review 时核 git log
- **§9 Verification 结果**：
  - install: ✅（`bash tools/s2v-install.sh` → console-api `go mod download` + console-web `pnpm install` 均 up-to-date 返 rc=0；无新依赖触发 R7）
  - typecheck: ✅（`bash tools/s2v-typecheck.sh` → `go vet ./...` 零问题；`tsc --noEmit` 零问题）
  - unit-test: 19 passed / 0 failed（`bash tools/s2v-unit-test.sh`：console-api 6 包全 ok — coreadapter 5 函数 / httpapi TestRouter 5 子 / **security 9 函数 38 子覆盖 AC1-AC6** / store 3 包 3 函数；console-web `vitest run` 4 files 7 tests 全绿；tooling self-test 10/0；task-1.x 历史 ok 包均无回归 cached）
- **剩余风险 / 未做项**：
  - BasicAuth 未实装（§3 Out-of-Scope）：仅留 `BasicAuthUser/Pass` Config 字段位，未挂 middleware，v1.1 实装；本 task 已在 LoadConfig 加 env 读取与 Config 字段，v1.1 增量加 middleware 即可
  - MaybeRedactPreview 未在任何 handler 调用：task-1.3 `/api/v1/health/core` handler 返 `CoreHealth` 无 preview 字段；preview redaction 由 task-4.1 search-lab 在 SearchResult / task-5.1 memory 在 MemoryItem / task-3.x 在 SourceChunk handler 挂（每个 handler 序列化前调 MaybeRedactPreview + 失败返 500 拒返数据）
  - ConfirmMiddleware 未在任何业务路由挂载：本 task 仅交付 middleware，task-3.1 jobs 取消 / task-3.2 workspace 改配置 / task-5.1 memory 删除时在对应路由挂
  - 静态扫描 TEST-2.1.6 基于 ban-list 字面（telemetry/analytics/sentry/datadog/segment/mixpanel/amplitude）+ outbound HTTP 调用模式（http.Get/Post/PostForm/DefaultClient.Do/NewRequest），非穷举；未来引入实际遥测 SDK 时需补 ban 规则
  - Windows token 文件 0600 权限不严格校验（NTFS ACL 与 unix mode 语义不同，Go os.WriteFile 在 Windows 上 mode bit 受文件系统映射）；unix 平台严格校验；可接受范围内（v1.0 本地单用户 + Windows 默认用户独占权限）
  - 团队多用户 / RBAC / 审计日志 / SSO / 短 TTL confirm token 状态机 / mTLS Core 认证（§3 Out-of-Scope）— v1.x 增量
  - 跨平台 env separator 局限：CORS_ORIGINS / WORKSPACE_ALLOWLIST 用 `:` 分隔，Windows 用户传含 `:` 的绝对路径会被误切分；v1.x 可换换行/分号 separator（spec §5.3 注已点明）
- **下游 task 影响**：
  - task-2.2 observability（同 phase 后置 task）：在本 task 改造的 `NewRouter(adapter, secCfg, token)` 基础上**继续扩签**加 `hub` + `probe` 参数（task-2.2 §5.3）；SSE `/api/v1/events` + `/api/v1/health/core` 端点挂在 `/api/v1` group 继承 Auth + Readonly（curl 时需带 Bearer，phase-2 §6 smoke 已按此模式写命令）
  - Phase 3-6 各 feature 业务端点：所有 `/api/v1/*` 路由自动继承 Auth + Readonly；破坏性操作（删 memory task-5.1 / 取消 job task-3.1 / 改 workspace 配置 task-3.2）加挂 `ConfirmMiddleware`；返 SearchResult (task-4.1) / MemoryItem (task-5.1) / SourceChunk (task-3.x preview / task-4.1 trace 下钻) handler 调 `MaybeRedactPreview`
  - Phase 7 task-7.1 真实 CoreAdapter：本 task 安全收敛不变；Core 连接侧认证（mTLS / API key）由 task-7.1 / Core 配置项决定（PRD §Open Questions）
