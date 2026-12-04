---
id: core-api
title: 核心 API
type: reference
status: active
area: core
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: binding, rendering, error-mapping, validation, adr-0001-serve-mux, adr-0002-grpc-handler-signature, adr-0003-generic-method-registration, adr-0007-registration-panic, adr-0008-middleware-at-registration
---

# 核心 API

> TL;DR: `muxkit.New()` 得到 `*Router`；`r.GET/POST/...` 是泛型方法，Req/Resp 从 handler 推断；`Route` 链式补充元数据和路由级覆盖；中间件在注册时织入。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 类型

| 类型 | 定义 | 用途 |
|---|---|---|
| `HandlerFunc[Req, Resp]` | `func(context.Context, *Req) (*Resp, error)` | 唯一支持的 handler 形状，与 gRPC 一元方法一致 |
| `Middleware` | `func(http.Handler) http.Handler` | 标准 net/http 中间件 |
| `Router` | 包装 `*http.ServeMux` | 注册、分组、中间件、请求生命周期 |
| `Route[Req, Resp]` | 注册返回值 | 链式补充文档字段和路由级覆盖 |
| `RouteMeta` | 单条路由元数据 | 绑定、OpenAPI、自定义生成器读取 |
| `HandlerContext` | 请求级响应副通道 | 设置状态码和响应头 |

## 构造与默认值

```go
r := muxkit.New()
```

| 配置 | 默认值 | 覆盖方式 |
|---|---|---|
| Binder | `defaultBinder`，strict JSON | `WithBinder`、`Route.Binder`、`Route.BindFunc` |
| 最大请求体 | `DefaultMaxBodyBytes`（1 MiB） | `WithMaxBodyBytes(n)` |
| Validator | `NopValidator` | `WithValidator`、`Route.Validator` |
| Renderer | `JSONRenderer` | `WithRenderer`、`Route.Renderer` |
| ErrorMapper | `DefaultErrorMapper` | `WithErrorMapper` |
| 中间件 | 空 | `WithMiddleware`、`Use`、注册方法的路由级参数 |
| strictBody | `true` | `WithStrictBody(false)` |

`Option` 在 `New` 时应用；`Group` 会复制当时的 binder/validator/renderer/error mapper/strictBody/maxBody 和中间件切片。

## Router 方法

| 方法 | 行为 |
|---|---|
| `New(opts ...Option) *Router` | 创建 Router，应用默认实现 |
| `Group(prefix string) *Router` | 派生带前缀的子路由，共享底层 `ServeMux`，复制当时的中间件和配置 |
| `Use(mws ...Middleware)` | 追加中间件，只影响后续注册的路由 |
| `Handle(method, pattern, h, mws...)` | 所有注册方法的实现；method 直接拼进 ServeMux pattern |
| `GET/POST/PUT/PATCH/DELETE/HEAD/OPTIONS` | 便捷注册；`GET` 同时匹配 `HEAD` |
| `ServeHTTP(w, r)` | 让 Router 成为 `http.Handler` |
| `Mux() *http.ServeMux` | 暴露底层 Mux，挂非 muxkit handler |
| `Routes() []*RouteMeta` | 返回根 Router 的全部路由元数据，主要给文档生成器 |

`Routes()` 返回内部切片，调用方只读；不要修改元素或追加。

## Route 链式方法

注册返回 `*Route[Req, Resp]`，可以继续链式调用：

| 分类 | 方法 | 作用 |
|---|---|---|
| 显式绑定 | `Path(name, field)`、`Query(name, field)`、`Header(name, field)` | 声明请求参数到 Req 字段路径的映射 |
| 显式绑定 | `Body(field)` | `"*"` 表示整体，否则映射到指定字段 |
| 文档 | `OperationID`、`Summary`、`Description`、`Tags`、`MarkDeprecated` | 写入 `RouteMeta`，供 OpenAPI/生成器使用 |
| 覆盖 | `Binder`、`Validator`、`Renderer` | 只对这条路由生效 |
| 代码生成 | `BindFunc(fn)` | 用编译期函数替换绑定，优先级最高 |
| 元数据 | `Meta() *RouteMeta` | 读取内部元数据 |

完整绑定语义见 [binding](binding.md)。

## 路由 pattern 与冲突

- pattern 原样交给 `http.ServeMux`，使用 Go 1.22+ 语法：`/users/{id}`、`/files/{path...}`、`/exact/{$}`。
- Router 会把 method 拼成 `"GET /users/{id}"` 这样的 pattern；方法名按 ServeMux 约定大写。
- 路径 pattern 通常以 `/` 开头；Group 的前缀和子 pattern 会经 `joinPaths` 规范化斜杠（例如 `/v1/` + `/ping` → `/v1/ping`），并保留末尾 `/` 的子树语义。
- `GET` 注册同时匹配 `HEAD`，这是 ServeMux 的行为。
- 重叠 pattern 由 ServeMux 判定：能分出更具体的（如 `/a/b` 与 `/a/{x}`）可以共存；分不出胜负的冲突直接 panic。
- 冲突是启动阶段的程序员错误，库不 recover、不降级。见 [ADR 0007](../adr/adr-0007-registration-panic.md)。

## 中间件与 Group

执行顺序：

```text
Router 级中间件 → 路由级中间件 → handler
```

- 全局中间件在最外层，`recover`、access log 能兜住路由级中间件自己的问题。
- 路由级中间件通过注册方法的可变参数传入，只作用于那一条路由。
- 中间件在**注册时**包进 handler；`Use` 之后追加不会影响已注册路由，`WithMiddleware` 是 `New` 的选项、天然在注册前生效。
- `Group` 创建时复制父 Router 当时的中间件；之后父 Router 再 `Use` 不会影响这个 Group。
- 中间件在绑定之前执行，可以直接短路请求（例如鉴权失败返回 401），不会解析 body。
- 注意：未匹配的 404/405 由 `ServeMux` 直接处理，不经过 Router 级中间件（当前实现）。
- 中间件是标准 `net/http` 形状，可以直接复用现有中间件。

## HandlerContext

handler 不接收 `http.ResponseWriter`，需要设置状态码或响应头时用：

```go
muxkit.Ctx(ctx).SetStatus(http.StatusCreated)
muxkit.Ctx(ctx).Header().Add("Set-Cookie", "k=v; HttpOnly")
```

| 方法 | 行为 |
|---|---|
| `Ctx(ctx) *HandlerContext` | 取当前请求的上下文；在 muxkit 外返回 `nil` |
| `Request() *http.Request` | 原始请求 |
| `SetStatus(code int)` | 覆盖响应状态码；0 表示没设过 |
| `Status() int` | 读状态码，自定义 Renderer 用 |
| `Header() http.Header` | 响应头集合 |

`SetStatus`、`Status`、`Request` 对 nil 接收者安全；`Header()` 在 nil 时返回一个可写的临时 header，`Add`/`Set` 不会 panic，但不会发送。内置渲染器和错误路径都会应用这些头；自定义 Renderer 必须自己应用，否则头会丢失。详见 [rendering](rendering.md)。

## 怎么验证

```bash
go test ./...
```

覆盖点：`TestMiddlewareOrder_GlobalThenRoute`、`TestRouteLevelMiddleware_IsScoped`、`TestRouteMiddleware_CanShortCircuitBeforeBinding`、`TestDuplicateRoute_Panics`、`TestOverlappingPatterns_MostSpecificWins`、`TestAmbiguousConflict_Panics`、`TestCrossGroupConflict_Panics`、`TestGroup_Prefix`、`TestGroup_PathJoinNormalizesSlashes`、`TestHostPatternPreserved`、`TestHandlerContext_NilSafe`、`TestRoutes_ExposesMetadata`。

## 相关

- [binding](binding.md)
- [rendering](rendering.md)
- [error-mapping](error-mapping.md)
- [validation](validation.md)
- [ADR 0001](../adr/adr-0001-serve-mux.md)
- [ADR 0002](../adr/adr-0002-grpc-handler-signature.md)
- [ADR 0003](../adr/adr-0003-generic-method-registration.md)
