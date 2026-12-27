// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package cachetest 缓存的测试用例
package cachetest

import (
	"context"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/cache"
)

// Context 测试取消操作不影响原缓存和其它请求。
func Context(a *assert.Assertion, d cache.Driver) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := cache.WithContext(ctx, cache.Prefix(d, "ctx:"))
	a.NotError(c.Set("key", 5, cache.Forever))
	n, add, found, err := c.Counter("key", cache.Forever)
	a.NotError(err).True(found).Equal(n, 5)
	n, err = add(1)
	a.NotError(err).Equal(n, 6)
	cancel()

	var v int
	a.ErrorIs(c.Get("key", &v), context.Canceled).Zero(v).
		ErrorIs(c.Set("key", 8, cache.Forever), context.Canceled).
		ErrorIs(c.Swap("key", &v, 7, cache.Forever), context.Canceled).
		ErrorIs(c.Pop("key", &v), context.Canceled).
		ErrorIs(c.Touch("key", time.Second), context.Canceled).
		ErrorIs(c.Delete("key"), context.Canceled).
		False(c.Exists("key"))

	_, _, _, err = c.Counter("new", cache.Forever)
	a.ErrorIs(err, context.Canceled).False(d.Exists("ctx:new"))
	for _, delta := range []int{0, 1, -1} {
		_, err = add(delta)
		a.ErrorIs(err, context.Canceled)
	}

	a.NotError(d.Get("ctx:key", &v)).Equal(v, 6)
	fresh := cache.WithContext(context.Background(), c)
	a.NotError(fresh.Delete("key")).False(d.Exists("ctx:key"))
}

// Counter 测试计数器
func Counter(a *assert.Assertion, d cache.Driver) {
	n, set, found, err := d.Counter("v1", time.Second)
	a.NotError(err).Zero(n).NotNil(set).False(found)

	v1, err := set(0)
	a.NotError(err).Equal(v1, 0)

	v1, err = set(5)
	a.NotError(err).Equal(v1, 5)

	v1, err = set(-3)
	a.NotError(err).Equal(v1, 2)
	v1, err = set(-1)
	a.NotError(err).Equal(v1, 1)
	v1, err = set(-10) // 小于 0，自动归 0
	a.NotError(err).Equal(v1, 0)

	a.True(d.Exists("v1"))

	a.NotError(d.Delete("v1"))
	a.False(d.Exists("v1"))

	v2, err := set(3) // 已经被删除
	a.ErrorIs(err, cache.ErrCacheMiss()).Zero(v2)
	v2, err = set(3) // 已经被删除
	a.ErrorIs(err, cache.ErrCacheMiss()).Zero(v2)

	// 多个 Counter 指向同一个 key

	n1, set1, found, err := d.Counter("v3", time.Second)
	a.NotError(err).Zero(n1).NotNil(set1).False(found)
	v1, err = set1(5)
	a.NotError(err).Equal(v1, 5)

	n2, set2, found, err := d.Counter("v3", time.Second)
	a.NotError(err).Equal(n2, 5).True(found)
	v2, err = set2(-4)
	a.NotError(err).Equal(v2, 1)

	// 通过 Get 也能正常访问
	var count int
	a.NotError(d.Get("v3", &count)).Equal(count, 1)
}

// Basic 测试基本功能
func Basic(a *assert.Assertion, c cache.Driver) {
	var v string
	err := c.Get("not_exists", &v)
	a.ErrorIs(err, cache.ErrCacheMiss(), "找到了一个并不存在的值").
		Zero(v, "查找一个并不存在的值，且有返回。")

	a.Nil(c.Touch("not_exists", time.Second))

	a.NotError(c.Set("k1", 123, cache.Forever))
	var num int
	err = c.Get("k1", &num)
	a.NotError(err, "Forever 返回未知错误 %s", err).
		Equal(num, 123).
		NotError(c.Touch("k1", time.Second))

	now := time.Now()
	a.NotError(c.Set("t1", now, cache.Forever))
	var t time.Time
	err = c.Get("t1", &t)
	a.NotError(err, "Forever 返回未知错误 %s", err).
		NotZero(t)

	// 重新设置 k1
	a.NotError(c.Set("k1", uint(789), time.Minute))
	var unum uint
	err = c.Get("k1", &unum)
	a.NotError(err, "1*time.Hour 的值 k1 返回错误信息 %s", err).
		Equal(unum, 789, "无法正常获取重新设置之后 k1 的值 v1=%s, v2=%d", v, 789)

	// 被 delete 删除
	a.NotError(c.Delete("k1"))
	err = c.Get("k1", &unum)
	a.Equal(err, cache.ErrCacheMiss(), "k1 并未被回收").
		Zero(v, "被删除之后值并未为空：%+v", v)

	// 超时被回收
	a.NotError(c.Set("k1", 123, time.Second))
	a.NotError(c.Set("k2", 456, time.Second))
	a.NotError(c.Set("k3", 789, time.Second))

	a.NotError(c.Set("ttl-from-forever", 1, cache.Forever))
	a.NotError(c.Set("ttl-from-forever", 2, time.Second))
	a.NotError(c.Set("expired-pop", 1, time.Second))
	a.NotError(c.Set("expired-swap", 1, time.Second))
	a.NotError(c.Set("expired-counter", uint64(5), time.Second))

	time.Sleep(2 * time.Second)
	a.False(c.Exists("k1"), "k1 超时且未被回收")
	a.False(c.Exists("k2"), "k2 超时且未被回收")
	a.False(c.Exists("k3"), "k3 超时且未被回收")
	a.False(c.Exists("ttl-from-forever"), "更新后的 TTL 未生效")

	var expired int
	a.ErrorIs(c.Pop("expired-pop", &expired), cache.ErrCacheMiss())
	a.ErrorIs(c.Swap("expired-swap", &expired, 2, time.Second), cache.ErrCacheMiss())
	counter, _, found, err := c.Counter("expired-counter", time.Second)
	a.NotError(err).Zero(counter).False(found)

	a.NotError(c.Set("ttl-to-forever", 1, time.Second))
	time.Sleep(100 * time.Millisecond)
	a.NotError(c.Set("ttl-to-forever", 2, cache.Forever))
	time.Sleep(1200 * time.Millisecond)
	a.True(c.Exists("ttl-to-forever"), "改为 Forever 后缓存仍过期")

	a.NotError(c.Set("touch-ttl", 1, time.Second))
	time.Sleep(100 * time.Millisecond)
	a.NotError(c.Touch("touch-ttl", 4*time.Second))
	time.Sleep(2 * time.Second)
	a.True(c.Exists("touch-ttl"), "Touch 未应用新的 TTL")

	a.NotError(c.Set("swap-ttl", 1, cache.Forever))
	a.NotError(c.Swap("swap-ttl", &expired, 2, time.Second))
	time.Sleep(1200 * time.Millisecond)
	a.False(c.Exists("swap-ttl"), "Swap 未应用 TTL")

	// Clean
	a.NotError(c.Set("k1", 123, time.Second))
	a.NotError(c.Set("k2", 456, time.Second))
	a.NotError(c.Set("k3", 789, time.Second))
	a.NotError(c.Clean())
	a.False(c.Exists("k1"), "clean 之后 k1 依然存在").
		False(c.Exists("k2"), "clean 之后 k2 依然存在").
		False(c.Exists("k3"), "clean 之后 k3 依然存在")

	// swap
	a.NotError(c.Set("k1", 123, time.Second))
	var old, new int
	a.NotError(c.Swap("k1", &old, 456, time.Second)).
		Equal(old, 123).
		NotError(c.Get("k1", &new)).
		Equal(new, 456)

	// pop
	a.NotError(c.Set("k1", 123, time.Second))
	a.NotError(c.Pop("k1", &old)).
		Equal(old, 123).
		Equal(c.Get("k1", &old), cache.ErrCacheMiss())

	input := []byte("original")
	a.NotError(c.Set("byte-slice", input, cache.Forever))
	input[0] = 'X'
	var got []byte
	a.NotError(c.Get("byte-slice", &got)).Equal(string(got), "original")

	got[1] = 'X'
	var gotAgain []byte
	a.NotError(c.Get("byte-slice", &gotAgain)).Equal(string(gotAgain), "original")
}

type object struct {
	Name string
	age  int
}

// Object 测试对象的缓存
func Object(a *assert.Assertion, c cache.Driver) {
	obj := &object{Name: "test", age: 5}

	a.NotError(c.Set("obj", obj, cache.Forever))
	var v object
	err := c.Get("obj", &v)
	a.NotError(err).Equal(&v, &object{Name: "test"}) // 私有字段，无法解码
}
