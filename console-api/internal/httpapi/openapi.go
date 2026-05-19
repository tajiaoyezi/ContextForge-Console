package httpapi

import (
	"context"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

// openAPIDoc 程序化构建本服务的 OpenAPI 3.0 契约文档（task-1.3 AC2 / D4）。
// 选用 kin-openapi 程序化构建而非注解 codegen：纯 Go、无额外构建腿，贴合
// 本项目 s2v 聚合脚本 CI 模型（见 NEEDS-DEP-task-1.3 选型说明）。
func openAPIDoc() *openapi3.T {
	getOp := func(summary string) *openapi3.PathItem {
		responses := openapi3.NewResponses()
		responses.Set("200", &openapi3.ResponseRef{
			Value: openapi3.NewResponse().WithDescription("OK"),
		})
		return &openapi3.PathItem{
			Get: &openapi3.Operation{
				Summary:   summary,
				Responses: responses,
			},
		}
	}

	doc := &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       "ContextForge Console API",
			Version:     "0.1.0",
			Description: "ContextForge Console BFF（Phase 1 骨架）。经 coreadapter 唯一边界访问 Core（ADR-001 D1）；对前端 REST + OpenAPI 契约（ADR-004 D4）。",
		},
		Paths: openapi3.NewPaths(),
	}
	doc.Paths.Set("/healthz", getOp("存活/就绪探针 — 返回 console-api 健康状态"))
	doc.Paths.Set("/openapi.json", getOp("本服务 OpenAPI 3.0 契约文档"))
	doc.Paths.Set("/api/v1/health/core", getOp("经 coreadapter(Mock) 取 Core 健康 — 证明 console-web→console-api→coreadapter→(Mock)Core 空链路"))
	return doc
}

// openAPIJSON 构建 + 自校验 OpenAPI 3.0 文档并返回 JSON 序列化（AC2）。
// 自校验保证暴露的契约恒为合法 OpenAPI 3 文档（与 TEST-1.3.2 的
// kin-openapi LoadFromData+Validate 强断言一致）。
func openAPIJSON() ([]byte, error) {
	doc := openAPIDoc()
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("openapi doc invalid: %w", err)
	}
	return doc.MarshalJSON()
}
