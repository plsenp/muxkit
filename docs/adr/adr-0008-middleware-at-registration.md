---
id: adr-0008-middleware-at-registration
title: "ADR 0008: 中间件在注册时织入"
type: adr
status: deprecated
area: middleware
owners: shen
updated: 2026-12-04
related: core-api, adr-0002-grpc-handler-signature, adr-0009-global-middleware
---

# ADR 0008: 中间件在注册时织入

> TL;DR: 注册路由时把 scoped/路由级中间件包进 handler；全局中间件已移到 `ServeHTTP` 外层（见 ADR 0009）。
> 状态：部分被 [ADR 0009](adr-0009-global-middleware.md) 取代 ｜ 负责人：shen ｜ 核对：2026-12-04

> 修订说明：本 ADR 的“全局中间件也在注册时织入”已被 ADR 0009 取代。
> 目前只有 Group scoped 和路由级中间件在注册时织入；全局中间件在 `ServeHTTP` 外层包裹 `ServeMux`。

## Context

中间件需要两种作用域：全局（recover、access log）和路由级（鉴权、限流）。路由级中间件不应该靠路径前缀事后匹配，因为前缀会变，且容易误伤。中间件还应保持标准 `net/http` 形状，方便复用现有实现。

## Decision

注册路由时立即把中间件包进最终 handler：

- 路由级中间件先包（内层），全局中间件后包（外层）；
- 执行顺序为全局 → 路由级 → handler；
- `Use`/`WithMiddleware` 只影响之后注册的路由；
- `Group` 创建时复制父 Router 当时的中间件，之后父级追加不影响它。

## Consequences

- 执行顺序确定，没有每请求的中间件匹配开销。
- 全局 `recover`/access log 能兜住路由级中间件自身的问题。
- 路由级中间件在绑定之前执行，可以短路请求，不解析 body。
- 必须在注册前配置；注册后追加不会生效，容易踩坑。
- `Group` 的中间件是快照语义，不是动态继承。

## Alternatives

- **运行时按路径匹配中间件**：灵活，但顺序和作用域难预测，每请求还有匹配开销。
- **每请求重建中间件链**：简单，但有分配开销，也无法在注册时发现配置问题。
