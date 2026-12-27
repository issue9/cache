# cache

[![codecov](https://codecov.io/gh/issue9/cache/branch/master/graph/badge.svg)](https://codecov.io/gh/issue9/cache)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/issue9/cache)](https://pkg.go.dev/github.com/issue9/cache)
![Go version](https://img.shields.io/github/go-mod/go-version/issue9/cache)
![License](https://img.shields.io/github/license/issue9/cache)

通用的缓存接口

目前支持以下组件：

名称       | 包                                   | 状态
-----------|--------------------------------------|-----
memory     | 内存                                 | [![memory](https://github.com/issue9/cache/workflows/memory/badge.svg)](https://github.com/issue9/cache/actions?query=workflow%3Amemory)
memcached  | <github.com/bradfitz/gomemcache>     | [![memcache](https://github.com/issue9/cache/workflows/memcached/badge.svg)](https://github.com/issue9/cache/actions?query=workflow%3Amemcached)
redis      | <github.com/redis/go-redis>          | [![memcache](https://github.com/issue9/cache/workflows/redis/badge.svg)](https://github.com/issue9/cache/actions?query=workflow%3Aredis)

```go
// memory
c := memory.New()
c.Set("number", 1, cache.Forever)
var v int
c.Get("number", &v)
print(v)

// memcached
c = memcache.New("localhost:11211")
c.Set("number", 1, cache.Forever)
c.Get("number", &v)
print(v)

if _, setN, _, err := c.Counter("n", cache.Forever); err == nil {
    setN(-1) // 为 n 减 1
    setN(10) // 为 n 加上 10
}
```

## 为一次请求设置超时

`cache.WithContext(ctx, c)` 返回一个使用指定上下文的缓存。多个请求可以共用原缓存，
各自设置超时时间，也可以和 `cache.Prefix` 一起使用。

```go
func getNumber(ctx context.Context, c cache.Cache) (int, error) {
    ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
    defer cancel()

    return cache.Get[int](cache.WithContext(ctx, c), "number")
}
```

取消或超时后，再调用缓存方法或 `Counter` 返回的函数会得到 `ctx.Err()`。
`Exists` 只有布尔返回值，此时返回 `false`。原缓存仍可使用。

Redis 驱动将上下文传给 go-redis。如需让网络读写遵守请求的截止时间，
可启用 `redis.Options.ContextTimeoutEnabled` 或在连接 URL 中设置 `context_timeout_enabled=true`。
内存和 Memcached 驱动在操作开始前检查上下文，已经开始的操作会继续执行。

## 安装

```shell
go get github.com/issue9/cache
```

## 版权

本项目采用 [MIT](https://opensource.org/licenses/MIT) 开源授权许可证，完整的授权说明可在 [LICENSE](LICENSE) 文件中找到。
