---
id: adr-0003-generic-method-registration
title: "ADR 0003: 用泛型方法做注册入口"
type: adr
status: active
area: api
owners: shen
updated: 2026-12-04
related: core-api, adr-0002-grpc-handler-signature
---

# ADR 0003: 用泛型方法做注册入口

> TL;DR: `r.GET(pattern, h)` 由编译器从 h 推断 Req/Resp，调用点不写类型参数；代价是 Router 的注册方法不能抽象成接口。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

muxkit 需要类型安全的 handler 注册，同时希望调用点尽量短。Go 1.27 支持泛型方法，可以从函数参数推断类型参数。

## Decision

`Router.GET/POST/...` 和 `Handle` 都是泛型方法，签名形如：

```go
func (rt *Router) GET[Req, Resp any](pattern string, h HandlerFunc[Req, Resp], mws ...Middleware) *Route[Req, Resp]
```

调用点直接写 `r.GET("/users/{id}", h)`，不需要 `muxkit.GET[Req, Resp](r, ...)`。返回值 `Route[Req, Resp]` 继续保留类型信息，供链式元数据使用。

## Consequences

- 调用点简洁，Req/Resp 由编译器推断，写错会编译失败。
- `Route[Req, Resp]` 的链式调用全程保留类型。
- 泛型方法不能实现接口，所以 Router 的注册方法无法抽象成接口；需要接口时只能包一层非泛型适配。
- 需要 Go 1.27+，低版本无法编译。

## Alternatives

- **包级泛型函数** `web.GET[Req, Resp](r, pattern, h)`：可行，但每次调用都要写类型参数。
- **`any` + 运行时断言**：调用点简单，但丢类型安全，错误推迟到运行期。
