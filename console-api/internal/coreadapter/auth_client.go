// Package coreadapter — task-7.1 §5.3 client 凭证注入。
//
// PRD §Open Questions "Core 连接认证方式" 收口：v1.0 默认 trusted-network
// 模式（无 auth + bind 127.0.0.1）；token-based 可选（env CONSOLE_API_CORE_AUTH_MODE=
// token + CONSOLE_API_CORE_AUTH_TOKEN）；mTLS 留 v1.x（接口位预留，cfg 字段已有
// 但 newAuthInjector 不返实现）。
package coreadapter

import "net/http"

// authInjector 是 HTTPAdapter / GRPCAdapter 注入 client 凭证的统一接口。
// HTTP 经 Header；gRPC 经 metadata（v1.x 实现）。
type authInjector interface {
	inject(req *http.Request)
}

// newAuthInjector 按 cfg.AuthMode 返对应实现。
func newAuthInjector(cfg *Config) authInjector {
	if cfg == nil {
		return noopAuth{}
	}
	switch cfg.AuthMode {
	case "token":
		if cfg.AuthToken == "" {
			return noopAuth{}
		}
		return tokenAuth{token: cfg.AuthToken}
	case "mtls":
		// v1.x：mTLS 经 *tls.Config 注入 http.Transport，不走 header；本 injector 无操作
		return noopAuth{}
	case "trusted-network", "":
		return noopAuth{}
	}
	return noopAuth{}
}

// noopAuth — trusted-network 模式不注入凭证。
type noopAuth struct{}

func (noopAuth) inject(_ *http.Request) {}

// tokenAuth — Authorization: Bearer <token> header 注入。
type tokenAuth struct{ token string }

func (t tokenAuth) inject(req *http.Request) {
	if t.token == "" {
		return
	}
	req.Header.Set("Authorization", "Bearer "+t.token)
}
