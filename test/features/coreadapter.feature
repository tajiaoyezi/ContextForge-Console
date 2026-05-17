# language: en
# Maps to:
#   - docs/specs/tasks/task-1.2-coreadapter.md
#   - docs/specs/tasks/task-7.1-coreadapter.md

Feature: coreadapter
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want Core Integration Contract v1 适配层（HTTP/gRPC/CLI/Mock 四 Adapter），作为 Console↔Core 唯一边界

  # ---
  # Maps to: docs/specs/tasks/task-1.2-coreadapter.md

  Scenario: SCEN-1.2.1 — <TBD-by-user，对应 AC1：Contract v1 接口覆盖 must-have 字段>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.2.2 — <TBD-by-user，对应 AC2：Mock Adapter 返回 workspace/search/memory/eval 假数据>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.2.3 — <TBD-by-user，对应 AC3：唯一边界，feature 不绕过>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.2.4 — <TBD-by-user，对应 AC4：可表达 must-have 字段缺失>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.2.5 — <TBD-by-user，对应 AC5：Contract 显式版本标识>
    Given <TBD>
    When <TBD>
    Then <TBD>

  # ---
  # Maps to: docs/specs/tasks/task-7.1-coreadapter.md

  Scenario: SCEN-7.1.1 — <TBD-by-user，对应 AC1：真实 HTTP/gRPC Adapter 实现 Contract v1>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.1.2 — <TBD-by-user，对应 AC2：Mock 与真实 Adapter 均过 conformance>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.1.3 — <TBD-by-user，对应 AC3：破坏性变更走 Contract v2 不强升>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.1.4 — <TBD-by-user，对应 AC4：真实 Core 连接认证方式已确认实现>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-7.1.5 — <TBD-by-user，对应 AC5：不直读 Core 内部存储/未版本化 schema>
    Given <TBD>
    When <TBD>
    Then <TBD>
