---
id: start-operator
title: 运行与排障
type: start
status: active
area: docs
owners: shen
updated: 2026-12-04
related: overview-architecture, binding, error-mapping, openapi, protoc-plugin
---

# 运行与排障

> muxkit 是一个库，没有常驻生产进程。这里的“运维”指跑示例、跑测试和定位接入问题。
> 先读：[overview-architecture](../overview/architecture.md) → [error-mapping](../reference/error-mapping.md)。

## 跑示例

```bash
cd example
go run .
```

服务监听 `:8080`，OpenAPI 文档在 `http://localhost:8080/openapi.json`。示例同时挂了两条路线：

- protobuf 路线：`/v1/users...`、`/v1/search`、`/v1/profiles...`
- 传统路线：`/legacy/users/{id}`

## 跑测试

每个 module 独立：

```bash
go test ./...
(cd adapter/kinopenapi && go test ./...)
(cd adapter/validator && go test ./...)
(cd cmd/protoc-gen-go-muxkit && go test ./...)
(cd example && go test ./...)
```

文档检查：

```bash
go run ./tools/docsgen -check
```

## 常见现象

| 现象 | 先查 |
|---|---|
| 404 | 默认返回 JSON `not_found`；检查 pattern、Group 前缀、method。`GET` 注册同时匹配 `HEAD`。全局中间件会执行。 |
| 405 | 默认返回 JSON `method_not_allowed` 并带 `Allow`；检查注册的 method。 |
| 400 + `invalid_argument` | 绑定失败：query/path 类型不对、JSON 未知字段（默认 strict）、不支持的 Content-Type、JSON 尾随数据。见 [binding](../reference/binding.md)。 |
| 413 + `request_too_large` | 请求体超过默认 Binder 的上限；默认 1 MiB，可用 `WithMaxBodyBytes` 调整。 |
| 422 + `details` | 校验失败：看 `details[].field/message`；默认校验器是 Nop，需要显式接入。见 [validation](../reference/validation.md)。 |
| 500 + `internal` | 未识别的业务错误、5xx `HTTPError` 或 Recovery 捕获的 panic；响应故意隐藏内部细节，去服务日志看原始 error。 |
| OpenAPI 里没有 protobuf 路由 | 预期行为。protobuf 参数映射在 `google.api.http` 里，反射推导看不到；用 `WithRouteFilter` 排除，文档交给 gnostic。见 [openapi](../reference/openapi.md)。 |
| OpenAPI 端点没经过路由级中间件 | `kinopenapi.Serve` 挂在底层 `ServeMux` 上：全局中间件会执行，但路由级中间件、绑定和 `ErrorMapper` 不会。 |
| OpenAPI 文档不更新 | `kinopenapi.Serve` 在调用时构建一次；在它之后注册的路由不会反映，需要重新构建/重启。 |
| protoc 生成失败 | 检查 `body` 是否指向 message 字段或 `*`，path 参数是否在 message 中存在；插件必须支持 proto3 optional。见 [protoc-plugin](../reference/protoc-plugin.md)。 |
| panic 被 Recovery 捕获 | 默认返回 500 JSON `internal`；需要日志/上报时用 `RecoveryWithHandler`。panic 发生在响应已写出之后无法修复。 |
| 请求体太大被拒绝 | 默认 Binder 的 JSON 上限是 1 MiB，超限返回 413；用 `WithMaxBodyBytes` 调整。protobuf 生成绑定直接 `io.ReadAll`，不读取这个配置，需要中间件/网关限制。 |

## 升级注意

- `go.mod` 要求 Go 1.27；注册 API 使用泛型方法。
- 核心 API 仍在早期，升级前先看 [INDEX](../INDEX.md) 里更新过的 reference/ADR。
- 发布前至少跑完上面的全部测试和 `docsgen -check`。
