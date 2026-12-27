// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package redis 适配 redis 的实现
package redis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/issue9/cache"
	"github.com/issue9/cache/drivers"
)

type redisDriver struct {
	ctx          context.Context
	client       *redis.Client
	decrByScript *redis.Script
}

// redis 处理 DECRBY 的事务脚本
const redisDecrByScript = `
local cnt = redis.call('DECRBY', KEYS[1], ARGV[1])
if cnt < 0 then
    redis.call('SET', KEYS[1], '0')
end
return (cnt < 0 and 0 or cnt)
`

// NewFromURL 声明基于 [redis] 的缓存系统
//
// url 为符合 [Redis URI scheme] 的字符串。
//
// [Redis URI scheme]: https://www.iana.org/assignments/uri-schemes/prov/redis
// [redis]: https://redis.io/
func NewFromURL(url string) (cache.Driver, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return New(redis.NewClient(opt)), nil
}

// New 声明基于 redis 的缓存系统
func New(c *redis.Client) cache.Driver {
	return &redisDriver{
		ctx:          context.Background(),
		client:       c,
		decrByScript: redis.NewScript(redisDecrByScript),
	}
}

// WithContext 仅替换副本的上下文，共用原有的客户端和脚本。
func (d redisDriver) WithContext(ctx context.Context) cache.Cache {
	d.ctx = ctx
	return &d
}

func (d *redisDriver) Get(key string, val any) error {
	bs, err := d.client.Get(d.ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return cache.ErrCacheMiss()
	} else if err != nil {
		return err
	}

	return drivers.Unmarshal(bs, val)
}

func (d *redisDriver) Set(key string, val any, ttl time.Duration) error {
	bs, err := drivers.Marshal(val)
	if err != nil {
		return err
	}
	return d.client.Set(d.ctx, key, bs, ttl).Err()
}

func (d *redisDriver) Swap(key string, old, new any, ttl time.Duration) error {
	bs, err := drivers.Marshal(new)
	if err != nil {
		return err
	}

	val, err := d.client.SetArgs(d.ctx, key, bs, redis.SetArgs{Get: true, TTL: ttl}).Bytes()
	if errors.Is(err, redis.Nil) {
		return cache.ErrCacheMiss()
	} else if err != nil {
		return err
	}

	return drivers.Unmarshal(val, old)
}

func (d *redisDriver) Pop(key string, old any) error {
	val, err := d.client.GetDel(d.ctx, key).Bytes()

	if errors.Is(err, redis.Nil) {
		return cache.ErrCacheMiss()
	} else if err != nil {
		return err
	}

	return drivers.Unmarshal(val, old)
}

func (d *redisDriver) Delete(key string) error { return d.client.Del(d.ctx, key).Err() }

func (d *redisDriver) Exists(key string) bool {
	rslt, err := d.client.Exists(d.ctx, key).Result()
	return err == nil && rslt > 0
}

func (d *redisDriver) Clean() error { return d.client.FlushDB(d.ctx).Err() }

func (d *redisDriver) Close() error { return d.client.Close() }

func (d *redisDriver) Ping() error { return d.client.Ping(d.ctx).Err() }

func (d *redisDriver) Touch(key string, ttl time.Duration) (err error) {
	if _, err = d.client.Expire(d.ctx, key, ttl).Result(); errors.Is(err, redis.Nil) {
		err = nil
	}
	return err
}

func (d *redisDriver) Counter(key string, ttl time.Duration) (n uint64, f cache.SetCounterFunc, exist bool, err error) {
	if n, err = cache.Get[uint64](d, key); errors.Is(err, cache.ErrCacheMiss()) {
		err = d.Set(key, 0, ttl)
		n = 0
	} else {
		exist = true
	}
	if err != nil {
		return 0, nil, false, err
	}

	return n, func(n int) (uint64, error) {
		if n == 0 {
			return cache.Get[uint64](d, key)
		}

		// 直接检查命令错误，避免将上下文取消误报为缓存未命中。
		count, err := d.client.Exists(d.ctx, key).Result()
		if err != nil {
			return 0, err
		} else if count == 0 {
			return 0, cache.ErrCacheMiss()
		}

		var rslt int64
		if n > 0 {
			rslt, err = d.client.IncrBy(d.ctx, key, int64(n)).Result()
		} else {
			rslt, err = d.decrByScript.Run(d.ctx, d.client, []string{key}, int64(-n)).Int64()
		}
		if err == nil && ttl > 0 {
			_, err = d.client.Expire(d.ctx, key, ttl).Result()
		}
		return uint64(rslt), err
	}, exist, nil
}
