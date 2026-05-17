# language: en
# Maps to:
#   - docs/specs/tasks/task-4.1-search-lab.md
#   - docs/specs/tasks/task-4.2-search-lab.md

Feature: search-lab
  In order to <TBD-by-user>
  As <TBD-by-user>
  I want 端到端检索调试（query/参数/top-k/score/source chunk/citation/retrieval trace/rerank 前后排名/1000 条虚拟滚动）

  # ---
  # Maps to: docs/specs/tasks/task-4.1-search-lab.md

  Scenario: SCEN-4.1.1 — <TBD-by-user，对应 AC1：可输入 query 并发起检索>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.1.2 — <TBD-by-user，对应 AC2：支持 vector/keyword/hybrid 三参数>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.1.3 — <TBD-by-user，对应 AC3：展示 top-k/score/source file/source chunk preview/citation>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.1.4 — <TBD-by-user，对应 AC4：source chunk preview 继承 redaction + preview 开关>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.1.5 — <TBD-by-user，对应 AC5：检索经 console-api+coreadapter，前端不直连 Core>
    Given <TBD>
    When <TBD>
    Then <TBD>

  # ---
  # Maps to: docs/specs/tasks/task-4.2-search-lab.md

  Scenario: SCEN-4.2.1 — <TBD-by-user，对应 AC1：展示 retrieval trace（candidate/rerank/scope/final context）>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.2.2 — <TBD-by-user，对应 AC2：展示 rerank 前后排名>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.2.3 — <TBD-by-user，对应 AC3：1000 条 mock result 虚拟滚动不卡>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.2.4 — <TBD-by-user，对应 AC4：Search Lab BFF 额外开销基准记录>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-4.2.5 — <TBD-by-user，对应 AC5：trace/rerank 数据经 coreadapter Contract v1>
    Given <TBD>
    When <TBD>
    Then <TBD>
