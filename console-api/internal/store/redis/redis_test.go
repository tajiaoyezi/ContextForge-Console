package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisPing(t *testing.T) {
	t.Run("TEST-1.4.2: Redis client can connect and Ping successfully", func(t *testing.T) {
		// Start in-memory miniredis server
		s, err := miniredis.Run()
		require.NoError(t, err)
		defer s.Close()

		cfg := Config{
			Addr: s.Addr(),
		}

		client := NewClient(cfg)
		defer client.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		err = Ping(ctx, client)
		assert.NoError(t, err)
	})
}
