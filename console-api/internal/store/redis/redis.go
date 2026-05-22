package redis

import (
	"context"
	"errors"

	goredis "github.com/redis/go-redis/v9"
)

// Config 是 Redis client 配置，从 env / config 注入
type Config struct {
	Addr     string // host:port
	Password string // 可空
	DB       int    // db number, default 0
}

// NewClient 构造 *goredis.Client（lazy 连接 — 真实连接发生在首次命令）
func NewClient(cfg Config) *goredis.Client {
	// Stub: return a client (or nil, but return client so it compiles and we can call Ping)
	return goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
}

// Ping 健康检查（context deadline 控制超时）
func Ping(ctx context.Context, client *goredis.Client) error {
	// Stub: fail for RED test
	return errors.New("stub: redis Ping not implemented")
}
