package security_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.1 / AC1
//
// AC1 (PRD §Constraints 安全 / Phase 2 验收): Console API 默认绑定 127.0.0.1
// （非 localhost 绑定须显式配置才生效）。
//
// 关键断言：
//   - 默认 BindAddr == "127.0.0.1:8080"
//   - env CONSOLE_API_ADDR 设非 localhost 时 stderr 警告
//   - env CONSOLE_API_ADDR 覆盖默认（含 localhost / 非 localhost 两路径）
func TestBindLocalhostDefault(t *testing.T) {
	t.Run("TEST-2.1.1: LoadConfig 默认 BindAddr 127.0.0.1:8080，无 stderr 警告", func(t *testing.T) {
		clearSecurityEnv(t)

		stderr := captureStderr(t, func() {
			cfg, err := security.LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig err: %v", err)
			}
			if cfg.BindAddr != "127.0.0.1:8080" {
				t.Fatalf("默认 BindAddr 期望 127.0.0.1:8080，实际 %q", cfg.BindAddr)
			}
		})
		if strings.Contains(strings.ToLower(stderr), "warning") {
			t.Fatalf("默认 localhost 绑定不应打 stderr 警告，实际 stderr=%q", stderr)
		}
	})

	t.Run("TEST-2.1.1: env CONSOLE_API_ADDR=0.0.0.0:8080 非 localhost → stderr 警告", func(t *testing.T) {
		clearSecurityEnv(t)
		t.Setenv("CONSOLE_API_ADDR", "0.0.0.0:8080")

		stderr := captureStderr(t, func() {
			cfg, err := security.LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig err: %v", err)
			}
			if cfg.BindAddr != "0.0.0.0:8080" {
				t.Fatalf("BindAddr 应被 env 覆盖为 0.0.0.0:8080，实际 %q", cfg.BindAddr)
			}
		})
		if !strings.Contains(strings.ToLower(stderr), "warning") {
			t.Fatalf("非 localhost 绑定应打 stderr 警告，实际 stderr=%q", stderr)
		}
		if !strings.Contains(stderr, "0.0.0.0:8080") {
			t.Fatalf("stderr 警告应含 BindAddr 值，实际 %q", stderr)
		}
	})

	t.Run("TEST-2.1.1: env CONSOLE_API_ADDR=127.0.0.1:9090 localhost 覆盖 → 无警告", func(t *testing.T) {
		clearSecurityEnv(t)
		t.Setenv("CONSOLE_API_ADDR", "127.0.0.1:9090")

		stderr := captureStderr(t, func() {
			cfg, err := security.LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig err: %v", err)
			}
			if cfg.BindAddr != "127.0.0.1:9090" {
				t.Fatalf("BindAddr 期望 127.0.0.1:9090，实际 %q", cfg.BindAddr)
			}
		})
		if strings.Contains(strings.ToLower(stderr), "warning") {
			t.Fatalf("localhost 覆盖不应打警告，实际 stderr=%q", stderr)
		}
	})
}

// clearSecurityEnv 清空 task-2.1 相关 env，避免外部环境污染（os.Unsetenv via t.Setenv("") 不可靠，
// 用显式 Unsetenv + t.Cleanup 还原）。
func clearSecurityEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"CONSOLE_API_ADDR",
		"CONSOLE_API_TOKEN_PATH",
		"CONSOLE_API_READONLY",
		"CONSOLE_API_PREVIEW",
		"CONSOLE_API_CORS_ORIGINS",
		"CONSOLE_API_WORKSPACE_ALLOWLIST",
		"CONSOLE_API_BASIC_AUTH_USER",
		"CONSOLE_API_BASIC_AUTH_PASS",
	}
	for _, k := range keys {
		orig, had := os.LookupEnv(k)
		if had {
			os.Unsetenv(k)
			t.Cleanup(func() { os.Setenv(k, orig) })
		}
	}
}

// captureStderr 捕获 fn 执行期间写入 os.Stderr 的内容，返回字符串。
// 必须在 return 之前显式 close + 等 goroutine —— defer 在 return 之后执行，
// 会让 return buf.String() 拿到空 buf。
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = w

	done := make(chan struct{})
	var buf bytes.Buffer
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	fn()
	_ = w.Close()
	<-done
	os.Stderr = old
	_ = r.Close()
	return buf.String()
}

// captureStdout 捕获 fn 执行期间写入 os.Stdout 的内容（同 captureStderr 模式）。
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan struct{})
	var buf bytes.Buffer
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	fn()
	_ = w.Close()
	<-done
	os.Stdout = old
	_ = r.Close()
	return buf.String()
}

// TestSplitListEnv_SingleValue 覆盖 splitListEnv 单值不再按 ':' fallback 的 fix。
//
// 历史 bug：CONSOLE_API_CORS_ORIGINS=http://localhost:3000 被默认 ':' 分隔器
// 切成 ["http", "//localhost", "3000"]，CORS middleware 永不匹配 request Origin
// → 跨源全 401。
//
// Fix 后单值返单元素 []string{trim(s)}，URL / Windows 路径均安全。
// 通过 LoadConfig + CONSOLE_API_CORS_ORIGINS env 黑盒验证（splitListEnv 是包内函数）。
func TestSplitListEnv_SingleValue(t *testing.T) {
	cases := []struct {
		name string
		env  string
		want []string
	}{
		{"empty → nil", "", nil},
		{"single URL → 1 element", "http://localhost:3000", []string{"http://localhost:3000"}},
		{"single Windows path → 1 element", `C:\workspace`, []string{`C:\workspace`}},
		{"single bare value → 1 element", "value", []string{"value"}},
		{"semicolon 2 URLs", "http://localhost:3000;http://127.0.0.1:3000", []string{"http://localhost:3000", "http://127.0.0.1:3000"}},
		{"semicolon empty parts trimmed", "a; ;b", []string{"a", "b"}},
		{"semicolon all empty → nil", " ; ; ", nil},
		{"pure semicolon → nil", ";", nil},
		{"newline multi-line", "a\nb\nc", []string{"a", "b", "c"}},
		{"newline with whitespace trimmed", "a\n  b  \nc", []string{"a", "b", "c"}},
		{"pure newline → nil", "\n", nil},
		{"single value with whitespace trimmed", "  http://localhost:3000  ", []string{"http://localhost:3000"}},
		{"single value with tabs trimmed", "\tfoo\t", []string{"foo"}},
		// ';' 优先于 '\n'：含两者时按 ';' 切，'\n' 留在 segment 内 → TrimSpace 把首尾换行 trim 掉
		{"semicolon prefers over newline", "a;b\nc;d", []string{"a", "b\nc", "d"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearSecurityEnv(t)
			if tc.env != "" {
				t.Setenv("CONSOLE_API_CORS_ORIGINS", tc.env)
			}
			cfg, err := security.LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig err: %v", err)
			}
			got := cfg.CORSOrigins
			if !stringSliceEqual(got, tc.want) {
				t.Errorf("CORSOrigins from env %q:\n  got  %v\n  want %v", tc.env, got, tc.want)
			}
		})
	}
}

// stringSliceEqual 比较两个 []string 是否长度 + 内容相等（nil 与 [] 视为相等）。
func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
