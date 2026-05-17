# language: en
# Maps to:
#   - docs/specs/tasks/task-7.3-integration.md

Feature: integration
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want 真实 Core 全链路 + 异常/边界 + docker compose 一键起 + 性能基准 + 主流程 <3min 验收（全项目集成兜底）

  # ---
  # Maps to: docs/specs/tasks/task-7.3-integration.md

  Scenario: SCEN-7.3.1 — <TBD-by-user，对应 AC1：docker compose up -d 一键起 + 健康检查通过>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.3.2 — <TBD-by-user，对应 AC2：Core 不可达/任务失败/检索空结果三类异常流可演示>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.3.3 — <TBD-by-user，对应 AC3：redaction & preview 关闭策略可演示，不泄露>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.3.4 — <TBD-by-user，对应 AC4：1000 条虚拟滚动 + 10k 日志增量加载通过基准>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.3.5 — <TBD-by-user，对应 AC5：Search Lab BFF 额外开销 P95 < 300ms>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.3.6 — <TBD-by-user，对应 AC6：主流程单 query 召回排查演示中 < 3min>
    Given <TBD>
    When <TBD>
    Then <TBD>
