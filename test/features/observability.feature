# language: en
# Maps to:
#   - docs/specs/tasks/task-2.2-observability.md
#   - docs/specs/tasks/task-7.2-observability.md

Feature: observability
  In order to 实时观测 Core 健康（R1/R5 异常流前置）+ 后续跨 5 链路事件聚合 + Agent 答错根因下钻（PRD §User Flow 主流程"1 分钟内下钻 retrieval trace/citation/source chunk"）
  As 本地开发者 / 平台工程师 / 1-5 人小型 AI 应用团队成员（PRD §Users & Context 主要用户）
  I want 跨 5 链路状态/错误日志/指标聚合 + SSE 实时推送 + Core 健康检查 + 从回答下钻 trace/citation/chunk

  # ---
  # Maps to: docs/specs/tasks/task-2.2-observability.md

  Scenario: SCEN-2.2.1 — <TBD-by-user，对应 AC1：SSE 连接可建立并接收 mock event>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.2.2 — <TBD-by-user，对应 AC2：Core health 页展示连接状态/最近成功连接时间/错误原因>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.2.3 — <TBD-by-user，对应 AC3：Core 不可达标记离线 + 重试入口 + 缓存只读可浏览>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.2.4 — <TBD-by-user，对应 AC4：实时通道为 SSE 非 WebSocket>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.2.5 — <TBD-by-user，对应 AC5：健康检查经 coreadapter 探 Core>
    Given <TBD>
    When <TBD>
    Then <TBD>

  # ---
  # Maps to: docs/specs/tasks/task-7.2-observability.md

  Scenario: SCEN-7.2.1 — <TBD-by-user，对应 AC1：聚合 5 链路状态/错误日志/性能指标>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.2.2 — <TBD-by-user，对应 AC2：从回答下钻 retrieval trace/citation/source chunk>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.2.3 — <TBD-by-user，对应 AC3：聚合事件经 SSE 实时推送>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.2.4 — <TBD-by-user，对应 AC4：字段缺失优雅降级 + 标注 Core 未提供>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.2.5 — <TBD-by-user，对应 AC5：遥测/trace 数据经 coreadapter，不绕过>
    Given <TBD>
    When <TBD>
    Then <TBD>
