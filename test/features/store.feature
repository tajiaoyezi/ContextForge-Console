# language: en
# Maps to:
#   - docs/specs/tasks/task-1.4-store.md

Feature: store
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want PostgreSQL（Console 元数据 + migration）+ Redis（任务状态/日志流/轻量队列），领域数据带 schema_version

  # ---
  # Maps to: docs/specs/tasks/task-1.4-store.md

  Scenario: SCEN-1.4.1 — <TBD-by-user，对应 AC1：Postgres migration 可执行（up/down）>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.4.2 — <TBD-by-user，对应 AC2：Redis 连接可用>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.4.3 — <TBD-by-user，对应 AC3：领域持久化记录带 schema_version>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.4.4 — <TBD-by-user，对应 AC4：元数据用 PG，Redis 用于任务态/流>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-1.4.5 — <TBD-by-user，对应 AC5：store 不读写 Core 内部存储>
    Given <TBD>
    When <TBD>
    Then <TBD>
