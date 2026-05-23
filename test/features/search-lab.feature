# language: en
# Maps to:
#   - docs/specs/tasks/task-4.1-search-lab.md
#   - docs/specs/tasks/task-4.2-search-lab.md

Feature: search-lab
  In order to debug retrieval recall and rerank for a query in under 3 minutes
  As a local developer / platform engineer using the ContextForge Console
  I want 端到端检索调试（query/参数/top-k/score/source chunk/citation/retrieval trace/rerank 前后排名/1000 条虚拟滚动）

  # ---
  # Maps to: docs/specs/tasks/task-4.1-search-lab.md

  Scenario: SCEN-4.1.1 — Search Lab 可输入 query 并发起检索 (AC1)
    Given a logged-in user opens "/search-lab" with a workspace_id="ws-mock-1"
    When the user types "为什么 foo 搜不到" into the query textarea and clicks "搜索"
    Then a POST request is sent to /api/v1/search with that query and the adapter.Search is invoked exactly once

  Scenario: SCEN-4.1.2 — 支持 vector / keyword / hybrid 三参数 (AC2)
    Given the user is on "/search-lab" with a query "hello"
    When the user submits the form with retrieval_method = "vector" then "keyword" then "hybrid"
    Then each submission results in a /api/v1/search call carrying that retrieval_method and returns 200 with SearchResult[]

  Scenario: SCEN-4.1.3 — 展示 top-k 与每条结果的 score / source / chunk preview / citation (AC3)
    Given the BFF returns 3 SearchResult items with scores 0.9 / 0.8 / 0.7
    When the user submits a search
    Then the result list renders 3 cards sorted by score desc and each card shows source_file_path / score badge / chunk_text_preview / citation link

  Scenario: SCEN-4.1.4 — source chunk preview 继承 redaction + preview 开关 (AC4 D5)
    Given the console-api is configured with CONSOLE_API_PREVIEW=false
    When the BFF returns SearchResult with chunk_text_preview cleared to "" by MaybeRedactPreview
    Then the frontend renders "Preview 已禁用，开启见 Settings" placeholder instead of any sensitive text and hub.Publish search_completed message strips the query original text

  Scenario: SCEN-4.1.5 — 检索经 console-api + coreadapter，前端不直连 Core (AC5 D1)
    Given a callCounter wraps adapter.Search
    When 5 search requests come from the BFF in any order
    Then adapter.Search is called exactly 5 times and no request bypasses the adapter to talk to Core directly

  # ---
  # Maps to: docs/specs/tasks/task-4.2-search-lab.md

  Scenario: SCEN-4.2.1 — 展示 retrieval trace (AC1)
    Given a query_id "q-mock-1" exists with a valid RetrievalTrace in mock adapter
    When the user navigates to "/search-lab/trace/q-mock-1"
    Then the page renders query / expanded_query / candidate_generation_steps timeline / rerank_steps timeline / scope_filter_result / final_context_count from adapter.GetRetrievalTrace

  Scenario: SCEN-4.2.2 — 展示 rerank 前后排名 (AC2)
    Given a SearchResult with rank_before_rerank=5 and rank_after_rerank=1
    When the user views the search result card
    Then a <RerankRankBadge> renders "5 ↑ 1" with a green color signaling rank improvement; reversed values render red ↓; equal renders gray →; null values render "-" placeholder per D5 / R7

  Scenario: SCEN-4.2.3 — 1000 条 mock result 虚拟滚动 (AC3 R6 缓解)
    Given a search returns 1000 SearchResult items
    When the page renders the result list
    Then <VirtualResultList> wraps the cards using @tanstack/react-virtual and the DOM card count stays under 100 (viewport-bound) instead of full 1000, releasing memory for off-viewport items

  Scenario: SCEN-4.2.4 — Search Lab BFF 额外开销基准记录 (AC4 R2)
    Given the console-api binary is running locally with the Mock adapter on 127.0.0.1:8080
    When tools/bench/search-lab-bff.sh 50 is executed
    Then docs/benchmarks/search-lab-bff-baseline.md is overwritten with date / commit / mean / P50 / P95 / P99 / max / min entries
    # Real Core P95 < 300ms gate is run in task-7.3 phase-7 integration with docker compose

  Scenario: SCEN-4.2.5 — trace/rerank 数据经 coreadapter Contract v1 (AC5 D1)
    Given a callCounter wraps adapter.GetRetrievalTrace
    When 3 GET /api/v1/search/:query_id/trace requests are sent
    Then adapter.GetRetrievalTrace is called exactly 3 times with the requested query_id and no request bypasses the adapter
