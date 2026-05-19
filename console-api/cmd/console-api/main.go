// Command console-api 启动 ContextForge Console BFF（task-1.3 §5.3）。
//
// Phase 1 注入 coreadapter.MockAdapter（ADR-006 D6：无真实 Core 时的并行开发
// 替身；真实 HTTP/gRPC/CLI Adapter 见 task-7.1）。BFF 仅编排，所有 Core 访问
// 经 coreadapter 唯一边界（ADR-001 D1）。
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/httpapi"
)

func main() {
	router := httpapi.NewRouter(coreadapter.NewMockAdapter())

	// 默认 :8080，env CONSOLE_API_ADDR 可覆盖（task-1.3 §5.3）。
	addr := os.Getenv("CONSOLE_API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// 显式 http.Server + ReadHeaderTimeout：避免 Slowloris 慢头攻击
	// （ADR-005 secure-by-default；gin engine.Run 默认无超时）。
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("console-api listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("console-api server error: %v", err)
	}
}
