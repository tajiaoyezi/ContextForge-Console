# language: en
# Maps to:
#   - docs/specs/tasks/task-6.1-eval.md

Feature: eval
  In order to quantitatively track retrieval/Eval regressions across config / parameter changes
  As a local developer / platform engineer调参后跑 eval 与最近 5 次 run 并排看指标升降与回归用例
  I want eval run 触发 / 持久化（schema_version）/ 默认保留并对比最近 5 次 run（指标 + 用例级 diff）

  # ---
  # Maps to: docs/specs/tasks/task-6.1-eval.md

  Scenario: SCEN-6.1.1 — 可触发 eval run (AC1)
    Given a user opens the Eval Reports page and fills workspace_id="ws-mock-1" + config_snapshot={top_k:10}
    When the user submits the trigger-eval-form
    Then a POST /api/v1/eval-runs is sent and adapter.TriggerEvalRun is invoked exactly once with that workspace_id

  Scenario: SCEN-6.1.2 — 持久化 metadata + case result + schema_version (AC2 D3)
    Given a TriggerEvalRun returns a new EvalRun with eval_run_id="eval-1"
    When the Service.TriggerEvalRun records it via InMemoryEvalRunsStore
    Then the stored EvalRunRecord has schema_version="v1" and is retrievable via GetByID
    And the frontend EvalRunSchema rejects any payload where schema_version != 'v1' (fail-closed)

  Scenario: SCEN-6.1.3 — 展示 recall@k / precision 或 Core Eval 定义指标 (AC3)
    Given the mock GetEvalRun returns metrics {"recall@10": 0.82, "mrr": 0.74, "precision": 0.88}
    When the EvalRunDetailPage loads /eval-reports/eval-1
    Then a <MetricsTable> renders all 3 metrics sorted by key (precision / recall@10 / mrr) with 4-decimal precision

  Scenario: SCEN-6.1.4 — 默认保留并对比最近 5 次 run (AC4 / 次要指标)
    Given 7 eval runs are triggered (3 in workspace ws-A, 4 in ws-B) with cfg.DefaultRecentN=5 and cfg.MaxRecentN=10
    When the user calls listRecentEvalRuns() with no filter
    Then the BFF returns exactly 5 runs sorted by started_at desc; passing n=1000 clamps to MaxRecentN=10

  Scenario: SCEN-6.1.5 — 展示用例级 diff 和失败 query (AC5)
    Given a Comparison includes metric_changes for "recall@10" + 1 regression (c1: passed→failed) + 0 fixes + 3 stable
    When the EvalCompareView renders compareEvalRuns([eval-1, eval-2])
    Then <CaseDiffTable> shows regressions list with red badges + fixes list with green + stable count 3
    And <FailedQueryList> aggregates passed=false queries deduplicated by query string

  Scenario: SCEN-6.1.6 — eval 经 coreadapter Contract v1 不绕过 (AC6 D1)
    Given a callCounterAdapter wraps both TriggerEvalRun and GetEvalRun
    When 3 trigger calls + 3 get calls flow through Service
    Then adapter.TriggerEvalRun is called exactly 3 times and adapter.GetEvalRun is called exactly 3 times — no bypass of the adapter to Core internals
