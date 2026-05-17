# language: en
# Maps to:
#   - docs/specs/tasks/task-3.1-jobs.md

Feature: jobs
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want 索引任务编排状态机（创建/取消/进度跟踪/失败重试 + trigger_source 埋点），经 coreadapter 调 Core

  # ---
  # Maps to: docs/specs/tasks/task-3.1-jobs.md

  Scenario: SCEN-3.1.1 — <TBD-by-user，对应 AC1：触发 index job，状态 queued/running/succeeded/failed/cancelled>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-3.1.2 — <TBD-by-user，对应 AC2：记录 trigger_source 可统计 Console 触发占比>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-3.1.3 — <TBD-by-user，对应 AC3：经 SSE 展示阶段进度 + 失败阶段/文件/Core 错误明细>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-3.1.4 — <TBD-by-user，对应 AC4：支持取消或重试任务>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-3.1.5 — <TBD-by-user，对应 AC5：Core 权威源 + reconcile + 心跳/TTL + 最后同步时间>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-3.1.6 — <TBD-by-user，对应 AC6：经 coreadapter Contract v1（Mock/CLI）不绕过>
    Given <TBD>
    When <TBD>
    Then <TBD>
