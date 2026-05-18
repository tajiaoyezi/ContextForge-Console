# NEEDS-DEP — task-1.3 `console-api`

> 状态：**待主 agent R7 处置**。task agent 不自改 `console-api/go.mod` / `go.sum`（AGENTS R7）。
> 主 agent 走 `chore/dep-console-api` 分支 `go get` 加入依赖、§4-light gate、merge → 通知本分支 rebase 后继续 RED。

## 触发 task

task-1.3 `console-api`（Gin BFF 骨架）。spec §5.2 Imports 明确 gin + OpenAPI 生成库为新增第三方依赖，须经 R7。

## 需新增依赖（加入 `console-api/go.mod`，模块路径 `github.com/tajiaoyezi/ContextForge-Console/console-api`，go 1.26.3）

| 包 | 版本策略 | 用途 | 是否 spec 强制 |
|---|---|---|---|
| `github.com/gin-gonic/gin` | 最新稳定 `v1.10.x`（`go get github.com/gin-gonic/gin@latest`，pin go.sum）| D2 后端栈强制（ADR-002）：HTTP 路由 / engine 装配 / handler 上下文。spec §5.2 显式列出 | ✅ 是（ADR-002 D2 / spec §5.2）|
| `github.com/getkin/kin-openapi` | 最新稳定 `v0.x`（`go get github.com/getkin/kin-openapi@latest`，pin go.sum）| AC2：程序化构建 OpenAPI **3.0** 文档对象，序列化经 `/openapi.json` 暴露（D4 REST+OpenAPI 契约）| ✅ 是（spec §5.2「OpenAPI 生成库」位，实施方选型）|

## OpenAPI 库选型说明（spec §5.2 授权实施方选；dispatch 要求记录选型）

**选定 `getkin/kin-openapi`**，理由：

1. **OpenAPI 3.0**：D4/AC2 要求 OpenAPI 契约；`swaggo/swag` 仅产出 Swagger **2.0**（旧规范），kin-openapi 原生 OpenAPI 3.0。
2. **纯 Go、无 codegen 步骤**：程序化构建 `openapi3.T` 并 `json.Marshal`，**不引入 `swag` CLI / 注解扫描 / 额外构建腿**——贴合本项目 s2v 聚合脚本 CI 模型（`tools/s2v-*.sh` 无 codegen 钩子；引入 swag 需改 task-1.1 交付物，正是 PR #3 在踩的跨 task 坑）。
3. **Go 生态事实标准**：`oapi-codegen` 等主流工具均以 kin-openapi 为 OpenAPI 3 模型层，维护活跃、传递依赖少（gorilla/mux 无关、无 C 依赖）。
4. **ADR-005 secure-by-default**：相比 swaggo 全家桶（`swag`+`gin-swagger`+`files` 三包 + 内嵌 swagger-ui 静态资源），kin-openapi 单包、不内嵌前端资源、postinstall 面更小。

**已考虑替代**：
- `swaggo/swag`(+`gin-swagger`+`files`)：拒绝——Swagger 2.0、需 codegen CLI + 注解、三包 + 内嵌 UI 资源放大供应链面、须改 task-1.1 聚合脚本加 codegen 腿（跨 task）。
- 手写 OpenAPI doc（零第三方）：拒绝——spec §5.2 明列「OpenAPI 生成库」为 import（§5 Behavior Contract 业务契约字段，impl agent 不得擅自重解释为手写；若确需偏离应走 SPEC-DRIFT 而非静默）。kin-openapi 既满足 §5.2 字面（用库）又最小化供应链。
- `go-swagger`：拒绝——重型、spec-first 工作流与本骨架 task 量级不匹配。

## 主 agent R7 处置（AGENTS R7 步 3）

```bash
git checkout -b chore/dep-console-api master
cd console-api
go get github.com/gin-gonic/gin@latest
go get github.com/getkin/kin-openapi@latest
go mod tidy
cd .. && git add console-api/go.mod console-api/go.sum
git commit -m "chore(dep): console-api 加 gin + kin-openapi（R7 / task-1.3 NEEDS-DEP）"
# §4-light：go build ./... + go vet ./... 须绿（dep-only chore 无 task §9）
# Owner 授权后：git checkout master && git merge --no-ff chore/dep-console-api
```

merge 后通知本分支：`git fetch origin && git rebase origin/master`（或无 remote `git rebase master`）→ 续 RED。

> task agent 不自决 / 不自改 lockfile / 不重写历史；等主 agent 指令。
