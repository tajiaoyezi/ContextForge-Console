// Package eval task-6.1 §5.3 — 触发 + 持久化 + 最近 N 对比 + 用例级 diff。
//
// D1（ADR-001）：经 adapter.TriggerEvalRun + adapter.GetEvalRun 唯一边界，
// 不在本层重实现 Eval 算法。
// D3（ADR-003）：record 落 schema_version="v1" 显式 — schema 演进审计追溯。
// D5（ADR-005）：trigger 非破坏性（不挂 ConfirmMiddleware）；readonly mode 仍由
// ReadonlyMiddleware 拦截 POST。
package eval

import (
	"os"
	"strconv"
	"time"
)

// Config eval 服务配置。
type Config struct {
	DefaultRecentN       int           // 默认 5；env CONSOLE_API_EVAL_DEFAULT_RECENT_N
	MaxRecentN           int           // 默认 50（上限）；env CONSOLE_API_EVAL_MAX_RECENT_N
	ProgressPollInterval time.Duration // 默认 5s；env CONSOLE_API_EVAL_PROGRESS_POLL_INTERVAL
}

// LoadConfig 从 env 加载（带默认值）。env 解析失败 → 用默认值（不 fail-loud；
// service 启动期不该因 misconfig 直接挂；后续可加 Validate 强化）。
func LoadConfig() (*Config, error) {
	cfg := &Config{
		DefaultRecentN:       5,
		MaxRecentN:           50,
		ProgressPollInterval: 5 * time.Second,
	}
	if v := os.Getenv("CONSOLE_API_EVAL_DEFAULT_RECENT_N"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.DefaultRecentN = n
		}
	}
	if v := os.Getenv("CONSOLE_API_EVAL_MAX_RECENT_N"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MaxRecentN = n
		}
	}
	if v := os.Getenv("CONSOLE_API_EVAL_PROGRESS_POLL_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.ProgressPollInterval = d
		}
	}
	return cfg, nil
}
