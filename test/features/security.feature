# language: en
# Maps to:
#   - docs/specs/tasks/task-2.1-security.md

Feature: security
  In order to 防止 Console 可视化敏感数据（source chunk / memory / log）时构成数据泄露面（R3 缓解 + D5 secure-by-default 反指标"安全默认收敛不得为易用性默认关闭"）
  As 本地开发者 / 平台工程师 / 1-5 人小型 AI 应用团队成员（PRD §Users & Context 主要用户，v1.0 单用户本地模式）
  I want 安全默认收敛（localhost bind / local token / redaction 继承 / readonly / CORS 收敛 / workspace allowlist / 破坏性操作二次确认）

  # ---
  # Maps to: docs/specs/tasks/task-2.1-security.md

  Scenario: SCEN-2.1.1 — <TBD-by-user，对应 AC1：默认绑定 127.0.0.1>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.1.2 — <TBD-by-user，对应 AC2：local token 生效，无 token 被拒，首次启动一次性链接>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.1.3 — <TBD-by-user，对应 AC3：CORS 收敛 + read-only mode 拦写操作>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.1.4 — <TBD-by-user，对应 AC4：preview 开关关闭时不返回敏感正文，redaction fail-closed>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.1.5 — <TBD-by-user，对应 AC5：workspace allowlist + 破坏性操作二次确认>
    Given <TBD>
    When <TBD>
    Then <TBD>

  Scenario: SCEN-2.1.6 — <TBD-by-user，对应 AC6：不默认外发遥测，token 不进遥测>
    Given <TBD>
    When <TBD>
    Then <TBD>
