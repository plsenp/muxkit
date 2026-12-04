---
id: start-developer
title: 接手与改代码
type: start
status: active
area: docs
owners: shen
updated: 2026-12-04
related: overview-architecture, core-api, binding, rendering, error-mapping, validation, openapi, protoc-plugin
---

# 接手与改代码

> 目标：30 秒内知道先读哪几篇。
> 先读：[overview-architecture](../overview/architecture.md) → [core-api](../reference/core-api.md) → [binding](../reference/binding.md)。

## 按任务找文档

| 我要做什么 | 先读 |
|---|---|
| 理解整体结构和请求生命周期 | [overview-architecture](../overview/architecture.md) |
| 新增/修改 Router、Route API | [core-api](../reference/core-api.md) |
| 改 path/query/header/body 绑定 | [binding](../reference/binding.md)、[ADR 0004](../adr/adr-0004-binding-modes.md) |
| 改错误状态码或响应体 | [error-mapping](../reference/error-mapping.md) |
| 改响应渲染、HandlerContext | [rendering](../reference/rendering.md) |
| 接入或修改校验器 | [validation](../reference/validation.md) |
| 改 OpenAPI 适配器 | [openapi](../reference/openapi.md) |
| 改 protoc 插件 | [protoc-plugin](../reference/protoc-plugin.md)、[ADR 0005](../adr/adr-0005-protobuf-codegen.md) |
| 改路由匹配/冲突行为 | [ADR 0001](../adr/adr-0001-serve-mux.md)、[ADR 0007](../adr/adr-0007-registration-panic.md) |
| 改中间件语义 | [core-api](../reference/core-api.md)、[ADR 0008](../adr/adr-0008-middleware-at-registration.md) |

## 代码地图

| 路径 | 职责 |
|---|---|
| `router.go` | Router、Option、注册方法、请求生命周期 |
| `route.go` | RouteMeta、ParamSpec/BodySpec、链式 API、BindFunc |
| `binder.go` | 默认 Binder：tag 模式、显式模式、请求体解码 |
| `field.go` | 字段路径寻址、类型提取、字符串到字段的转换 |
| `error.go` | HTTPError、BindError、ValidationError、默认错误映射 |
| `render.go` | Renderer、JSONRenderer、ProtoJSONRenderer、HandlerContext |
| `validate.go` | Validator 接口、NopValidator |
| `adapter/validator` | go-playground/validator v10 适配器 |
| `adapter/kinopenapi` | OpenAPI 3.1 文档生成适配器 |
| `cmd/protoc-gen-go-muxkit` | protobuf 路由/绑定代码生成插件 |
| `example` | 两条路线的端到端示例和测试 |

## 先跑什么

```bash
go test ./...
(cd adapter/kinopenapi && go test ./...)
(cd adapter/validator && go test ./...)
(cd cmd/protoc-gen-go-muxkit && go test ./...)
(cd example && go test ./...)
go run ./tools/docsgen -check
go run ./tools/issue check
```

## 改代码时的硬约束

- Go 1.27+：注册 API 依赖泛型方法。
- 路由冲突必须在启动时 panic，不要加 recover 兜底。
- 中间件在注册时织入：`Use` 只影响后续路由；`WithMiddleware` 是 `New` 的选项，天然在注册前生效。
- 三种绑定模式互斥；不要在 tag 模式里混入显式 `Params`/`Body` 的预期。
- `BindFunc` 优先级高于自定义 `Binder`。
- 默认 Binder 的 JSON 请求体上限是 1 MiB；protobuf 生成绑定不应用该上限。
