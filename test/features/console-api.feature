# language: en
# Maps to:
#   - docs/specs/tasks/task-1.3-console-api.md

Feature: console-api
  In order to 让 console-web 与后续 feature 模块经统一 BFF 编排访问 Core（不直连），并暴露健康探针与 OpenAPI 契约
  As console-web 前端 / 后续 feature 模块 / 运维健康探针
  I want Gin BFF（认证/配置/任务编排/状态聚合/日志流转/OpenAPI 暴露）骨架，经 coreadapter 调 Core

  # ---
  # Maps to: docs/specs/tasks/task-1.3-console-api.md

  Scenario: SCEN-1.3.1 — /healthz 可访问并返回健康状态（AC1）
    Given 经 NewRouter 装配的 console-api gin engine（注入 MockAdapter）
    When 客户端 GET /healthz
    Then 响应 200 且 JSON body 含 "status":"ok"

  Scenario: SCEN-1.3.2 — OpenAPI 文档可生成并经端点暴露（AC2，D4 REST+OpenAPI）
    Given 经 NewRouter 装配的 console-api gin engine
    When 客户端 GET /openapi.json
    Then 响应 200 application/json，body 为合法 OpenAPI 3.0 文档（openapi 字段以 "3.0" 开头、info.title 非空、paths 含 /healthz）

  Scenario: SCEN-1.3.3 — 经 coreadapter(Mock) 最小只读路径证明空链路连通（AC3，D1）
    Given 经 NewRouter 注入 MockAdapter 装配的 console-api gin engine
    When 客户端 GET /api/v1/health/core
    Then 响应 200 且 body 反映 Mock CoreHealth（status "healthy"、contract_version "v1"），证明 console-web → console-api → coreadapter → (Mock) Core 空链路连通

  Scenario: SCEN-1.3.4 — 后端为 Go+Gin 且 go.mod 位于 console-api/（AC4，D2）
    Given task-1.3 源码
    When 调用 NewRouter(adapter)
    Then 返回非 nil *gin.Engine，且其已注册路由含 /healthz、/openapi.json、/api/v1/health/core（证明框架为 Gin；go.mod 位于 console-api/ 由模块构建本身保证）

  Scenario: SCEN-1.3.5 — BFF 仅编排不重处理、所有 Core 调用经 adapter（AC5，D1 反指标）
    Given 注入一个记录调用的 CoreAdapter 探针 spy 到 NewRouter
    When 客户端 GET /api/v1/health/core
    Then handler 恰好经 adapter.Health(ctx) 取数（spy 记录到 1 次 Health 调用）、不在 BFF 内重实现 Core 逻辑、不绕过 adapter 直连 Core
