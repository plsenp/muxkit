---
id: adr-0009-global-middleware
title: "ADR 0009: 全局中间件覆盖未匹配路由"
type: adr
status: active
area: middleware
owners: shen
updated: 2026-12-04
related: core-api, error-mapping, overview-architecture, adr-0001-serve-mux, adr-0008-middleware-at-registration
---

# ADR 0009: 全局中间件覆盖未匹配路由

> TL;DR: 全局中间件移到 `ServeHTTP` 外层包裹 `ServeMux`，因此覆盖 404/405 和 `Mux()` 原始 handler；路由/Group 中间件仍逐路由织入。默认 404/405 改为 JSON，并支持定制与可选 Recovery。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

在 ADR 0008 中，中间件在注册路由时逐条包进 handler。这个模型对匹配路由有效，但有两个问题：

- 未匹配路由直接由 `ServeMux` 处理，access log、recover、CORS、鉴权等全局中间件不会执行；
- 404/405 返回 `text/plain`，与 `ErrorBody` 错误格式不一致，且无法定制。

Gin 的 `Engine.Use` 明确覆盖 404/405/static files；chi 的全局中间件链包住路由，并提供 `NotFound`/`MethodNotAllowed`。muxkit 想借鉴这些行为，但仍然使用 `ServeMux` 做匹配。

`ServeMux` 没有 404/405 的 hook，且 `Handler(r)` 的 pattern 对 404 和“方法不允许”都是空字符串，无法直接区分。

## Decision

- 把中间件分为两层：
  - **全局中间件**：`WithMiddleware` 和 root 的 `Use`，在 `ServeHTTP` 外层包裹 `ServeMux`，覆盖匹配路由、404/405 和 `Mux()` 原始 handler。
  - **scoped 中间件**：Group 的 `Use` 和注册方法的可变参数，只作用于对应路由。
- 全局中间件链在首次 `ServeHTTP` 时构建；路由注册或首次服务后 `Use` 直接 panic，避免“部分路由生效”的隐式行为。
- 默认 404/405 返回 `ErrorBody` JSON：`not_found` / `method_not_allowed`；405 保留标准库的 `Allow` header。
- 通过 `WithNotFoundHandler` / `WithMethodNotAllowedHandler` 或 Router 方法定制；传 nil 恢复标准库文本响应。
- 404/405 的改写通过包装 `ResponseWriter` 拦截 `ServeMux` 生成的 404/405；只有 `r.Pattern == ""` 时才拦截，业务 handler 自己的 404/405 不受影响。
- 包装器实现 `Unwrap`、`Flush`、`Hijack`、`Push`、`ReadFrom`，避免破坏常见流式/升级场景。
- 提供可选的 `Recovery()` / `RecoveryWithHandler()` 全局中间件。

## Consequences

- access log、recover、CORS、鉴权等全局能力现在能覆盖 404/405 和原始 `Mux` handler。
- `Use` 的语义更严格：root 的 `Use` 是全局配置，必须在路由注册/服务前调用；Group 的 `Use` 在注册该组路由后调用会 panic。
- 默认 404/405 响应从纯文本变成 JSON，是可见行为变化；`NotFound(nil)` / `MethodNotAllowed(nil)` 可回退。
- `Mux()` 原始 handler 会经过全局中间件，但不经过路由级中间件、绑定和 `ErrorMapper`。
- 包装 `ResponseWriter` 会改变可选接口的断言对象；通过委托和 `Unwrap` 保持兼容，但极端自定义 writer 仍需验证。
- Recovery 默认不启用；panic 发生在响应已写出之后时无法撤销已发送内容。

## Alternatives

- **保持 ADR 0008 的逐路由织入**：简单，但 404/405 永远绕过全局中间件，访问日志和恢复能力不完整。
- **用 `mux.Handler` 预匹配，未匹配时再定制**：不需要包装 writer，但每个请求都要二次路由匹配；拒绝。
- **自定义路由树**：才能原生支持 NotFound/MethodNotAllowed，但违背 ADR 0001。
- **保留 404/405 纯文本，只加中间件**：全局中间件能覆盖，但错误格式仍不统一。
