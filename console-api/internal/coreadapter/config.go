// Package coreadapter — task-7.1 §5.3 adapter config + factory。
package coreadapter

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// AdapterMode 枚举（D8 四 adapter 形态之一；CLI 留 v1.x）。
type AdapterMode string

const (
	ModeMock AdapterMode = "mock"
	ModeHTTP AdapterMode = "http"
	ModeGRPC AdapterMode = "grpc"
	ModeCLI  AdapterMode = "cli"
)

// Config adapter 配置（env 加载；缺省走默认值，保 v1.0 默认 mock 不破）。
type Config struct {
	Mode         AdapterMode
	HTTPBaseURL  string
	HTTPTimeout  time.Duration
	GRPCAddr     string
	AuthMode     string // "token" / "mtls" / "trusted-network"（PRD §Open Questions 收口 v1.0 默认 trusted-network）
	AuthToken    string
	MTLSCertPath string
	MTLSKeyPath  string
	MTLSCAPath   string

	// MockProgressInterval —— mock index 进度阶段间隔（CONSOLE_API_MOCK_PROGRESS_INTERVAL）；
	// 0 = SetProgressPublisher/simulateIndexProgress 回落 2s 默认（task-3.3）。
	MockProgressInterval time.Duration
}

// LoadConfig 从 env 加载 adapter 配置。env 解析失败 → 用默认值。
func LoadConfig() (*Config, error) {
	cfg := &Config{
		Mode:        ModeMock,
		HTTPTimeout: 30 * time.Second,
		AuthMode:    "trusted-network", // PRD §Open Questions 收口默认
	}
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_CORE_MODE")); v != "" {
		switch AdapterMode(v) {
		case ModeMock, ModeHTTP, ModeGRPC, ModeCLI:
			cfg.Mode = AdapterMode(v)
		}
	}
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_CORE_HTTP_BASE_URL")); v != "" {
		cfg.HTTPBaseURL = v
	}
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_CORE_HTTP_TIMEOUT")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.HTTPTimeout = d
		}
	}
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_CORE_GRPC_ADDR")); v != "" {
		cfg.GRPCAddr = v
	}
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_CORE_AUTH_MODE")); v != "" {
		cfg.AuthMode = v
	}
	cfg.AuthToken = os.Getenv("CONSOLE_API_CORE_AUTH_TOKEN")
	cfg.MTLSCertPath = os.Getenv("CONSOLE_API_CORE_MTLS_CERT")
	cfg.MTLSKeyPath = os.Getenv("CONSOLE_API_CORE_MTLS_KEY")
	cfg.MTLSCAPath = os.Getenv("CONSOLE_API_CORE_MTLS_CA")
	// mock 进度阶段间隔（仅 mock 模式用；解析容错同 HTTPTimeout —— 非法 / ≤0 留 0 → 2s 默认）。
	if v := strings.TrimSpace(os.Getenv("CONSOLE_API_MOCK_PROGRESS_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.MockProgressInterval = d
		}
	}
	return cfg, nil
}

// NewCoreAdapter 工厂：按 cfg.Mode 返对应 adapter（D8 四 adapter 形态切换点）。
//   - ModeMock → NewMockAdapter()
//   - ModeHTTP → NewHTTPAdapter(cfg)（cfg.HTTPBaseURL 必填）
//   - ModeGRPC → NewGRPCAdapter(cfg)（v1.0 scaffold-only；所有方法 ErrNotImplemented —
//     SPEC-DRIFT-task-7.1 自决变通 B 路径，详 commit message）
//   - ModeCLI → 返 ErrNotImplemented（v1.x；spec §3 Out-of-Scope）
//   - 未知 mode / nil cfg → fail-loud（reviewer PR #57 FIX-3：D5 secure-by-default
//     拒绝静默 fallback 到 Mock）
func NewCoreAdapter(cfg *Config) (CoreAdapter, error) {
	if cfg == nil {
		return nil, errors.New("NewCoreAdapter: nil config (caller bug)")
	}
	switch cfg.Mode {
	case ModeMock:
		return NewMockAdapter(), nil
	case ModeHTTP:
		return NewHTTPAdapter(cfg)
	case ModeGRPC:
		return NewGRPCAdapter(cfg)
	case ModeCLI:
		return nil, ErrNotImplemented
	}
	return nil, fmt.Errorf("NewCoreAdapter: unknown mode %q (合法值 mock / http / grpc / cli)", cfg.Mode)
}
