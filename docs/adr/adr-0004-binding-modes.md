---
id: adr-0004-binding-modes
title: "ADR 0004: 三种绑定模式互斥"
type: adr
status: active
area: binding
owners: shen
updated: 2026-12-04
related: binding, protoc-plugin, adr-0005-protobuf-codegen
---

# ADR 0004: 三种绑定模式互斥

> TL;DR: 显式 `Params/Body`、struct tag、`BindFunc` 三选一；优先级 `BindFunc > 显式 > tag`，避免同一字段被多套规则争夺。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

muxkit 要同时覆盖三类输入：

- protobuf 生成的结构体没有 path/query tag，映射来自 `google.api.http`；
- 手写 REST 结构体适合用 struct tag；
- 有些结构体来自外部包，不能改 tag，需要在路由上显式声明映射。

如果多套规则同时生效，同一个字段可能被 body、path、query 反复覆盖，行为难以解释。

## Decision

三种模式互斥，选择顺序固定：

1. `Route.BindFunc` → 零反射、零 tag；
2. 有 `Params` 或 `Body` → 显式模式，完全按声明走；
3. 两者都空 → tag 模式。

默认 Binder 在显式模式下不再读 struct tag；`BindFunc` 又优先于任何 Binder。

## Consequences

- 行为可预测，同一条路由只有一套绑定规则。
- protobuf 路线可以做到运行期零反射。
- 传统路线零配置，写 tag 即可。
- 模式选择是隐式的（看有没有 `Params/Body`），文档必须讲清；新增字段时不要误加 `Body` 把整条路由切到显式模式。

## Alternatives

- **混合 tag 和显式声明**：灵活，但同字段冲突时无法解释，也难生成文档。
- **只用反射**：无法处理没有 tag 的 protobuf 结构体，性能也更差。
- **只用代码生成**：手写 API 也要跑生成器，接入成本过高。
