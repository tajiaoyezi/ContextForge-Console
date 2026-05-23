// Command console-api 启动 ContextForge Console BFF（task-1.3 §5.3 + task-2.1 §5.3）。
//
// Phase 1 注入 coreadapter.MockAdapter（ADR-006 D6：无真实 Core 时的并行开发
// 替身；真实 HTTP/gRPC/CLI Adapter 见 task-7.1）。BFF 仅编排，所有 Core 访问
// 经 coreadapter 唯一边界（ADR-001 D1）。
//
// task-2.1 启动序（ADR-005 D5 secure-by-default）：
//  1. security.LoadConfig — 从 env 加载安全配置 + 非 localhost stderr 警告
//  2. security.EnsureToken — 首启 crypto/rand 生成 + 0600 持久化 + stdout 一次性
//     访问链接；后续启动从文件读
//  3. httpapi.NewRouter — 注入 cfg + token 装配 CORS → Auth → Readonly 中间件链
//  4. http.Server{Addr: cfg.BindAddr} — 启动监听；前置打印 "listening on <addr>"
//     以便 phase-2 §6 smoke 跨平台 grep 验证绑定地址
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/httpapi"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

func main() {
	cfg, err := security.LoadConfig()
	if err != nil {
		log.Fatalf("security.LoadConfig: %v", err)
	}

	token, _, err := security.EnsureToken(cfg)
	if err != nil {
		log.Fatalf("security.EnsureToken: %v", err)
	}

	router := httpapi.NewRouter(coreadapter.NewMockAdapter(), cfg, token)

	// 显式 http.Server + ReadHeaderTimeout：避免 Slowloris 慢头攻击
	// （ADR-005 secure-by-default；gin engine.Run 默认无超时）。
	srv := &http.Server{
		Addr:              cfg.BindAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// phase-2 §6 端到端 smoke 依赖此日志（grep "listening on 127.0.0.1:8080"
	// 跨平台无差异；2>&1 | tee 把 log.Printf 的 stderr 合到 smoke 日志文件）。
	log.Printf("console-api listening on %s", cfg.BindAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("console-api server error: %v", err)
	}
}
