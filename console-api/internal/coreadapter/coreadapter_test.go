package coreadapter

import (
	"context"
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// modulePrefix —— 本契约模块自有前缀；AC3 import 白名单允许 stdlib 与本前缀。
const modulePrefix = "github.com/tajiaoyezi/ContextForge-Console/console-api"

// metaTag —— FieldAvailability 元字段 json tag，AC1 严格对齐时排除（非 PRD 业务字段）。
const metaTag = "field_availability"

// jsonTagSet 反射收集 struct 的 json tag 集合（split 逗号取首段，跳过 "-"/空）。
func jsonTagSet(t *testing.T, v any) map[string]bool {
	t.Helper()
	rt := reflect.TypeOf(v)
	if rt.Kind() != reflect.Struct {
		t.Fatalf("jsonTagSet: 期望 struct，得到 %s", rt.Kind())
	}
	set := map[string]bool{}
	for i := 0; i < rt.NumField(); i++ {
		name := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		set[name] = true
	}
	return set
}

// taggedFieldNonZero 报告 json tag 对应字段是否非零（验证 Mock 返回了实数据）。
func taggedFieldNonZero(t *testing.T, v any, tag string) bool {
	t.Helper()
	rv := reflect.ValueOf(v)
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		if strings.Split(rt.Field(i).Tag.Get("json"), ",")[0] == tag {
			return !rv.Field(i).IsZero()
		}
	}
	t.Fatalf("taggedFieldNonZero: 未找到 json tag %q（%s）", tag, rt.Name())
	return false
}

// assertMustHave 校验 obj 的 json tag 集合 == want ∪ {field_availability}（PRD
// §字段分级「严格对齐 must-have」：既不缺 must-have，也不夹带未声明业务字段）。
func assertMustHave(t *testing.T, objName string, obj any, want []string) {
	t.Helper()
	got := jsonTagSet(t, obj)
	for _, f := range want {
		if !got[f] {
			t.Errorf("%s 缺 must-have 字段 %q（PRD §Technical Approach）", objName, f)
		}
	}
	allowed := map[string]bool{metaTag: true}
	for _, f := range want {
		allowed[f] = true
	}
	for g := range got {
		if !allowed[g] {
			t.Errorf("%s 夹带未声明字段 %q（非 PRD must-have，违反「严格对齐」）", objName, g)
		}
	}
}

// scanPkgImports 解析目录下非 _test.go 文件的 import 路径（AC3 边界守门用）。
func scanPkgImports(t *testing.T, dir string) map[string][]string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("scanPkgImports: 读目录 %s 失败: %v", dir, err)
	}
	out := map[string][]string{}
	fset := token.NewFileSet()
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ImportsOnly)
		if perr != nil {
			t.Fatalf("scanPkgImports: 解析 %s 失败: %v", n, perr)
		}
		for _, imp := range f.Imports {
			out[n] = append(out[n], strings.Trim(imp.Path.Value, `"`))
		}
	}
	return out
}

// isStdlibImport：stdlib 首段不含 "."（"context"/"encoding/json" 真；
// "github.com/..." 假）。
func isStdlibImport(path string) bool {
	seg := path
	if i := strings.Index(path, "/"); i >= 0 {
		seg = path[:i]
	}
	return !strings.Contains(seg, ".")
}

// pkgDirs 经 runtime.Caller 定位本包目录与 contractv1 子包目录（go test ./... 下稳定）。
func pkgDirs(t *testing.T) (coreDir, contractDir string) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("pkgDirs: runtime.Caller 失败")
	}
	coreDir = filepath.Dir(thisFile)
	return coreDir, filepath.Join(coreDir, "contractv1")
}

// ---- TEST-1.2.1 / SCEN-1.2.1 / AC1：Contract v1 接口覆盖 10 对象 must-have 字段 ----

func TestContractV1MustHaveFields(t *testing.T) {
	// SCEN-1.2.1 / AC1
	t.Run("TEST-1.2.1: 10 个 Contract v1 对象严格对齐 PRD must-have 字段", func(t *testing.T) {
		assertMustHave(t, "Workspace", contractv1.Workspace{},
			[]string{"workspace_id", "name", "root_path", "status", "config_snapshot", "created_at", "updated_at"})
		assertMustHave(t, "IndexJob", contractv1.IndexJob{},
			[]string{"job_id", "workspace_id", "trigger_source", "status", "stage", "processed_files", "total_files", "failed_files", "skipped_files", "error_message", "started_at", "finished_at", "last_heartbeat_at"})
		assertMustHave(t, "SearchRequest", contractv1.SearchRequest{},
			[]string{"query", "workspace_id", "agent_scope", "retrieval_method", "top_k", "config_snapshot"})
		assertMustHave(t, "SearchResult", contractv1.SearchResult{},
			[]string{"result_id", "query_id", "workspace_id", "source_file_path", "source_file_type", "chunk_id", "chunk_text_preview", "line_start", "line_end", "score", "rank_before_rerank", "rank_after_rerank", "retrieval_method", "reason", "citation"})
		assertMustHave(t, "RetrievalTrace", contractv1.RetrievalTrace{},
			[]string{"trace_id", "query", "expanded_query", "candidate_generation_steps", "lexical_candidates_count", "vector_candidates_count", "rerank_steps", "scope_filter_result", "final_context_count"})
		assertMustHave(t, "SourceChunk", contractv1.SourceChunk{},
			[]string{"chunk_id", "workspace_id", "source_file_path", "line_start", "line_end", "chunk_text_preview", "chunk_offset_start", "chunk_offset_end", "redaction_status"})
		assertMustHave(t, "Citation", contractv1.Citation{},
			[]string{"citation_id", "source_file_path", "chunk_id", "line_start", "line_end", "confidence"})
		assertMustHave(t, "MemoryItem", contractv1.MemoryItem{},
			// is_pinned 系 ADR-022 D1 add-only 扩展（v0.10+ 真正落值；v0.9 及更早 unmarshal fallback false）。
			[]string{"memory_id", "agent_scope", "content_preview", "source_type", "source_ref", "created_at", "updated_at", "hit_count", "status", "is_pinned"})
		// task-6.1 v5 prereq：加 status 字段（running/succeeded/failed/cancelled）— PRD
		// §Technical Approach EvalRun must-have 字段在 task-6.1 §3 / §5.3 明确列入
		assertMustHave(t, "EvalRun", contractv1.EvalRun{},
			[]string{"eval_run_id", "workspace_id", "status", "config_snapshot", "started_at", "finished_at", "metrics", "case_results", "schema_version"})
		assertMustHave(t, "ObservabilityEvent", contractv1.ObservabilityEvent{},
			[]string{"event_id", "event_type", "severity", "source", "message", "timestamp", "trace_id", "job_id"})
	})
}

// ---- TEST-1.2.2 / SCEN-1.2.2 / AC2：Mock 返回 workspace/search/memory/eval 确定性假数据 ----

func TestMockReturnsDeterministicFakeData(t *testing.T) {
	// SCEN-1.2.2 / AC2
	t.Run("TEST-1.2.2: Mock workspace/search/memory/eval 假数据确定且字段非零", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()

		// workspace
		w1, e1 := a.GetWorkspace(ctx, "ws-1")
		w2, e2 := a.GetWorkspace(ctx, "ws-1")
		if e1 != nil || e2 != nil {
			t.Fatalf("GetWorkspace 不应返回错误: %v / %v", e1, e2)
		}
		if !reflect.DeepEqual(w1, w2) {
			t.Errorf("GetWorkspace 非确定性：两次结果不一致")
		}
		if !taggedFieldNonZero(t, w1, "workspace_id") {
			t.Errorf("GetWorkspace 返回空 workspace_id（假数据未填）")
		}
		ws, ew := a.ListWorkspaces(ctx)
		ws2, _ := a.ListWorkspaces(ctx)
		if ew != nil || len(ws) == 0 {
			t.Fatalf("ListWorkspaces 应返回非空确定性列表，err=%v len=%d", ew, len(ws))
		}
		if !reflect.DeepEqual(ws, ws2) {
			t.Errorf("ListWorkspaces 非确定性")
		}

		// search
		sr1, tr1, es1 := a.Search(ctx, contractv1.SearchRequest{})
		sr2, tr2, es2 := a.Search(ctx, contractv1.SearchRequest{})
		if es1 != nil || es2 != nil {
			t.Fatalf("Search 不应返回错误: %v / %v", es1, es2)
		}
		if !reflect.DeepEqual(sr1, sr2) || !reflect.DeepEqual(tr1, tr2) {
			t.Errorf("Search 非确定性")
		}
		if !taggedFieldNonZero(t, sr1, "result_id") {
			t.Errorf("Search 返回空 result_id（假数据未填）")
		}

		// memory
		m1, em1 := a.ListMemory(ctx, contractv1.AgentScope{})
		m2, em2 := a.ListMemory(ctx, contractv1.AgentScope{})
		if em1 != nil || em2 != nil || len(m1) == 0 {
			t.Fatalf("ListMemory 应返回非空确定性列表，err=%v/%v len=%d", em1, em2, len(m1))
		}
		if !reflect.DeepEqual(m1, m2) {
			t.Errorf("ListMemory 非确定性")
		}
		if !taggedFieldNonZero(t, m1[0], "memory_id") {
			t.Errorf("ListMemory 返回空 memory_id（假数据未填）")
		}

		// eval
		er1, ee1 := a.GetEvalRun(ctx, "eval-1")
		er2, ee2 := a.GetEvalRun(ctx, "eval-1")
		if ee1 != nil || ee2 != nil {
			t.Fatalf("GetEvalRun 不应返回错误: %v / %v", ee1, ee2)
		}
		if !reflect.DeepEqual(er1, er2) {
			t.Errorf("GetEvalRun 非确定性")
		}
		if !taggedFieldNonZero(t, er1, "eval_run_id") {
			t.Errorf("GetEvalRun 返回空 eval_run_id（假数据未填）")
		}
	})
}

// ---- TEST-1.2.3 / SCEN-1.2.3 / AC3：coreadapter 是唯一边界，feature 无法绕过 ----

func TestSingleBoundaryNoBypass(t *testing.T) {
	// SCEN-1.2.3 / AC3
	t.Run("TEST-1.2.3: Mock 只能作为 CoreAdapter 消费 + 边界包零 Core 内部依赖", func(t *testing.T) {
		// (a) Mock 仅能作为唯一边界接口被消费（运行期 conformance）。
		var anyMock any = NewMockAdapter()
		if _, ok := anyMock.(CoreAdapter); !ok {
			t.Errorf("MockAdapter 未实现 CoreAdapter —— 边界接口不成立")
		}

		// (b) feature 只经接口取契约数据（边界确实供数 → 无需也无从直连 Core 内部）。
		var a CoreAdapter = NewMockAdapter()
		ws, err := a.GetWorkspace(context.Background(), "ws-1")
		if err != nil {
			t.Fatalf("经唯一边界取 Workspace 失败（feature 将被迫绕过）: %v", err)
		}
		if !taggedFieldNonZero(t, ws, "workspace_id") {
			t.Errorf("边界返回空契约数据")
		}

		// (c) coreadapter / contractv1 仅依赖 stdlib + 本模块，绝无真实 Core SDK /
		//     Core 内部包 import（D1 / §5.2 —— 机械守门，杜绝旁路直连）。
		coreDir, contractDir := pkgDirs(t)
		for _, dir := range []string{coreDir, contractDir} {
			for file, imps := range scanPkgImports(t, dir) {
				for _, p := range imps {
					if isStdlibImport(p) || strings.HasPrefix(p, modulePrefix) {
						continue
					}
					t.Errorf("%s import 非白名单包 %q（疑似绕过边界直连 Core / 第三方，违反 D1）", file, p)
				}
			}
		}
	})
}

// ---- TEST-1.2.4 / SCEN-1.2.4 / AC4：可显式表达 must-have 字段缺失 ----

func TestMissingMustHaveExpressible(t *testing.T) {
	// SCEN-1.2.4 / AC4
	t.Run("TEST-1.2.4: FieldAvailability + CoreHealth 可表达「Core 未提供必需字段」", func(t *testing.T) {
		// 缺失语义可显式表达，非静默零值。
		miss := contractv1.FieldAvailability{Object: "Workspace", Missing: []string{"config_snapshot"}}
		if miss.Complete() {
			t.Errorf("含缺失字段时 Complete() 应为 false")
		}
		if !miss.IsMissing("config_snapshot") {
			t.Errorf("IsMissing(config_snapshot) 应为 true")
		}
		if miss.IsMissing("name") {
			t.Errorf("IsMissing(name) 应为 false（未声明缺失）")
		}
		full := contractv1.FieldAvailability{Object: "Workspace"}
		if !full.Complete() {
			t.Errorf("无缺失字段时 Complete() 应为 true")
		}

		// CoreHealth 聚合缺失 → 诊断页可提示「Core 未提供必需字段」。
		degraded := contractv1.CoreHealth{
			MissingMustHaveFields: []contractv1.FieldAvailability{
				{Object: "SearchResult", Missing: []string{"citation"}},
			},
		}
		if !degraded.HasMissingMustHaveFields() {
			t.Errorf("含缺失聚合时 HasMissingMustHaveFields() 应为 true")
		}

		// Mock（确定性完整假数据）健康检查：无缺失。
		h, err := NewMockAdapter().Health(context.Background())
		if err != nil {
			t.Fatalf("Health 不应返回错误: %v", err)
		}
		if h.HasMissingMustHaveFields() {
			t.Errorf("Mock 提供完整 must-have，HasMissingMustHaveFields() 应为 false")
		}
	})
}

// ---- TEST-1.2.5 / SCEN-1.2.5 / AC5：Contract 显式带版本标识 v1 ----

func TestContractExplicitVersion(t *testing.T) {
	// SCEN-1.2.5 / AC5
	t.Run("TEST-1.2.5: contractv1.ContractVersion / 接口 / CoreHealth 均显式 v1", func(t *testing.T) {
		if contractv1.ContractVersion != "v1" {
			t.Errorf("contractv1.ContractVersion = %q，期望 \"v1\"（ADR-008 D8）", contractv1.ContractVersion)
		}
		a := NewMockAdapter()
		if a.ContractVersion() != "v1" {
			t.Errorf("MockAdapter.ContractVersion() = %q，期望 \"v1\"", a.ContractVersion())
		}
		h, err := a.Health(context.Background())
		if err != nil {
			t.Fatalf("Health 不应返回错误: %v", err)
		}
		if h.ContractVersion != "v1" {
			t.Errorf("CoreHealth.ContractVersion = %q，期望 \"v1\"", h.ContractVersion)
		}
	})
}

// ---- TEST-1.2-v2.1 / SCEN-1.2-v2.1: TriggerIndex 返回新 IndexJob status="queued" ----

func TestTriggerIndex(t *testing.T) {
	t.Run("TEST-1.2-v2.1: TriggerIndex 返回新 IndexJob (must-have 字段全 / status=queued)", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		job, err := a.TriggerIndex(ctx, "ws-1")
		if err != nil {
			t.Fatalf("TriggerIndex 不应返回错误: %v", err)
		}
		if job.JobID == "" {
			t.Errorf("TriggerIndex 返回空 job_id")
		}
		if job.WorkspaceID != "ws-1" {
			t.Errorf("TriggerIndex workspace_id = %q，期望 \"ws-1\"", job.WorkspaceID)
		}
		if job.Status != "queued" {
			t.Errorf("TriggerIndex status = %q，期望 \"queued\"", job.Status)
		}
		if job.TriggerSource == "" {
			t.Errorf("TriggerIndex trigger_source 为空")
		}
		if job.StartedAt == nil {
			t.Errorf("TriggerIndex started_at 为 nil")
		}
		if job.LastHeartbeatAt == nil {
			t.Errorf("TriggerIndex last_heartbeat_at 为 nil")
		}
	})
}

// ---- TEST-1.2-v2.2 / SCEN-1.2-v2.2: CancelIndex 改 mock state ----

func TestCancelIndex(t *testing.T) {
	t.Run("TEST-1.2-v2.2: CancelIndex 后 job status 变 cancelled；重复 cancel 返 error", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		job, err := a.TriggerIndex(ctx, "ws-1")
		if err != nil {
			t.Fatalf("TriggerIndex 失败: %v", err)
		}
		if err := a.CancelIndex(ctx, job.JobID); err != nil {
			t.Fatalf("CancelIndex 不应返回错误: %v", err)
		}
		cancelled, err := a.GetIndexJob(ctx, job.JobID)
		if err != nil {
			t.Fatalf("GetIndexJob 失败: %v", err)
		}
		if cancelled.Status != "cancelled" {
			t.Errorf("CancelIndex 后 status = %q，期望 \"cancelled\"", cancelled.Status)
		}
		if err := a.CancelIndex(ctx, job.JobID); err == nil {
			t.Errorf("重复 cancel 已 cancelled 任务应返 error，但得到 nil")
		}
	})
}

// ---- TEST-1.2-v2.3 / SCEN-1.2-v2.3: ListActiveIndexJobs filter 终态 ----

func TestListActiveIndexJobs(t *testing.T) {
	t.Run("TEST-1.2-v2.3: ListActiveIndexJobs 只返回 queued/running，不含终态", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		active, err := a.ListActiveIndexJobs(ctx)
		if err != nil {
			t.Fatalf("ListActiveIndexJobs 不应返回错误: %v", err)
		}
		if len(active) != 0 {
			t.Errorf("初始 active 应为空，得到 %d 个", len(active))
		}
		j1, _ := a.TriggerIndex(ctx, "ws-1")
		j2, _ := a.TriggerIndex(ctx, "ws-2")
		active, _ = a.ListActiveIndexJobs(ctx)
		if len(active) != 2 {
			t.Errorf("Trigger 2 个后 active 应为 2，得到 %d 个", len(active))
		}
		a.CancelIndex(ctx, j1.JobID)
		active, _ = a.ListActiveIndexJobs(ctx)
		if len(active) != 1 {
			t.Errorf("Cancel 1 个后 active 应为 1，得到 %d 个", len(active))
		}
		if active[0].JobID != j2.JobID {
			t.Errorf("剩余 active job_id = %q，期望 %q", active[0].JobID, j2.JobID)
		}
	})
}

// ---- TEST-1.2-v2.4 / SCEN-1.2-v2.4: CreateWorkspace 返回完整 Workspace ----

func TestCreateWorkspace(t *testing.T) {
	t.Run("TEST-1.2-v2.4: CreateWorkspace 返回 must-have 7 字段全 + config_snapshot 含 allowlist/denylist", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		ws, err := a.CreateWorkspace(ctx, contractv1.WorkspaceCreate{
			Name:      "x",
			RootPath:  "/tmp/x",
			Allowlist: []string{"**/*.md"},
			Denylist:  []string{"**/.git/**"},
		})
		if err != nil {
			t.Fatalf("CreateWorkspace 不应返回错误: %v", err)
		}
		if ws.WorkspaceID == "" {
			t.Errorf("CreateWorkspace 返回空 workspace_id")
		}
		if ws.Name != "x" {
			t.Errorf("CreateWorkspace name = %q，期望 \"x\"", ws.Name)
		}
		if ws.RootPath != "/tmp/x" {
			t.Errorf("CreateWorkspace root_path = %q，期望 \"/tmp/x\"", ws.RootPath)
		}
		if ws.Status != "ready" {
			t.Errorf("CreateWorkspace status = %q，期望 \"ready\"", ws.Status)
		}
		var cfg struct {
			Allowlist []string `json:"allowlist"`
			Denylist  []string `json:"denylist"`
		}
		if err := json.Unmarshal(ws.ConfigSnapshot, &cfg); err != nil {
			t.Fatalf("ConfigSnapshot 无法解析: %v", err)
		}
		if len(cfg.Allowlist) != 1 || cfg.Allowlist[0] != "**/*.md" {
			t.Errorf("ConfigSnapshot allowlist = %v，期望 [\"**/*.md\"]", cfg.Allowlist)
		}
		if len(cfg.Denylist) != 1 || cfg.Denylist[0] != "**/.git/**" {
			t.Errorf("ConfigSnapshot denylist = %v，期望 [\"**/.git/**\"]", cfg.Denylist)
		}
	})
}

// ---- TEST-1.2-v2.5 / SCEN-1.2-v2.5: UpdateConfigWorkspace 仅改 config_snapshot ----

func TestUpdateConfigWorkspace(t *testing.T) {
	t.Run("TEST-1.2-v2.5: UpdateConfigWorkspace 仅改 allowlist/denylist，不动 name/root_path/status", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		ws, _ := a.CreateWorkspace(ctx, contractv1.WorkspaceCreate{
			Name:      "x",
			RootPath:  "/tmp/x",
			Allowlist: []string{"**/*.md"},
			Denylist:  []string{"**/.git/**"},
		})
		updated, err := a.UpdateConfigWorkspace(ctx, ws.WorkspaceID, []string{"new"}, []string{"new-deny"})
		if err != nil {
			t.Fatalf("UpdateConfigWorkspace 不应返回错误: %v", err)
		}
		if updated.Name != "x" {
			t.Errorf("UpdateConfigWorkspace 不应改 name，得到 %q", updated.Name)
		}
		if updated.RootPath != "/tmp/x" {
			t.Errorf("UpdateConfigWorkspace 不应改 root_path，得到 %q", updated.RootPath)
		}
		if updated.Status != "ready" {
			t.Errorf("UpdateConfigWorkspace 不应改 status，得到 %q", updated.Status)
		}
		var cfg struct {
			Allowlist []string `json:"allowlist"`
			Denylist  []string `json:"denylist"`
		}
		if err := json.Unmarshal(updated.ConfigSnapshot, &cfg); err != nil {
			t.Fatalf("ConfigSnapshot 无法解析: %v", err)
		}
		if len(cfg.Allowlist) != 1 || cfg.Allowlist[0] != "new" {
			t.Errorf("ConfigSnapshot allowlist = %v，期望 [\"new\"]", cfg.Allowlist)
		}
		if len(cfg.Denylist) != 1 || cfg.Denylist[0] != "new-deny" {
			t.Errorf("ConfigSnapshot denylist = %v，期望 [\"new-deny\"]", cfg.Denylist)
		}
	})
}

// ---- TEST-1.2-v3.1 / SCEN-1.2-v3.1: GetMemory 返回完整 MemoryItem 且确定性 ----

func TestGetMemory(t *testing.T) {
	t.Run("TEST-1.2-v3.1: GetMemory 返 MemoryItem must-have 9 字段全 + 两次调用确定性", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		mem1, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 不应返回错误: %v", err)
		}
		mem2, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 第二次不应返回错误: %v", err)
		}
		if !reflect.DeepEqual(mem1, mem2) {
			t.Errorf("GetMemory 非确定性：两次结果不一致")
		}
		// must-have 9 字段全非零
		if mem1.MemoryID == "" {
			t.Errorf("GetMemory 返回空 memory_id")
		}
		if mem1.AgentScope == "" {
			t.Errorf("GetMemory 返回空 agent_scope")
		}
		if mem1.SourceType == "" {
			t.Errorf("GetMemory 返回空 source_type")
		}
		if mem1.SourceRef == "" {
			t.Errorf("GetMemory 返回空 source_ref")
		}
		if mem1.Status == "" {
			t.Errorf("GetMemory 返回空 status")
		}
		if mem1.CreatedAt.IsZero() {
			t.Errorf("GetMemory 返回零值 created_at")
		}
		if mem1.UpdatedAt.IsZero() {
			t.Errorf("GetMemory 返回零值 updated_at")
		}
		if mem1.ContentPreview == "" {
			t.Errorf("GetMemory 返回空 content_preview")
		}
		// hit_count 是 int（含 0 也合法 — 仅校验类型与读取不 panic）
		_ = mem1.HitCount
		// 不存在的 memory 返 error
		if _, err := a.GetMemory(ctx, "mem-not-exists"); err == nil {
			t.Errorf("GetMemory 不存在的 memory 应返 error，但得到 nil")
		}
	})
}

// ---- TEST-1.2-v3.2 / SCEN-1.2-v3.2: PinMemory 非破坏性，status 不变 ----

func TestPinMemory(t *testing.T) {
	t.Run("TEST-1.2-v3.2: PinMemory 返 nil + 之后 GetMemory status 不变", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		before, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 前置失败: %v", err)
		}
		if err := a.PinMemory(ctx, "mem-mock-1"); err != nil {
			t.Fatalf("PinMemory 不应返回错误: %v", err)
		}
		after, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 后置失败: %v", err)
		}
		if after.Status != before.Status {
			t.Errorf("PinMemory 不应改 status，前 %q 后 %q（应非破坏性）", before.Status, after.Status)
		}
		// 不存在的 memory 返 error
		if err := a.PinMemory(ctx, "mem-not-exists"); err == nil {
			t.Errorf("PinMemory 不存在的 memory 应返 error，但得到 nil")
		}
	})

	// ---- ADR-022：is_pinned 真字段（mem-mock-1 默认置顶；PinMemory false→true）----
	t.Run("ADR-022: mem-mock-1 默认 IsPinned=true；PinMemory 把 mem-mock-2 false→true", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()

		// 默认置顶项：驱动列表 pin 排序 + icon + 详情 badge 的本地演示
		m1, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory mem-mock-1 失败: %v", err)
		}
		if !m1.IsPinned {
			t.Errorf("mem-mock-1 应默认 IsPinned=true，实得 false")
		}

		// mem-mock-2 默认未置顶 → PinMemory 后落真字段 true（v0.10+ 持久化语义）
		before, err := a.GetMemory(ctx, "mem-mock-2")
		if err != nil {
			t.Fatalf("GetMemory mem-mock-2 失败: %v", err)
		}
		if before.IsPinned {
			t.Fatalf("mem-mock-2 前置应 IsPinned=false")
		}
		if err := a.PinMemory(ctx, "mem-mock-2"); err != nil {
			t.Fatalf("PinMemory 不应返回错误: %v", err)
		}
		after, err := a.GetMemory(ctx, "mem-mock-2")
		if err != nil {
			t.Fatalf("GetMemory mem-mock-2 后置失败: %v", err)
		}
		if !after.IsPinned {
			t.Errorf("PinMemory 后 mem-mock-2 应 IsPinned=true，实得 false")
		}
		if after.Status != before.Status {
			t.Errorf("PinMemory 仍应非破坏性（status 不变），前 %q 后 %q", before.Status, after.Status)
		}
	})
}

// ---- TEST-1.2-v3.3 / SCEN-1.2-v3.3: DeprecateMemory 改 status + 重复 error ----

func TestDeprecateMemory(t *testing.T) {
	t.Run("TEST-1.2-v3.3: DeprecateMemory 后 status=deprecated；重复 deprecate 返 error", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		if err := a.DeprecateMemory(ctx, "mem-mock-1"); err != nil {
			t.Fatalf("DeprecateMemory 不应返回错误: %v", err)
		}
		mem, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 失败: %v", err)
		}
		if mem.Status != "deprecated" {
			t.Errorf("DeprecateMemory 后 status = %q，期望 \"deprecated\"", mem.Status)
		}
		if err := a.DeprecateMemory(ctx, "mem-mock-1"); err == nil {
			t.Errorf("重复 deprecate 已 deprecated 的 memory 应返 error，但得到 nil")
		}
		// 不存在的 memory 返 error
		if err := a.DeprecateMemory(ctx, "mem-not-exists"); err == nil {
			t.Errorf("DeprecateMemory 不存在的 memory 应返 error，但得到 nil")
		}
	})
}

// ---- TEST-1.2-v3.4 / SCEN-1.2-v3.4: SoftDeleteMemory 改 status + 重复 error，不 hard delete ----

func TestSoftDeleteMemory(t *testing.T) {
	t.Run("TEST-1.2-v3.4: SoftDeleteMemory 后 status=soft_deleted；重复 soft-delete 返 error；不 hard delete", func(t *testing.T) {
		ctx := context.Background()
		a := NewMockAdapter()
		if err := a.SoftDeleteMemory(ctx, "mem-mock-1"); err != nil {
			t.Fatalf("SoftDeleteMemory 不应返回错误: %v", err)
		}
		mem, err := a.GetMemory(ctx, "mem-mock-1")
		if err != nil {
			t.Fatalf("GetMemory 失败（不应 hard delete）: %v", err)
		}
		if mem.Status != "soft_deleted" {
			t.Errorf("SoftDeleteMemory 后 status = %q，期望 \"soft_deleted\"", mem.Status)
		}
		// 记录仍存在（非 hard delete）— GetMemory 不报 not found
		if mem.MemoryID == "" {
			t.Errorf("SoftDeleteMemory 后 memory_id 应仍存在（非 hard delete）")
		}
		if err := a.SoftDeleteMemory(ctx, "mem-mock-1"); err == nil {
			t.Errorf("重复 soft-delete 已 soft_deleted 的 memory 应返 error，但得到 nil")
		}
		// 不存在的 memory 返 error
		if err := a.SoftDeleteMemory(ctx, "mem-not-exists"); err == nil {
			t.Errorf("SoftDeleteMemory 不存在的 memory 应返 error，但得到 nil")
		}
	})
}
