// Package search 提供 task-4.1 Search Lab BFF 极薄 handler（§3 / §5.3 / AC1-AC5）。
//
// D1（ADR-001）：handler 直接代理 adapter.Search，不在本层重实现检索算法、
// 不绕过 adapter 直连 Core 内部存储。
// D5（ADR-005，task-2.1）：序列化前调 security.MaybeRedactPreview 清
// SearchResult.ChunkTextPreview（PreviewEnabled=false 时）；redaction 失败
// fail-closed 拒返（不降级返原文）。
// D4（ADR-004，task-2.2）：search_completed 经 hub.Publish 推 SSE 事件，
// 次要指标统计（PRD §Success Metrics 核心用户每工作日 Search Lab 调试 query
// 数 ≥ 5）由 task-7.2 跨链路聚合订阅本事件落地。
//
// adapter.Search 当前 Contract v1 返单个 SearchResult；本 handler 在 v1.0 Mock
// 形态下把单条结果按 top_k 合成数组（ResultID 后缀 +i / Score 递减 5%，rank
// 顺增）—— 真实 Core (task-7.1) 提供多条 SearchResult 时改为直接返该数组。
// 本"合成"行为受 v1.0 Mock 路径约束（已记录于 task-4.1 §5.3 R5 边界注），
// 不破坏 D1（adapter 仍是唯一 Core 边界）。
package search

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// searchRequestBody 镜像 contractv1.SearchRequest must-have 字段。RetrievalMethod
// 必须在 vector/keyword/hybrid 内；TopK ∈ [1, 2000]（task-4.1 原稿 max=50；task-4.2
// §3 + phase-4 §6 smoke step 2 需 top_k=1000 演示 VirtualResultList 虚拟滚动 →
// chore/phase-4-done 提升上限对齐 task-4.2 — 详本 PR commit message）。
type searchRequestBody struct {
	Query           string         `json:"query" binding:"required,min=1,max=2048"`
	WorkspaceID     string         `json:"workspace_id" binding:"required,min=1"`
	AgentScope      string         `json:"agent_scope"`
	RetrievalMethod string         `json:"retrieval_method" binding:"required,oneof=vector keyword hybrid"`
	TopK            int            `json:"top_k" binding:"required,min=1,max=2000"`
	ConfigSnapshot  map[string]any `json:"config_snapshot"`
}

// RegisterRoutes 注册 POST /api/v1/search（task-4.1 §5.3）+ GET
// /api/v1/search/:query_id/trace（task-4.2 §5.3 trace viewer）。
//
// 中间件链：rg 已挂 AuthMiddleware + ReadonlyMiddleware（router.go）；
// ReadonlyMiddleware 在 cfg.Readonly=true 时拦 POST → 403。
//
// 不挂 ConfirmMiddleware（search / trace 均非破坏性）。
func RegisterRoutes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub) {
	rg.POST("/search", searchHandler(adapter, secCfg, hub))
	rg.GET("/search/:query_id/trace", retrievalTraceHandler(adapter))
}

// retrievalTraceHandler GET /api/v1/search/:query_id/trace (task-4.2 §5.3)。
//   - 经 adapter.GetRetrievalTrace(ctx, queryID) 拿 RetrievalTrace
//   - trace 不含 chunk_text_preview / 敏感正文字段（PRD §Technical Approach
//     RetrievalTrace must-have 字段全集仅含 query/expanded_query/candidate steps/
//     rerank steps/scope_filter_result/final_context_count）→ 无需 MaybeRedactPreview
//   - error mapping：ErrTraceNotFound → 404（task-7.1 sentinel errors 落地后细化，
//     回填 reviewer PR #53 FIX-4 deferred 项）；其他 error 透传 502 + detail
func retrievalTraceHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		queryID := c.Param("query_id")
		trace, err := adapter.GetRetrievalTrace(c.Request.Context(), queryID)
		if err != nil {
			// sentinel 细化：trace 不存在 → 404；其余（Core 不可达 / 超时 / 未知）→ 502
			if errors.Is(err, coreadapter.ErrTraceNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "trace not found"})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": "core trace failed", "detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, trace)
	}
}

func searchHandler(adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body searchRequestBody
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// D1 / AC5：单一边界经 adapter.Search；构 contractv1.SearchRequest 同形
		// config_snapshot：body map[string]any → contractv1 json.RawMessage 透传给 Core
		// （nil / 空 map → nil RawMessage，Core 走兜底；非空 map → marshal 失败 fail-closed 拒返）
		req := contractv1.SearchRequest{
			Query:           body.Query,
			WorkspaceID:     body.WorkspaceID,
			AgentScope:      body.AgentScope,
			RetrievalMethod: body.RetrievalMethod,
			TopK:            body.TopK,
		}
		if len(body.ConfigSnapshot) > 0 {
			raw, mErr := json.Marshal(body.ConfigSnapshot)
			if mErr != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "config_snapshot marshal failed", "detail": mErr.Error()})
				return
			}
			req.ConfigSnapshot = raw
		}
		single, _, err := adapter.Search(c.Request.Context(), req)
		if err != nil {
			// Core 不可达 / 超时 → 502；详细错误码区分留 task-7.1 sentinel errors 落地后扩
			c.JSON(http.StatusBadGateway, gin.H{"error": "core search failed", "detail": err.Error()})
			return
		}

		// 合成 top_k 数组（v1.0 Mock 路径；真实 Core 返多条时改返直接数组）
		results := synthesizeTopK(single, body.TopK)

		// D5 / AC4：序列化前调 MaybeRedactPreview 清 ChunkTextPreview
		// （PreviewEnabled=false 时；fail-closed schema 不支持 → 500 拒返）
		redacted, err := security.MaybeRedactPreview(secCfg, results)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "redaction failed", "detail": err.Error()})
			return
		}

		// D4 / AC1-task-2.2：publish search_completed（次要指标落 task-7.2 跨链路聚合订阅）
		// query_id 关联落 ObservabilityEvent.JobID（v1.0 复用 JobID 作 query 关联键；
		// 真实 v1.x 扩 QueryID 字段时迁移此处）
		//
		// D5 / AC4 / R3（reviewer PR #52 Major fix）：Preview=false 时 message 字段不带
		// query 原文 — 仅元数据（method / top_k / query_len） — 防 audit log / SSE 订阅
		// 端 / task-7.2 跨链路聚合 store 间接泄敏感 query 文本（secure-by-default 边界）。
		if hub != nil {
			queryID := single.QueryID
			var msg string
			if secCfg != nil && secCfg.PreviewEnabled {
				msg = fmt.Sprintf("query=%q method=%s top_k=%d",
					body.Query, body.RetrievalMethod, body.TopK)
			} else {
				msg = fmt.Sprintf("method=%s top_k=%d query_len=%d",
					body.RetrievalMethod, body.TopK, utf8.RuneCountInString(body.Query))
			}
			hub.Publish(contractv1.ObservabilityEvent{
				EventID:   "evt-search-" + queryID,
				EventType: "search_completed",
				Severity:  "info",
				Source:    "search",
				Message:   msg,
				Timestamp: time.Now(),
				TraceID:   nil,
				JobID:     &queryID,
				Availability: contractv1.FieldAvailability{
					Object: "ObservabilityEvent",
				},
			})
		}

		c.JSON(http.StatusOK, redacted)
	}
}

// synthesizeTopK 把 adapter 返的单 SearchResult 按 top_k 合成数组（v1.0 Mock 路径）。
//
// 规则：
//   - 第 1 条：直接用 single（保 mock 真实字段语义）
//   - 后续 i 条：ResultID 后缀 -i / Score 递减 0.05（下限 0.01）/ RankBeforeRerank=i+1 /
//     RankAfterRerank=&(i+1) — 形成清晰的"top-k 同 query 不同候选"形态
//
// 真实 HTTP/gRPC Core Adapter（task-7.1）会直接返 []SearchResult；该函数仅
// 服务 v1.0 Mock。Hand-over 时本函数应在 task-7.1 实施时改为直接返 single 包
// 装的单 case 数组（Core 已提供 top-k）。
func synthesizeTopK(single contractv1.SearchResult, topK int) []contractv1.SearchResult {
	if topK <= 0 {
		return nil
	}
	results := make([]contractv1.SearchResult, 0, topK)
	for i := 0; i < topK; i++ {
		r := single
		if i > 0 {
			r.ResultID = fmt.Sprintf("%s-%d", single.ResultID, i)
			score := single.Score - float64(i)*0.05
			if score < 0.01 {
				score = 0.01
			}
			r.Score = score
		}
		r.RankBeforeRerank = i + 1
		rank := i + 1
		r.RankAfterRerank = &rank
		results = append(results, r)
	}
	return results
}
