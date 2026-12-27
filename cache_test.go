// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

package cache_test

import (
	"context"
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/cache"
	"github.com/issue9/cache/drivers/memory"
)

func TestWithContext(t *testing.T) {
	a := assert.New(t, false)
	d := memory.New()
	defer d.Close()

	a.Panic(func() { cache.WithContext(nil, d) })
	expired, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	c := cache.WithContext(expired, d)
	a.ErrorIs(c.Set("key", 1, cache.Forever), context.DeadlineExceeded).
		False(d.Exists("key"))

	active := cache.Prefix(cache.WithContext(t.Context(), c), "prefix:")
	a.NotError(active.Set("key", 1, cache.Forever)).True(d.Exists("prefix:key"))
	var v int
	a.NotError(active.Touch("key", time.Minute)).
		NotError(active.Swap("key", &v, 2, cache.Forever)).Equal(v, 1).
		NotError(active.Pop("key", &v)).Equal(v, 2)
	a.False(active.Exists("key"))

	a.NotError(active.Set("key", "not a number", cache.Forever))
	_, set, _, err := active.Counter("key", cache.Forever)
	a.Error(err).Nil(set)
}

func TestGetOrInit_Canceled(t *testing.T) {
	a := assert.New(t, false)
	d := memory.New()
	defer d.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var v int
	err := cache.GetOrInit(cache.WithContext(ctx, d), "key", &v, cache.Forever, func(v *int) error {
		*v = 42
		cancel()
		return nil
	})
	a.ErrorIs(err, context.Canceled).False(d.Exists("key"))
}

func TestGetOrInit(t *testing.T) {
	a := assert.New(t, false)

	d := memory.New()
	a.NotNil(d)

	var v1 string
	err := cache.GetOrInit(d, "key", &v1, time.Second, func(v *string) error { *v = "5"; return nil })
	a.NotError(err).
		Equal(v1, "5")

	a.NotError(d.Set("key", "10", cache.Forever))

	var v2 string
	err = cache.GetOrInit(d, "key", &v2, time.Second, func(v *string) error { *v = "10"; return nil })
	a.NotError(err).
		Equal(v2, "10")
}

func TestGet(t *testing.T) {
	a := assert.New(t, false)

	d := memory.New()
	a.NotNil(d)

	v1, err := cache.Get[string](d, "v1")
	a.Equal(err, cache.ErrCacheMiss()).Empty(v1)

	a.NotError(d.Set("v1", "string", cache.Forever))
	v2, err := cache.Get[string](d, "v1")
	a.NotError(err).Equal(v2, "string")
}
