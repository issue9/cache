// SPDX-FileCopyrightText: 2026 issue9/cache contributors
//
// SPDX-License-Identifier: MIT

package cache

import (
	"context"
	"time"
)

// WithContext 返回使用 ctx 的缓存，原缓存和其它请求不受影响。
//
// 重复调用会替换原来的上下文。ctx 不能为 nil。
// 每次操作前检查 ctx，包括调用 [Cache.Counter] 返回的函数时。
// 上下文失效后，Exists 返回 false，其它操作返回 ctx.Err()。
//
// 驱动可以实现 WithContext(context.Context) Cache，返回将 ctx 传给底层客户端的副本。
// 未实现此方法的驱动无法中断已经开始的操作。
func WithContext(ctx context.Context, c Cache) Cache {
	if ctx == nil {
		panic("nil context")
	}

	switch v := c.(type) {
	case *prefix:
		return Prefix(WithContext(ctx, v.cache), v.prefix)
	case *contextCache:
		c = v.base
	}

	bound := &contextCache{ctx: ctx, base: c, cache: c}
	if d, ok := c.(interface{ WithContext(context.Context) Cache }); ok {
		bound.cache = d.WithContext(ctx)
	}
	return bound
}

type contextCache struct {
	ctx   context.Context
	base  Cache // 重新绑定时从原缓存开始，避免沿用上一次请求的上下文。
	cache Cache
}

func (c *contextCache) Get(key string, v any) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Get(key, v)
}

func (c *contextCache) Set(key string, val any, ttl time.Duration) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Set(key, val, ttl)
}

func (c *contextCache) Delete(key string) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Delete(key)
}

func (c *contextCache) Exists(key string) bool {
	return c.ctx.Err() == nil && c.cache.Exists(key)
}

func (c *contextCache) Swap(key string, old, new any, ttl time.Duration) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Swap(key, old, new, ttl)
}

func (c *contextCache) Pop(key string, v any) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Pop(key, v)
}

func (c *contextCache) Touch(key string, ttl time.Duration) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	return c.cache.Touch(key, ttl)
}

func (c *contextCache) Counter(key string, ttl time.Duration) (uint64, SetCounterFunc, bool, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, nil, false, err
	}
	n, set, exists, err := c.cache.Counter(key, ttl)
	if err != nil {
		return 0, nil, false, err
	}
	return n, func(delta int) (uint64, error) {
		if err := c.ctx.Err(); err != nil {
			return 0, err
		}
		return set(delta)
	}, exists, nil
}
