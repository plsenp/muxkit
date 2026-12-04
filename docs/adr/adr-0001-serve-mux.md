---
id: adr-0001-serve-mux
title: "ADR 0001: 基于 net/http.ServeMux 而不是自研路由"
type: adr
status: active
area: routing
owners: shen
updated: 2026-12-04
related: overview-architecture, core-api, adr-0007-registration-panic
---

# ADR 0001: 基于 net/http.ServeMux 而不是自研路由

> TL;DR: 路由匹配、路径参数、优先级和冲突判定全部交给 Go 1.22+ 的 `http.ServeMux`；muxkit 只做类型安全的注册和请求处理。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

Go 1.22 的 `ServeMux` 已经支持方法匹配、`{id}` 路径参数、`{path...}` 通配符、`{$}` 结束锚点和“最具体优先”规则。muxkit 的目标是类型安全 handler 和绑定/渲染，不是重新实现路由树。自研路由会带来匹配语义、冲突检测和性能调优的长期维护成本。

## Decision

`Router` 内部持有 `*http.ServeMux`，注册时把 `method + " " + pattern` 交给它；`ServeHTTP` 直接委托。路径 pattern 原样使用 ServeMux 语法。

## Consequences

- 路由行为与标准库一致，减少意外差异。
- 不需要额外路由依赖，也不维护路由树。
- 冲突判定、最具体优先、`GET` 自动匹配 `HEAD` 都由标准库决定。
- 受 ServeMux 语法和匹配规则约束，不能自定义优先级或正则路由。
- 注册冲突直接 panic（见 [ADR 0007](adr-0007-registration-panic.md)）。

## Alternatives

- **chi / gin / echo**：成熟，但引入额外依赖，且它们的 handler 形状与 gRPC 签名不一致。
- **自研路由树**：可控，但要长期维护匹配、冲突、参数提取和性能；与项目目标不符。
