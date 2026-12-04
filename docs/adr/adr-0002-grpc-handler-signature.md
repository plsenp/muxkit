---
id: adr-0002-grpc-handler-signature
title: "ADR 0002: handler 签名与 gRPC 一元方法一致"
type: adr
status: active
area: handler
owners: shen
updated: 2026-12-04
related: overview-architecture, core-api, rendering, error-mapping, adr-0005-protobuf-codegen
---

# ADR 0002: handler 签名与 gRPC 一元方法一致

> TL;DR: 统一用 `func(context.Context, *Req) (*Resp, error)`，让同一个业务实现同时注册 gRPC 和 HTTP。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

同一套业务逻辑通常既要通过 gRPC 暴露，也要通过 HTTP 暴露。如果 HTTP 使用 `http.Handler` 风格，业务层就要维护两套入口或写适配器。gRPC 一元方法生成出来的签名是 `func(context.Context, *Req) (*Resp, error)`。

## Decision

`HandlerFunc[Req, Resp]` 固定为 gRPC 一元方法的签名。路由注册方法只接受这种 handler；响应写入由 Renderer 负责，错误由 ErrorMapper 负责。

## Consequences

- 同一个实现可以同时注册 `grpc.Server` 和 `muxkit.Router`。
- handler 没有 `http.ResponseWriter`，状态码和响应头必须通过 `HandlerContext` 设置。
- 错误不能直接写响应，统一走 ErrorMapper，错误响应格式一致。
- 流式 RPC 无法适配；插件会跳过流式方法。

## Alternatives

- **`http.Handler` 风格**：与 gRPC 不兼容，业务要实现两套。
- **自定义 `func(ctx, req) (resp, error)`**：与 gRPC 生成签名只差类型名，仍需适配层，收益有限。
