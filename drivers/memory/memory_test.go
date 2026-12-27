// SPDX-FileCopyrightText: 2017-2026 caixw
//
// SPDX-License-Identifier: MIT

package memory

import (
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/cache"
	"github.com/issue9/cache/cachetest"
)

var _ cache.Cache = &memoryDriver{}

func BenchmarkMemory(b *testing.B) {
	a := assert.New(b, false)
	c := New()
	a.NotNil(c)

	cachetest.BenchCounter(b, c)
	cachetest.BenchBasic(b, c)
	cachetest.BenchObject(b, c)
}

func TestMemory(t *testing.T) {
	a := assert.New(t, false)

	c := New()
	a.NotNil(c)

	cachetest.Basic(a, c)
	cachetest.Object(a, c)
	cachetest.Counter(a, c)
	cachetest.Context(a, c)

	a.NotError(c.Close())
}
