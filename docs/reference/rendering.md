---
id: rendering
title: 响应渲染
type: reference
status: active
area: rendering
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, error-mapping, protoc-plugin, adr-0002-grpc-handler-signature
---

# 响应渲染

> TL;DR: handler 返回值交给 `Renderer`；默认 `JSONRenderer`，protobuf 路线用 `ProtoJSONRenderer`。nil 响应回 204；状态码和响应头通过 `HandlerContext` 设置。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## Renderer

```go
type Renderer interface {
    Render(w http.ResponseWriter, r *http.Request, v any) error
}
```

`RendererFunc` 让普通函数直接实现接口。选择顺序：路由级 `Route.Renderer` → 全局 `WithRenderer` → 默认 `JSONRenderer`。

## 内置实现

| 实现 | 行为 |
|---|---|
| `JSONRenderer` | `encoding/json` 序列化；`nil`/typed nil → `SetStatus` 或 204；设置 `application/json; charset=utf-8` |
| `ProtoJSONRenderer` | `proto.Message` 用 `protojson`；非 proto 回退 `JSONRenderer`；nil → `SetStatus` 或 204 |

nil 响应优先使用 handler 设置的 `SetStatus`；未设置时返回 204。

两者都会：

- 先应用 `HandlerContext.Header()` 里的头；错误路径由 `writeError` 应用同一份头。
- 非 nil 响应读取 `HandlerContext.Status()`；非 0 时作为状态码，否则默认 200。
- 自己设置 `Content-Type`；handler 设置的 Content-Type 会被覆盖，响应媒体类型由渲染器负责。

`ProtoJSONRenderer` 解决的是 protobuf JSON 约定：`int64` 输出字符串、enum 输出名字、零值省略。用 `encoding/json` 会得到数字和不同的零值行为。

## HandlerContext

handler 签名与 gRPC 一致，没有 `http.ResponseWriter`，所以状态码/头放在 context 上：

```go
func Create(ctx context.Context, req *CreateReq) (*User, error) {
    muxkit.Ctx(ctx).SetStatus(http.StatusCreated)
    muxkit.Ctx(ctx).Header().Add("Set-Cookie", "sid=...; HttpOnly")
    return &User{...}, nil
}
```

| 方法 | 说明 |
|---|---|
| `Ctx(ctx)` | 取当前请求的 `*HandlerContext`；不在 muxkit 请求里时返回 nil |
| `Request()` | 原始 `*http.Request` |
| `SetStatus(code)` | 设置状态码；0 表示未设置 |
| `Status()` | 读状态码 |
| `Header()` | 可写的响应头集合 |

所有方法 nil-safe。内置渲染器和 `writeError` 都会应用头；自定义 Renderer 需要自己遍历 `Ctx(r.Context()).Header()` 并读取 `Status()`，否则 SetStatus/Header 会静默失效。`Header()` 在 nil 接收者上返回临时 header，`Add`/`Set` 不会 panic 但不会发送。

## 自定义渲染

```go
r := muxkit.New(muxkit.WithRenderer(muxkit.RendererFunc(
    func(w http.ResponseWriter, req *http.Request, v any) error {
        w.Header().Set("Content-Type", "application/xml")
        if c := muxkit.Ctx(req.Context()); c != nil {
            for k, vs := range c.Header() {
                for _, v := range vs {
                    w.Header().Add(k, v)
                }
            }
            if code := c.Status(); code != 0 {
                w.WriteHeader(code)
            }
        }
        // 写 XML...
        return nil
    },
)))
```

注意：一旦调用了 `WriteHeader` 或写了 body，再返回 error 也无法改成错误响应；自定义 Renderer 要自己保证顺序。

## 怎么验证

```bash
go test ./...
(cd example && go test ./...)
```

覆盖点：`TestHandlerContextHeaderOnSuccess`、`TestHandlerContext_NilSafe`、`TestNilResponse_UsesSetStatus`、`TestRoute_RendererOverride`、`example/main_test.go` 的 protojson 枚举/数字断言。

## 相关

- [core-api](core-api.md)
- [error-mapping](error-mapping.md)
- [protoc-plugin](protoc-plugin.md)
