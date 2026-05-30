// Command console-api 启动 ContextForge Console BFF（task-1.3 §5.3 + task-2.1
// §5.3 + task-2.2 §5.3 + task-3.1 §5.3 + task-3.2 §5.3 + task-5.1 §5.3）。
//
// Phase 1 注入 coreadapter.MockAdapter（ADR-006 D6：无真实 Core 时的并行开发
// 替身；真实 HTTP/gRPC/CLI Adapter 见 task-7.1）。BFF 仅编排，所有 Core 访问
// 经 coreadapter 唯一边界（ADR-001 D1）。
//
// task-2.1 启动序（ADR-005 D5 secure-by-default）：
//  1. security.LoadConfig — 从 env 加载安全配置 + 非 localhost stderr 警告
//  2. security.EnsureToken — 首启 crypto/rand 生成 + 0600 持久化 + stdout 一次性
//     访问链接；后续启动从文件读
//
// task-2.2 装配（ADR-004 D4 SSE + R1/R5 健康检查）：
//  3. ctx, cancel := context.WithCancel(context.Background())
//  4. observability.NewHub(ctx) — SSE broadcaster + 10s mock-heartbeat ticker
//  5. observability.NewHealthProbe(adapter, 10s, 3) — 周期探针缓存 HealthState
//  6. go probe.Run(ctx) — 后台 goroutine 跑探针主循环
//
// task-3.1 装配（ADR-003 D3 PG + R5 任务编排）：
//  7. jobs.LoadConfig — env 加载 ReconcileInterval/HeartbeatTTL（默认 30s/60s）
//  8. store.NewInMemoryJobsStore — v1.0 进程内单例 fallback（task-1.4 PG pool
//     暴露后切 pgxJobsStore v1.x；migration 0002_jobs.{up,down}.sql 已就位）
//  9. jobs.NewService(adapter, store, hub, cfg) — 编排服务
//  10. jobs.NewReconciler(svc) — 后台对账 + 心跳 TTL
//  11. go reconciler.Run(ctx) — 后台 goroutine 跑 reconcile loop
//
// task-5.1 装配（D5 二次确认 + D3 schema_version）：
//  12. store.NewInMemoryMemoryOpsStore — v1.0 进程内单例 fallback（task-1.4 PG
//      pool 暴露后切 pgxMemoryOpsStore v1.x；migration 0003_memory_ops.{up,down}.sql
//      已就位）
//  13. memory.NewService(adapter, memOpsStore, hub) — memory 治理服务（list /
//      get / pin / deprecate / soft-delete / history；deprecate / soft-delete
//      handler 挂 ConfirmMiddleware 双因子；schema_version="v1" 显式注入）
//
// 装配尾（task-1.3 同款）：
//  14. httpapi.NewRouter — 注入 adapter/cfg/token/hub/probe/jobsSvc/memSvc 装配中间件链 + 路由
//  15. http.Server{Addr: cfg.BindAddr} — 启动监听；前置打印 "listening on <addr>"
//      以便 phase-2/3 §6 smoke 跨平台 grep 验证绑定地址
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/eval"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/httpapi"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/jobs"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/memory"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// runHealthz 是 distroless 容器内 HEALTHCHECK 用的 self-probe — distroless image 无
// wget/curl/sh，docker-compose.yml HEALTHCHECK 直接 exec 同一 binary 走此分支命中
// /healthz。BindAddr 中的 0.0.0.0 替换为 127.0.0.1 做本机回环探测。
func runHealthz() int {
	addr := os.Getenv("CONSOLE_API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	addr = strings.Replace(addr, "0.0.0.0", "127.0.0.1", 1)
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		log.Printf("healthz: %v", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("healthz: status %d", resp.StatusCode)
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthz" {
		os.Exit(runHealthz())
	}
	cfg, err := security.LoadConfig()
	if err != nil {
		log.Fatalf("security.LoadConfig: %v", err)
	}

	token, _, err := security.EnsureToken(cfg)
	if err != nil {
		log.Fatalf("security.EnsureToken: %v", err)
	}

	// task-7.1 §5.3 装配：经 NewCoreAdapter(coreCfg) 工厂按 env
	// CONSOLE_API_CORE_MODE 选 mock / http / grpc / cli adapter（D8 四 adapter
	// 形态切换点）；默认 mock 保 v1.0 默认行为不破（feature 模块零感切换）。
	coreCfg, err := coreadapter.LoadConfig()
	if err != nil {
		log.Fatalf("coreadapter.LoadConfig: %v", err)
	}
	adapter, err := coreadapter.NewCoreAdapter(coreCfg)
	if err != nil {
		log.Fatalf("coreadapter.NewCoreAdapter (mode=%s): %v", coreCfg.Mode, err)
	}

	// task-2.2 §5.3 装配：ctx 生命周期管理 SSE Hub + Health Probe 两个 goroutine。
	// 进程退出时 cancel → hub ticker 停 + 清理订阅者 client.Done，probe.Run 退出。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx)
	probe := observability.NewHealthProbe(adapter, 10*time.Second, 3)
	go probe.Run(ctx)

	// task-3.3 (issue #43)：mock 模式下给 MockAdapter 注入 hub（作 EventPublisher）+ 应用级 ctx，
	// 使 TriggerIndex 后台模拟 parse/chunk/embed/index 阶段进度经 SSE 推送（phase-3 §6 AC-P3-5）。
	// 真 HTTP/gRPC adapter 进度来自 daemon 事件流（留 task-7.2），类型断言只命中 mock。
	if mock, ok := adapter.(*coreadapter.MockAdapter); ok {
		// task-3.5：间隔经 CONSOLE_API_MOCK_PROGRESS_INTERVAL env 可配；0（未设）→ 默认 ~2s
		// （落在 phase-3 §6 smoke 的 25s SSE 窗口）。
		mock.SetProgressPublisher(hub, ctx, coreCfg.MockProgressInterval)
	}

	// task-3.1 §5.3 装配：jobs 编排服务 + 后台 reconciler。
	// task-3.4 (issue #41)：JobsStore backend 经 CONSOLE_API_JOBS_STORE env 选 —— 默认 InMemory
	// （out-of-box 零 PG，不破 phase-3 mock smoke）；=pg 切 PgJobsStore（DATABASE_URL + 全量
	// migration.Up 0001→latest，task-1.6 修 collision 后可标准 Up）；PG 不可达 fail-fast（显式 opt-in 不静默回退）。
	jobsCfg, err := jobs.LoadConfig()
	if err != nil {
		log.Fatalf("jobs.LoadConfig: %v", err)
	}
	jobsStore, jobsStoreCleanup, err := store.SelectJobsStore(ctx, os.Getenv("CONSOLE_API_JOBS_STORE"), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("store.SelectJobsStore: %v", err)
	}
	defer jobsStoreCleanup()
	jobsSvc := jobs.NewService(adapter, jobsStore, hub, jobsCfg)
	reconciler := jobs.NewReconciler(jobsSvc)
	go reconciler.Run(ctx)

	// task-5.1 §5.3 装配：memory 治理服务 + MemoryOpsStore。
	// task-5.2 (ADR-003 D3)：MemoryOpsStore backend 经 CONSOLE_API_MEMORY_OPS_STORE env 选 —— 默认 InMemory
	// （out-of-box 零 PG，不破 phase-5 mock smoke）；=pg 切 PgMemoryOpsStore（DATABASE_URL + 全量
	// migration.Up 0001→latest）；PG 不可达 fail-fast（显式 opt-in 不静默回退）。per-store env（独立于 jobs）。
	memOpsStore, memOpsStoreCleanup, err := store.SelectMemoryOpsStore(ctx, os.Getenv("CONSOLE_API_MEMORY_OPS_STORE"), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("store.SelectMemoryOpsStore: %v", err)
	}
	defer memOpsStoreCleanup()
	memSvc := memory.NewService(adapter, memOpsStore, hub)

	// task-6.1 §5.3 装配：eval 编排服务 + EvalRunsStore。
	// trigger 是写操作（受 ReadonlyMiddleware 拦截）；不挂 ConfirmMiddleware（非破坏性）。
	// task-6.2 (ADR-003 D3)：EvalRunsStore backend 经 CONSOLE_API_EVAL_RUNS_STORE env 选 —— 默认 InMemory
	// （out-of-box 零 PG，不破 phase-6 mock smoke）；=pg 切 PgEvalRunsStore（DATABASE_URL + 全量
	// migration.Up 0001→latest）；PG 不可达 fail-fast（显式 opt-in 不静默回退）。per-store env（独立于 jobs / memory_ops）。
	evalCfg, err := eval.LoadConfig()
	if err != nil {
		log.Fatalf("eval.LoadConfig: %v", err)
	}
	evalRunsStore, evalRunsStoreCleanup, err := store.SelectEvalRunsStore(ctx, os.Getenv("CONSOLE_API_EVAL_RUNS_STORE"), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("store.SelectEvalRunsStore: %v", err)
	}
	defer evalRunsStoreCleanup()
	evalSvc := eval.NewService(adapter, evalRunsStore, hub, evalCfg)

	// task-7.2 §5.3 装配：observability Aggregator + AdapterIngestor 后台 goroutine
	//   - Aggregator 订阅 Hub → 5 链路 rolling buffer (env CONSOLE_API_OBS_AGG_*)
	//   - AdapterIngestor 调 adapter.StreamObservability → 注入 Hub（指数退避重连）
	aggCfg, err := observability.LoadAggConfig()
	if err != nil {
		log.Fatalf("observability.LoadAggConfig: %v", err)
	}
	aggregator := observability.NewAggregator(hub, aggCfg)
	go aggregator.Run(ctx)
	ingestor := observability.NewAdapterIngestor(adapter, hub)
	go ingestor.Run(ctx)

	router := httpapi.NewRouter(adapter, cfg, token, hub, probe, jobsSvc, memSvc, evalSvc, aggregator)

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
