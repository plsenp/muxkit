---
id: start-product
title: 能力边界
type: start
status: active
area: docs
owners: shen
updated: 2026-12-04
related: overview-architecture, core-api, openapi, protoc-plugin
---

# 能力边界

> 一句话：muxkit 是 `net/http.ServeMux` 之上的类型安全路由层，不是完整 Web 框架。
> 先读：[overview-architecture](../overview/architecture.md)。

## 提供什么

| 能力 | 说明 |
|---|---|
| 类型安全注册 | `r.GET(pattern, handler)`，Req/Resp 从 handler 推断 |
| 参数绑定 | path / query / header / JSON、form、multipart body |
| 可插拔校验 | `Validator` 接口；默认不校验 |
| 可插拔渲染 | `Renderer` 接口；JSON 与 protojson 两套默认实现 |
| 错误映射 | 业务错误 → HTTP 状态码 + 统一 JSON 错误体；默认 404/405 也是 JSON |
| 标准中间件 | `func(http.Handler) http.Handler`，支持全局、Group 和路由级；全局覆盖 404/405 |
| 错误处理扩展 | 可定制 NotFound/MethodNotAllowed，可选 Recovery 捕获 panic |
| 路由元数据 | `Routes()` 暴露 Method/Pattern/类型/文档字段 |
| OpenAPI 3.1 | 独立 adapter，基于 kin-openapi |
| protobuf 路线 | protoc 插件生成 Handler、注册函数和零反射绑定 |

## 不做什么

- 不实现 gRPC server，只复用 gRPC 一元方法的签名。
- 不支持流式 RPC。
- 不内置校验规则；`NopValidator` 是默认值。
- 不内置 OpenAPI；需要时引入 `adapter/kinopenapi`。
- 不生成 protobuf 的 OpenAPI；这条路线建议交给 gnostic。
- 不维护路由树；匹配、优先级、冲突判定都交给 `http.ServeMux`。
- 不提供 ORM、模板、session、依赖注入、配置加载。
- 不提供自动限流/熔断；Recovery 只负责 panic → 500，日志/上报通过 `RecoveryWithHandler` 接入。

## 兼容性

- Go 1.27+。
- 路由 pattern 使用 Go 1.22+ `ServeMux` 语法：`{id}`、`{path...}`、`{$}`。
- 中间件是标准 `net/http` 形状，可与现有中间件混用。
- 全局中间件覆盖 404/405 和 `Mux()` 原始 handler；root `Use` 必须在路由注册/服务前调用。
- 默认 404/405 返回 JSON；`NotFound(nil)` / `MethodNotAllowed(nil)` 可回退标准库文本。
- 两条路线可以在同一个 Router 中共存，但同一条路由只能用一种绑定模式。

## 稳定性

项目处于早期（v0.x），API 可能调整。判断当前行为以 [reference](../reference/core-api.md) 和 [ADR](../adr/adr-0001-serve-mux.md) 为准；`archive/` 只代表历史。
