// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

package redis

import (
	"context"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/redis/go-redis/v9"

	"github.com/issue9/cache"
	"github.com/issue9/cache/cachetest"
)

var _ cache.Cache = &redisDriver{}

const redisURL = "redis://localhost:6379?dial_timeout=1&db=1&read_timeout=1&write_timeout=1"

type contextKey struct{}

type contextHook struct {
	value  any
	cancel context.CancelFunc
}

func (h *contextHook) DialHook(next redis.DialHook) redis.DialHook { return next }

func (h *contextHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func (h *contextHook) ProcessHook(redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		h.value = ctx.Value(contextKey{})
		switch cmd.Name() {
		case "set":
			return nil
		case "exists": // 在计数器检查键是否存在时取消请求
			h.cancel()
			return ctx.Err()
		default:
			return redis.Nil
		}
	}
}

func TestRedis_WithContext(t *testing.T) {
	a := assert.New(t, false)
	client := redis.NewClient(&redis.Options{})
	defer client.Close()
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), contextKey{}, "request"))
	defer cancel()
	h := &contextHook{cancel: cancel}
	client.AddHook(h)

	d := New(client)
	c := cache.WithContext(ctx, cache.Prefix(d, "prefix:"))
	_, err := cache.Get[string](c, "key")
	a.ErrorIs(err, cache.ErrCacheMiss()).Equal(h.value, "request")

	_, err = cache.Get[string](d, "key")
	a.ErrorIs(err, cache.ErrCacheMiss()).Nil(h.value)

	_, add, _, err := c.Counter("n", cache.Forever)
	a.NotError(err).NotNil(add)
	_, err = add(1)
	a.ErrorIs(err, context.Canceled).Equal(h.value, "request")

	h.value = nil
	_, err = cache.Get[string](c, "key")
	a.ErrorIs(err, context.Canceled).Nil(h.value)
}

func BenchmarkRedis(b *testing.B) {
	a := assert.New(b, false)
	c, err := NewFromURL(redisURL)
	a.NotError(err).NotNil(c)

	cachetest.BenchCounter(b, c)
	cachetest.BenchBasic(b, c)
	cachetest.BenchObject(b, c)
}

func TestRedis(t *testing.T) {
	a := assert.New(t, false)

	c, err := NewFromURL(redisURL)
	a.NotError(err).NotNil(c)

	cachetest.Basic(a, c)
	cachetest.Object(a, c)
	cachetest.Counter(a, c)
	cachetest.Context(a, c)

	a.NotError(c.Close())
}

func TestRedis_Close(t *testing.T) {
	a := assert.New(t, false)

	c, err := NewFromURL(redisURL)
	a.NotError(err).NotNil(c)
	a.NotError(c.Set("key", "val", cache.Forever))
	a.NotError(c.Close())

	c, err = NewFromURL(redisURL)
	a.NotError(err).NotNil(c)
	var val string
	a.NotError(c.Get("key", &val)).Equal(val, "val")
}
