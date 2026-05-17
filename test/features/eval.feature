# language: en
# Maps to:
#   - docs/specs/tasks/task-6.1-eval.md

Feature: eval
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want eval run 触发 / 持久化（schema_version）/ 默认保留并对比最近 5 次 run（指标 + 用例级 diff）

  # ---
  # Maps to: docs/specs/tasks/task-6.1-eval.md

  Scenario: SCEN-6.1.1 — <TBD-by-user，对应 AC1：可触发 eval run>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-6.1.2 — <TBD-by-user，对应 AC2：持久化 metadata+case result，记录带 schema_version>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-6.1.3 — <TBD-by-user，对应 AC3：展示 recall@k/precision 或 Core Eval 定义指标>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-6.1.4 — <TBD-by-user，对应 AC4：默认保留并对比最近 5 次 run（N 可配置）>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-6.1.5 — <TBD-by-user，对应 AC5：展示用例级 diff 和失败 query>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-6.1.6 — <TBD-by-user，对应 AC6：eval 经 coreadapter Contract v1 不绕过>
    Given <TBD>
    When <TBD>
    Then <TBD>
