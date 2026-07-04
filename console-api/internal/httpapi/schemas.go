package httpapi

import "github.com/getkin/kin-openapi/openapi3"

// schemas 程序化构建 OpenAPI Components/schemas。
//
// 单一事实源：internal/coreadapter/contractv1/contractv1.go（v1 契约类型）+
// 各 handler 包内私有请求/响应类型。字段类型/必填/枚举严格对齐 Go struct
// 的 json tag + gin binding 约束。
//
// 命名约定：ref 名用 Go 类型名的 PascalCase（如 #/components/schemas/IndexJob），
// 数组类型加 Array 后缀（如 IndexJobArray）。
func schemas() openapi3.Schemas {
	s := openapi3.Schemas{}

	// 基础 schema ref helper（每次返回独立 ref，避免共享指针被改）
	strRef := func() *openapi3.SchemaRef { return openapi3.NewStringSchema().NewRef() }
	intRef := func() *openapi3.SchemaRef { return openapi3.NewInt64Schema().NewRef() }
	int64Ref := func() *openapi3.SchemaRef { return openapi3.NewInt64Schema().NewRef() }
	numRef := func() *openapi3.SchemaRef { return openapi3.NewFloat64Schema().NewRef() }
	boolRef := func() *openapi3.SchemaRef { return openapi3.NewBoolSchema().NewRef() }
	tsRef := func() *openapi3.SchemaRef {
		s := openapi3.NewDateTimeSchema()
		return s.NewRef()
	}
	strArrayRef := func() *openapi3.SchemaRef {
		s := openapi3.NewArraySchema()
		s.Items = openapi3.NewStringSchema().NewRef()
		return s.NewRef()
	}
	// freeform object（config_snapshot / metadata 等不绑死 schema 的 map）
	freeformRef := func() *openapi3.SchemaRef {
		s := openapi3.NewObjectSchema()
		s.AdditionalProperties = openapi3.AdditionalProperties{Has: boolPtr(true)}
		return s.NewRef()
	}
	// map<string, T>
	mapRef := func(valueRef *openapi3.SchemaRef) *openapi3.SchemaRef {
		s := openapi3.NewObjectSchema()
		s.AdditionalProperties = openapi3.AdditionalProperties{Schema: valueRef}
		return s.NewRef()
	}

	reg := func(name string, schema *openapi3.Schema) {
		s[name] = &openapi3.SchemaRef{Value: schema}
	}
	// regRef 注册一个 *SchemaRef（用于 arrayRef 等返回 ref 的类型）。
	regRef := func(name string, schemaRef *openapi3.SchemaRef) {
		s[name] = schemaRef
	}

	// ────────── FieldAvailability（契约类型公共子对象）──────────
	reg("FieldAvailability", objSchema(openapi3.Schemas{
		"object":                 strRef(),
		"missing_must_have_fields": strArrayRef(),
	}))
	fieldAvail := func() *openapi3.SchemaRef { return ref("#/components/schemas/FieldAvailability") }

	// ────────── meta ──────────
	reg("Healthz", objSchema(openapi3.Schemas{
		"status":  strRef(),
		"service": strRef(),
	}))

	reg("StatusResponse", &openapi3.Schema{
		Type:        types("object"),
		Properties: openapi3.Schemas{
			"status":    strRef(),
			"job_id":    strRef(),
			"memory_id": strRef(),
		},
		Description: "破坏性操作轻量响应（cancel/pin/deprecate/soft-delete）",
	})

	// ────────── contractv1 类型 ──────────

	reg("WorkspaceCreate", &openapi3.Schema{
		Type:     types("object"),
		Required: []string{"name", "root_path"},
		Properties: openapi3.Schemas{
			"name":      strRef(),
			"root_path": strRef(),
			"allowlist": strArrayRef(),
			"denylist":  strArrayRef(),
		},
	})

	reg("Workspace", objSchema(openapi3.Schemas{
		"workspace_id":       strRef(),
		"name":               strRef(),
		"root_path":          strRef(),
		"status":             strRef(),
		"config_snapshot":    freeformRef(),
		"created_at":         tsRef(),
		"updated_at":         tsRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("WorkspaceArray", arrayRef("#/components/schemas/Workspace"))

	reg("IndexJob", objSchema(openapi3.Schemas{
		"job_id":             strRef(),
		"workspace_id":       strRef(),
		"trigger_source":     strRef(),
		"status":             enumRef("queued", "running", "succeeded", "failed", "cancelled"),
		"stage":              strRef(),
		"processed_files":    intRef(),
		"total_files":        intRef(),
		"failed_files":       intRef(),
		"skipped_files":      intRef(),
		"error_message":      strRef(),
		"started_at":         tsRef(),
		"finished_at":        tsRef(),
		"last_heartbeat_at":  tsRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("IndexJobArray", arrayRef("#/components/schemas/IndexJob"))

	reg("CreateIndexJobRequest", &openapi3.Schema{
		Type:     types("object"),
		Required: []string{"workspace_id"},
		Properties: openapi3.Schemas{
			"workspace_id": strRef(),
		},
	})

	reg("UpdateConfigRequest", objSchema(openapi3.Schemas{
		"allowlist": strArrayRef(),
		"denylist":  strArrayRef(),
	}))

	reg("Citation", objSchema(openapi3.Schemas{
		"citation_id":        strRef(),
		"source_file_path":   strRef(),
		"chunk_id":           strRef(),
		"line_start":         intRef(),
		"line_end":           intRef(),
		"confidence":         numRef(),
		"field_availability": fieldAvail(),
	}))

	reg("SearchRequestBody", &openapi3.Schema{
		Type:     types("object"),
		Required: []string{"query", "workspace_id", "retrieval_method", "top_k"},
		Properties: openapi3.Schemas{
			"query":            stringWithMin(1),
			"workspace_id":     stringWithMin(1),
			"agent_scope":      strRef(),
			"retrieval_method": enumRef("vector", "keyword", "hybrid"),
			"top_k":            intWithRange(1, 2000),
			"config_snapshot":  freeformRef(),
		},
	})

	reg("SearchResult", objSchema(openapi3.Schemas{
		"result_id":          strRef(),
		"query_id":           strRef(),
		"workspace_id":       strRef(),
		"source_file_path":   strRef(),
		"source_file_type":   strRef(),
		"chunk_id":           strRef(),
		"chunk_text_preview": strRef(),
		"line_start":         intRef(),
		"line_end":           intRef(),
		"score":              numRef(),
		"rank_before_rerank": intRef(),
		"rank_after_rerank":  intRef(),
		"retrieval_method":   strRef(),
		"reason":             strRef(),
		"citation":           ref("#/components/schemas/Citation"),
		"field_availability": fieldAvail(),
	}))
	regRef("SearchResultArray", arrayRef("#/components/schemas/SearchResult"))

	reg("RetrievalTrace", objSchema(openapi3.Schemas{
		"trace_id":                    strRef(),
		"query":                       strRef(),
		"expanded_query":              strRef(),
		"candidate_generation_steps":  strArrayRef(),
		"lexical_candidates_count":    intRef(),
		"vector_candidates_count":     intRef(),
		"rerank_steps":                strArrayRef(),
		"scope_filter_result":         strRef(),
		"final_context_count":         intRef(),
		"field_availability":          fieldAvail(),
	}))

	reg("SourceChunk", objSchema(openapi3.Schemas{
		"chunk_id":           strRef(),
		"workspace_id":       strRef(),
		"source_file_path":   strRef(),
		"line_start":         intRef(),
		"line_end":           intRef(),
		"chunk_text_preview": strRef(),
		"chunk_offset_start": intRef(),
		"chunk_offset_end":   intRef(),
		"redaction_status":   strRef(),
		"field_availability": fieldAvail(),
	}))

	reg("MemoryItem", objSchema(openapi3.Schemas{
		"memory_id":          strRef(),
		"agent_scope":        strRef(),
		"content_preview":    strRef(),
		"source_type":        strRef(),
		"source_ref":         strRef(),
		"created_at":         tsRef(),
		"updated_at":         tsRef(),
		"hit_count":          intRef(),
		"status":             strRef(),
		"is_pinned":          boolRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("MemoryItemArray", arrayRef("#/components/schemas/MemoryItem"))

	reg("MemoryOperation", objSchema(openapi3.Schemas{
		"id":                strRef(),
		"memory_id":         strRef(),
		"op_type":           enumRef("pin", "deprecate", "soft_delete"),
		"actor":             strRef(),
		"created_at":        tsRef(),
		"schema_version":    strRef(),
		"metadata":          freeformRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("MemoryOperationArray", arrayRef("#/components/schemas/MemoryOperation"))

	reg("CaseResult", objSchema(openapi3.Schemas{
		"case_id":         strRef(),
		"query":           strRef(),
		"expected_chunks": strArrayRef(),
		"actual_chunks":   strArrayRef(),
		"score":           numRef(),
		"passed":          boolRef(),
	}))
	regRef("CaseResultArray", arrayRef("#/components/schemas/CaseResult"))

	reg("EvalRunCreate", &openapi3.Schema{
		Type:     types("object"),
		Required: []string{"workspace_id"},
		Properties: openapi3.Schemas{
			"workspace_id":    strRef(),
			"config_snapshot": freeformRef(),
			"dataset_ref":     strRef(),
		},
	})

	reg("EvalRun", objSchema(openapi3.Schemas{
		"eval_run_id":        strRef(),
		"workspace_id":       strRef(),
		"status":             enumRef("running", "succeeded", "failed", "cancelled"),
		"config_snapshot":    freeformRef(),
		"started_at":         tsRef(),
		"finished_at":        tsRef(),
		"metrics":            mapRef(numRef()),
		"case_results":       ref("#/components/schemas/CaseResultArray"),
		"schema_version":     strRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("EvalRunArray", arrayRef("#/components/schemas/EvalRun"))

	reg("ObservabilityEvent", objSchema(openapi3.Schemas{
		"event_id":           strRef(),
		"event_type":         strRef(),
		"severity":           strRef(),
		"source":             strRef(),
		"message":            strRef(),
		"timestamp":          tsRef(),
		"trace_id":           strRef(),
		"job_id":             strRef(),
		"field_availability": fieldAvail(),
	}))
	regRef("ObservabilityEventArray", arrayRef("#/components/schemas/ObservabilityEvent"))

	// ────────── ComponentHealth / CoreHealth（v0.8 detailed）──────────
	reg("ComponentHealth", objSchema(openapi3.Schemas{
		"name":         strRef(),
		"status":       enumRef("healthy", "degraded", "unreachable"),
		"latency_ms":   int64Ref(),
		"error_reason": strRef(),
	}))

	reg("CoreHealth", objSchema(openapi3.Schemas{
		"status":                   enumRef("healthy", "degraded", "unreachable"),
		"contract_version":         strRef(),
		"last_connected_at":        tsRef(),
		"error_reason":             strRef(),
		"missing_must_have_fields": arrayRef("#/components/schemas/FieldAvailability"),
		"components":               freeformRef(), // map<string, ComponentHealth>，见 AggregatedView 注
		"total_latency_ms":         int64Ref(),
	}))

	// ────────── ChunksStats / QueryRecord（v0.8 platform）──────────
	reg("ChunksStats", objSchema(openapi3.Schemas{
		"total":       int64Ref(),
		"today_delta": int64Ref(),
	}))

	reg("QueryRecord", objSchema(openapi3.Schemas{
		"query_id":     strRef(),
		"query":        strRef(),
		"ts_unix":      int64Ref(),
		"workspace_id": strRef(),
	}))
	regRef("QueryRecordArray", arrayRef("#/components/schemas/QueryRecord"))

	// ────────── observability 包内类型（非 contractv1）──────────

	reg("HealthState", objSchema(openapi3.Schemas{
		"status":       enumRef("online", "offline", "unknown"),
		"last_success": tsRef(),
		"last_error":   strRef(),
		"updated_at":   tsRef(),
	}))

	reg("ChainSummary", objSchema(openapi3.Schemas{
		"recent_events":  ref("#/components/schemas/ObservabilityEventArray"),
		"error_count":    intRef(),
		"average_millis": numRef(),
		"sample_count":   intRef(),
	}))

	reg("AggregatedView", objSchema(openapi3.Schemas{
		// chains 是 map<string, ChainSummary>；用 additionalProperties 表达。
		// 不用具体 ChainSummary ref（kin-openapi 0.140 Validate 对 additionalProperties
		// 内的 ref 解析有限制），改用 freeform（additionalProperties: true），
		// ChainSummary 仍单独注册供文档读者参考。
		"chains": freeformRef(),
	}))

	reg("DrilldownRequest", &openapi3.Schema{
		Type:        types("object"),
		Properties: openapi3.Schemas{
			"trace_id":    strRef(),
			"job_id":      strRef(),
			"query_id":    strRef(),
			"citation_id": strRef(),
		},
		Description: "至少传 1 个关联键（全空 → 400）",
	})

	reg("DrilldownResult", objSchema(openapi3.Schemas{
		"trace":         ref("#/components/schemas/RetrievalTrace"),
		"job":           ref("#/components/schemas/IndexJob"),
		"citations":     arrayRef("#/components/schemas/Citation"),
		"source_chunks": arrayRef("#/components/schemas/SourceChunk"),
		"missing":       strArrayRef(),
	}))

	// ────────── eval Comparison（包内类型）──────────
	reg("MetricChange", objSchema(openapi3.Schemas{
		"metric": strRef(),
		"values": arrayOf(numRef()),
		"delta":  arrayOf(numRef()),
	}))

	reg("CaseDiff", objSchema(openapi3.Schemas{
		"case_id":  strRef(),
		"query":    strRef(),
		"statuses": arrayOf(enumRef("passed", "failed", "missing")),
		"kind":     enumRef("regression", "fix", "stable"),
	}))

	reg("Comparison", objSchema(openapi3.Schemas{
		"run_ids":        arrayOf(strRef()),
		"metric_changes": arrayOf(ref("#/components/schemas/MetricChange")),
		"regressions":    arrayOf(ref("#/components/schemas/CaseDiff")),
		"fixes":          arrayOf(ref("#/components/schemas/CaseDiff")),
		"stable_count":   intRef(),
	}))

	return s
}

// ────────── schema 构造 helper ──────────

// types 把字符串转 *Types。
func types(t string) *openapi3.Types { return &openapi3.Types{t} }

// boolPtr 返回 *bool（用于 AdditionalProperties.Has）。
func boolPtr(b bool) *bool { return &b }

// ref 返回指向已注册 schema 的引用（不带 value）。用 NewSchemaRef 确保 kin-openapi
// Validate 能正确解析跨 schema 引用（裸 &SchemaRef{Ref:...} 在 0.140 Validate 下报 unresolved）。
func ref(name string) *openapi3.SchemaRef { return openapi3.NewSchemaRef(name, nil) }

// objSchema 构造一个 object schema（type=object + properties）。
func objSchema(props openapi3.Schemas) *openapi3.Schema {
	return &openapi3.Schema{Type: types("object"), Properties: props}
}

// arrayRef 返回引用某个已注册 schema 的数组 ref。
func arrayRef(itemRef string) *openapi3.SchemaRef {
	s := openapi3.NewArraySchema()
	s.Items = ref(itemRef)
	return s.NewRef()
}

// arrayOf 返回内联数组 schema ref（item 是内联 schema ref，非注册引用）。
func arrayOf(itemRef *openapi3.SchemaRef) *openapi3.SchemaRef {
	s := openapi3.NewArraySchema()
	s.Items = itemRef
	return s.NewRef()
}

// enumRef 返回带 enum 约束的 string schema ref。
func enumRef(values ...string) *openapi3.SchemaRef {
	s := openapi3.NewStringSchema()
	enums := make([]any, len(values))
	for i, v := range values {
		enums[i] = v
	}
	s.Enum = enums
	return s.NewRef()
}

// stringWithMin 返回带 minLength 约束的 string schema ref。
func stringWithMin(min uint64) *openapi3.SchemaRef {
	s := openapi3.NewStringSchema()
	s.MinLength = min
	return s.NewRef()
}

// intWithRange 返回带 min/max 约束的 int schema ref。
func intWithRange(min, max float64) *openapi3.SchemaRef {
	s := openapi3.NewInt64Schema()
	s.Min = &min
	s.Max = &max
	return s.NewRef()
}
