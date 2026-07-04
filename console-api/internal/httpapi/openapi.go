package httpapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
)

// openAPIDoc 程序化构建本服务的 OpenAPI 3.0 契约文档（task-1.3 AC2 / D4）。
//
// v1.0.0 覆盖全部 30 条路由（v1.0 收口，PR fix/openapi-coverage 从 Phase 1 骨架
// 的 3 条补齐）。选用 kin-openapi 程序化构建而非注解 codegen：纯 Go、无额外构建
// 腿，贴合本项目 s2v 聚合脚本 CI 模型（见 NEEDS-DEP-task-1.3 选型说明）。
//
// schema 单一事实源是 internal/coreadapter/contractv1/contractv1.go；包内私有
// 请求/响应类型（jobs/workspace/search/observability/eval）按各 handler 实际
// binding/返回 建模。NewRouter 注册的路由必须 1:1 出现在 Paths —— 由
// router_test.go 的 TestOpenAPICoversAllRoutes 对账守门。
func openAPIDoc() *openapi3.T {
	doc := &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       "ContextForge Console API",
			Version:     "1.0.0",
			Description: "ContextForge Console BFF。经 coreadapter 唯一边界访问 Core（ADR-001 D1）；对前端 REST + OpenAPI 契约（ADR-004 D4）；实时推送 SSE（ADR-004）。",
		},
		Paths: openapi3.NewPaths(),
		Components: &openapi3.Components{
			Schemas:        schemas(),
			SecuritySchemes: securitySchemes(),
		},
	}

	addPublicRoutes(doc)
	addV1Routes(doc)

	return doc
}

// ────────── security schemes ──────────

func securitySchemes() openapi3.SecuritySchemes {
	return openapi3.SecuritySchemes{
		"bearerAuth": &openapi3.SecuritySchemeRef{Value: &openapi3.SecurityScheme{
			Type:        "http",
			Scheme:      "bearer",
			Description: "Authorization: Bearer <token>（首启 crypto/rand 生成，落 ~/.contextforge-console/token）",
		}},
		"cookieAuth": &openapi3.SecuritySchemeRef{Value: &openapi3.SecurityScheme{
			Type:        "apiKey",
			In:          "cookie",
			Name:        "console_api_token",
			Description: "首访 ?token=xxx 后服务端 set 的 cookie",
		}},
		"queryToken": &openapi3.SecuritySchemeRef{Value: &openapi3.SecurityScheme{
			Type:        "apiKey",
			In:          "query",
			Name:        "token",
			Description: "首访用 ?token=xxx（浏览器友好的引导鉴权）",
		}},
	}
}

// apiV1Security 是 /api/v1/* 三选一鉴权（任一满足即可）。
func apiV1Security() *openapi3.SecurityRequirements {
	return &openapi3.SecurityRequirements{
		{"bearerAuth": {}},
		{"cookieAuth": {}},
		{"queryToken": {}},
	}
}

// ────────── 通用 response / parameter helpers ──────────

func jsonResponse(ref string, desc string) *openapi3.ResponseRef {
	resp := openapi3.NewResponse().WithDescription(desc)
	if ref != "" {
		resp = resp.WithContent(openapi3.NewContentWithSchemaRef(openapi3.NewSchemaRef(ref, nil), []string{"application/json"}))
	}
	return &openapi3.ResponseRef{Value: resp}
}

func plainResponse(desc string) *openapi3.ResponseRef {
	return &openapi3.ResponseRef{Value: openapi3.NewResponse().WithDescription(desc)}
}

type responseOpts struct {
	okRef      string // 200 响应 schema ref（空 = 仅 description）
	okDesc     string
	badRequest bool // 400
	notFound   bool // 404
	confirm    bool // 412（破坏性双因子缺失）
	badGateway bool // 502（Core 不可达）
}

// makeResponses 构建 *Responses（用 NewResponses + Set，因 Responses 有 unexported 字段不能 struct literal）。
func makeResponses(o responseOpts) *openapi3.Responses {
	responses := openapi3.NewResponses()
	desc := o.okDesc
	if desc == "" {
		desc = "OK"
	}
	responses.Set("200", jsonResponse(o.okRef, desc))
	if o.badRequest {
		responses.Set("400", plainResponse("请求体非法 / 参数缺失 / 参数值越界"))
	}
	responses.Set("401", plainResponse("未鉴权（缺 token 或 token 无效）"))
	responses.Set("403", plainResponse("readonly 模式拒写，或 workspace root_path 不在白名单"))
	if o.confirm {
		responses.Set("412", plainResponse("破坏性操作需双因子确认：缺 X-Confirm: yes header 或 ?confirm=true query"))
	}
	if o.notFound {
		responses.Set("404", plainResponse("对象不存在（sentinel error 映射）"))
	}
	if o.badGateway {
		responses.Set("502", plainResponse("Core 不可达 / adapter 调用失败"))
	}
	return responses
}

func jsonRequestBody(ref string, desc string, required bool) *openapi3.RequestBodyRef {
	rb := openapi3.NewRequestBody().WithDescription(desc).WithJSONSchemaRef(openapi3.NewSchemaRef(ref, nil))
	rb.Required = required
	return &openapi3.RequestBodyRef{Value: rb}
}

func pathParam(name, desc string) *openapi3.ParameterRef {
	return &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: name, In: "path", Required: true, Description: desc,
		Schema: openapi3.NewStringSchema().NewRef(),
	}}
}

func queryParam(name, desc string) *openapi3.ParameterRef {
	return &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: name, In: "query", Required: false, Description: desc,
		Schema: openapi3.NewStringSchema().NewRef(),
	}}
}

func queryParamInt(name, desc string) *openapi3.ParameterRef {
	return &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: name, In: "query", Required: false, Description: desc,
		Schema: openapi3.NewIntegerSchema().NewRef(),
	}}
}

func confirmHeader() *openapi3.ParameterRef {
	return &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: "X-Confirm", In: "header", Required: true, Description: "破坏性操作须传 X-Confirm: yes",
		Schema: openapi3.NewStringSchema().NewRef(),
	}}
}

// op 构造一个 operation（/api/v1/* 默认挂鉴权）。
func op(tags []string, summary string, responses *openapi3.Responses) *openapi3.Operation {
	return &openapi3.Operation{Tags: tags, Summary: summary, Responses: responses, Security: apiV1Security()}
}

// opPublic 构造无鉴权的 operation（用于 /healthz /openapi.json）。
func opPublic(tags []string, summary string, responses *openapi3.Responses) *openapi3.Operation {
	return &openapi3.Operation{Tags: tags, Summary: summary, Responses: responses}
}

// ────────── 公开路由（不走 Auth）──────────

func addPublicRoutes(doc *openapi3.T) {
	hz := opPublic([]string{"meta"}, "存活/就绪探针", openapi3.NewResponses())
	hz.Responses.Set("200", jsonResponse("#/components/schemas/Healthz", "console-api 健康状态"))
	doc.AddOperation("/healthz", http.MethodGet, hz)

	oa := opPublic([]string{"meta"}, "本服务 OpenAPI 3.0 契约文档", openapi3.NewResponses())
	oa.Responses.Set("200", plainResponse("OpenAPI 3.0 文档（application/json）"))
	doc.AddOperation("/openapi.json", http.MethodGet, oa)
}

// ────────── /api/v1/* 业务路由 ──────────

func addV1Routes(doc *openapi3.T) {
	addEventsRoutes(doc)
	addHealthRoutes(doc)
	addWorkspaceRoutes(doc)
	addJobsRoutes(doc)
	addMemoryRoutes(doc)
	addSearchRoutes(doc)
	addEvalRoutes(doc)
	addObservabilityRoutes(doc)
	addPlatformRoutes(doc)
}

func addEventsRoutes(doc *openapi3.T) {
	responses := openapi3.NewResponses()
	sseResp := openapi3.NewResponse().WithDescription("text/event-stream；每条 data: <ObservabilityEvent JSON>\\n\\n")
	sseResp.Content = openapi3.Content{
		"text/event-stream": &openapi3.MediaType{Schema: openapi3.NewSchemaRef("#/components/schemas/ObservabilityEvent", nil)},
	}
	responses.Set("200", &openapi3.ResponseRef{Value: sseResp})
	doc.AddOperation("/api/v1/events", http.MethodGet, op([]string{"observability"}, "SSE 长连接（实时推送 ObservabilityEvent）", responses))
}

func addHealthRoutes(doc *openapi3.T) {
	doc.AddOperation("/api/v1/health/core", http.MethodGet, op([]string{"observability"},
		"经 probe 缓存返 BFF 健康快照（HealthState，非 CoreHealth）",
		makeResponses(responseOpts{okRef: "#/components/schemas/HealthState"})))
}

func addWorkspaceRoutes(doc *openapi3.T) {
	doc.AddOperation("/api/v1/workspaces", http.MethodGet, op([]string{"workspace"},
		"列 workspace", makeResponses(responseOpts{okRef: "#/components/schemas/WorkspaceArray", badGateway: true})))

	post := op([]string{"workspace"}, "创建 workspace（root_path 须经 CONSOLE_API_WORKSPACE_ALLOWLIST 白名单）",
		makeResponses(responseOpts{okRef: "#/components/schemas/Workspace", badRequest: true, badGateway: true}))
	post.RequestBody = jsonRequestBody("#/components/schemas/WorkspaceCreate", "workspace 创建入参", true)
	doc.AddOperation("/api/v1/workspaces", http.MethodPost, post)

	get := op([]string{"workspace"}, "单 workspace 详情",
		makeResponses(responseOpts{okRef: "#/components/schemas/Workspace", badGateway: true}))
	get.Parameters = openapi3.Parameters{pathParam("id", "workspace_id")}
	doc.AddOperation("/api/v1/workspaces/{id}", http.MethodGet, get)

	patch := op([]string{"workspace"}, "改 workspace 内文件索引 allow/deny glob（破坏性，需 X-Confirm + ?confirm=true 双因子）",
		makeResponses(responseOpts{okRef: "#/components/schemas/Workspace", badRequest: true, confirm: true, badGateway: true}))
	patch.Parameters = openapi3.Parameters{pathParam("id", "workspace_id"), queryParam("confirm", "破坏性操作须传 confirm=true"), confirmHeader()}
	patch.RequestBody = jsonRequestBody("#/components/schemas/UpdateConfigRequest", "allow/deny glob 列表", true)
	doc.AddOperation("/api/v1/workspaces/{id}/config", http.MethodPatch, patch)
}

func addJobsRoutes(doc *openapi3.T) {
	post := op([]string{"jobs"}, "触发索引 job（注入 trigger_source=console）",
		makeResponses(responseOpts{okRef: "#/components/schemas/IndexJob", badRequest: true, badGateway: true}))
	post.RequestBody = jsonRequestBody("#/components/schemas/CreateIndexJobRequest", "{workspace_id}", true)
	doc.AddOperation("/api/v1/jobs", http.MethodPost, post)

	get := op([]string{"jobs"}, "列 job（走 store 缓存）",
		makeResponses(responseOpts{okRef: "#/components/schemas/IndexJobArray"}))
	get.Parameters = openapi3.Parameters{
		queryParam("workspace_id", "按 workspace 过滤"),
		queryParam("status", "按 status 过滤（queued/running/succeeded/failed/cancelled）"),
		queryParamInt("page", "页码（1-based）"),
		queryParamInt("size", "页大小（默认 20，上限 100）"),
	}
	doc.AddOperation("/api/v1/jobs", http.MethodGet, get)

	getOne := op([]string{"jobs"}, "单 job 详情（store + adapter 合并；Core 不可达软降级）",
		makeResponses(responseOpts{okRef: "#/components/schemas/IndexJob", notFound: true, badGateway: true}))
	getOne.Parameters = openapi3.Parameters{pathParam("id", "job_id")}
	doc.AddOperation("/api/v1/jobs/{id}", http.MethodGet, getOne)

	retry := op([]string{"jobs"}, "重试失败 job",
		makeResponses(responseOpts{okRef: "#/components/schemas/IndexJob", notFound: true, badGateway: true}))
	retry.Parameters = openapi3.Parameters{pathParam("id", "job_id")}
	doc.AddOperation("/api/v1/jobs/{id}/retry", http.MethodPost, retry)

	cancel := op([]string{"jobs"}, "取消 job（破坏性，需 X-Confirm + ?confirm=true 双因子）",
		makeResponses(responseOpts{okRef: "#/components/schemas/StatusResponse", notFound: true, confirm: true, badGateway: true}))
	cancel.Parameters = openapi3.Parameters{pathParam("id", "job_id"), queryParam("confirm", "破坏性操作须传 confirm=true"), confirmHeader()}
	doc.AddOperation("/api/v1/jobs/{id}/cancel", http.MethodPost, cancel)
}

func addMemoryRoutes(doc *openapi3.T) {
	get := op([]string{"memory"}, "按 agent scope 列 memory（content_preview 经 D5 redact）",
		makeResponses(responseOpts{okRef: "#/components/schemas/MemoryItemArray", badRequest: true, badGateway: true}))
	get.Parameters = openapi3.Parameters{
		{Value: &openapi3.Parameter{Name: "agent_id", In: "query", Required: true, Description: "必填", Schema: openapi3.NewStringSchema().NewRef()}},
		queryParam("scope", "默认 session"),
		queryParam("namespace", "可选分组键"),
		queryParam("include_deleted", "true 才包含已软删的"),
	}
	doc.AddOperation("/api/v1/memory", http.MethodGet, get)

	getOne := op([]string{"memory"}, "单 memory 详情（content_preview 经 D5 redact）",
		makeResponses(responseOpts{okRef: "#/components/schemas/MemoryItem", notFound: true, badGateway: true}))
	getOne.Parameters = openapi3.Parameters{pathParam("id", "memory_id")}
	doc.AddOperation("/api/v1/memory/{id}", http.MethodGet, getOne)

	pin := op([]string{"memory"}, "置顶 memory（actor=console-local，非破坏性）",
		makeResponses(responseOpts{okRef: "#/components/schemas/StatusResponse", badGateway: true}))
	pin.Parameters = openapi3.Parameters{pathParam("id", "memory_id")}
	doc.AddOperation("/api/v1/memory/{id}/pin", http.MethodPost, pin)

	deprecate := op([]string{"memory"}, "废弃 memory（破坏性，需 X-Confirm + ?confirm=true 双因子）",
		makeResponses(responseOpts{okRef: "#/components/schemas/StatusResponse", confirm: true, badGateway: true}))
	deprecate.Parameters = openapi3.Parameters{pathParam("id", "memory_id"), queryParam("confirm", "破坏性操作须传 confirm=true"), confirmHeader()}
	doc.AddOperation("/api/v1/memory/{id}/deprecate", http.MethodPost, deprecate)

	softDel := op([]string{"memory"}, "软删除 memory（破坏性，需 X-Confirm + ?confirm=true 双因子）",
		makeResponses(responseOpts{okRef: "#/components/schemas/StatusResponse", confirm: true, badGateway: true}))
	softDel.Parameters = openapi3.Parameters{pathParam("id", "memory_id"), queryParam("confirm", "破坏性操作须传 confirm=true"), confirmHeader()}
	doc.AddOperation("/api/v1/memory/{id}/soft-delete", http.MethodPost, softDel)

	hist := op([]string{"memory"}, "memory 操作历史",
		makeResponses(responseOpts{okRef: "#/components/schemas/MemoryOperationArray", badRequest: true}))
	hist.Parameters = openapi3.Parameters{
		queryParam("memory_id", "按 memory 过滤"),
		queryParam("op_type", "pin / deprecate / soft_delete"),
		queryParam("since", "RFC3339 起始时间"),
		queryParam("until", "RFC3339 结束时间"),
		queryParamInt("limit", "返回条数上限"),
	}
	doc.AddOperation("/api/v1/memory-ops/history", http.MethodGet, hist)
}

func addSearchRoutes(doc *openapi3.T) {
	post := op([]string{"search"}, "检索（代理 adapter.Search + D5 redact + publish search_completed SSE）",
		makeResponses(responseOpts{okRef: "#/components/schemas/SearchResultArray", badRequest: true, badGateway: true}))
	post.RequestBody = jsonRequestBody("#/components/schemas/SearchRequestBody", "检索入参", true)
	doc.AddOperation("/api/v1/search", http.MethodPost, post)

	get := op([]string{"search"}, "检索 trace viewer（不含敏感字段，无需 redact）",
		makeResponses(responseOpts{okRef: "#/components/schemas/RetrievalTrace", notFound: true, badGateway: true}))
	get.Parameters = openapi3.Parameters{pathParam("query_id", "query_id")}
	doc.AddOperation("/api/v1/search/{query_id}/trace", http.MethodGet, get)
}

func addEvalRoutes(doc *openapi3.T) {
	post := op([]string{"eval"}, "触发 eval run（Readonly=true 拦 403）",
		makeResponses(responseOpts{okRef: "#/components/schemas/EvalRun", badRequest: true, badGateway: true}))
	post.RequestBody = jsonRequestBody("#/components/schemas/EvalRunCreate", "eval run 入参", true)
	doc.AddOperation("/api/v1/eval-runs", http.MethodPost, post)

	get := op([]string{"eval"}, "列最近 N runs",
		makeResponses(responseOpts{okRef: "#/components/schemas/EvalRunArray"}))
	get.Parameters = openapi3.Parameters{
		queryParamInt("n", "返回条数（默认 5，上限 50）"),
		queryParam("workspace_id", "按 workspace 过滤"),
	}
	doc.AddOperation("/api/v1/eval-runs", http.MethodGet, get)

	compare := op([]string{"eval"}, "跨 run 对比（CSV run_ids）",
		makeResponses(responseOpts{okRef: "#/components/schemas/Comparison", badRequest: true, notFound: true}))
	compare.Parameters = openapi3.Parameters{
		{Value: &openapi3.Parameter{Name: "run_ids", In: "query", Required: true, Description: "CSV，去重后 ≥2 且 ≤50", Schema: openapi3.NewStringSchema().NewRef()}},
	}
	doc.AddOperation("/api/v1/eval-runs/compare", http.MethodGet, compare)

	getOne := op([]string{"eval"}, "单 run 详情",
		makeResponses(responseOpts{okRef: "#/components/schemas/EvalRun", notFound: true, badGateway: true}))
	getOne.Parameters = openapi3.Parameters{pathParam("id", "eval_run_id")}
	doc.AddOperation("/api/v1/eval-runs/{id}", http.MethodGet, getOne)

	cases := op([]string{"eval"}, "列单 run case_results",
		makeResponses(responseOpts{okRef: "#/components/schemas/CaseResultArray", notFound: true}))
	cases.Parameters = openapi3.Parameters{pathParam("id", "eval_run_id"), queryParam("only_failed", "true 只返 passed=false 子集")}
	doc.AddOperation("/api/v1/eval-runs/{id}/cases", http.MethodGet, cases)
}

func addObservabilityRoutes(doc *openapi3.T) {
	doc.AddOperation("/api/v1/observability/aggregated", http.MethodGet, op([]string{"observability"},
		"5 链路 snapshot（jobs/search/memory/eval/agent）",
		makeResponses(responseOpts{okRef: "#/components/schemas/AggregatedView"})))

	events := op([]string{"observability"}, "rolling buffer 历史事件（支持 event_type 前缀匹配）",
		makeResponses(responseOpts{okRef: "#/components/schemas/ObservabilityEventArray"}))
	events.Parameters = openapi3.Parameters{
		queryParam("source", "按 source 过滤"),
		queryParam("severity", "按 severity 过滤"),
		queryParam("event_type", "支持 foo.* 前缀匹配（Core ADR-021）"),
		queryParam("since", "RFC3339 起始时间"),
		queryParamInt("limit", "返回条数（默认 50，上限 500）"),
	}
	doc.AddOperation("/api/v1/observability/events", http.MethodGet, events)

	post := op([]string{"observability"}, "关联对象下钻（聚合 read，至少传 1 个关联键）",
		makeResponses(responseOpts{okRef: "#/components/schemas/DrilldownResult", badRequest: true, badGateway: true}))
	post.RequestBody = jsonRequestBody("#/components/schemas/DrilldownRequest", "关联键（trace_id/job_id/query_id/citation_id 至少 1 个）", true)
	doc.AddOperation("/api/v1/observability/drilldown", http.MethodPost, post)
}

func addPlatformRoutes(doc *openapi3.T) {
	get := op([]string{"platform"}, "Dashboard 已索引块 KPI（ContextForge v0.8 ack）",
		makeResponses(responseOpts{okRef: "#/components/schemas/ChunksStats", badGateway: true}))
	get.Parameters = openapi3.Parameters{queryParam("workspace_id", "可选，按 workspace 过滤")}
	doc.AddOperation("/api/v1/stats/chunks", http.MethodGet, get)

	queries := op([]string{"platform"}, "Dashboard 最近搜索查询 panel（ContextForge v0.8 ack）",
		makeResponses(responseOpts{okRef: "#/components/schemas/QueryRecordArray", badGateway: true}))
	queries.Parameters = openapi3.Parameters{queryParamInt("limit", "返回条数")}
	doc.AddOperation("/api/v1/queries", http.MethodGet, queries)

	detailed := op([]string{"platform"}, "CoreHealth 5 链路细分（直调 adapter，不走 probe cache；ContextForge v0.8 ack）",
		makeResponses(responseOpts{okRef: "#/components/schemas/CoreHealth", badGateway: true}))
	doc.AddOperation("/api/v1/health/core/detailed", http.MethodGet, detailed)
}

// openAPIJSON 构建 + 自校验 OpenAPI 3.0 文档并返回 JSON 序列化（AC2）。
// 自校验走 marshal → NewLoader.LoadFromData → Validate 路径：直接 doc.Validate
// 不解析 Components.Schemas 内的交叉引用（kin-openapi 限制），经 JSON 往返后
// LoadFromData 才能完整解析 ref（与 TEST-1.3.2 的强断言一致）。
func openAPIJSON() ([]byte, error) {
	doc := openAPIDoc()
	data, err := doc.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("openapi marshal failed: %w", err)
	}
	// 经 loader 重新加载 + 完整校验（解析所有 $ref）
	reloaded, err := openapi3.NewLoader().LoadFromData(data)
	if err != nil {
		return nil, fmt.Errorf("openapi doc invalid (load): %w", err)
	}
	if err := reloaded.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("openapi doc invalid (validate): %w", err)
	}
	return data, nil
}
