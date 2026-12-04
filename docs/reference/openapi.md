---
id: openapi
title: OpenAPI 文档生成
type: reference
status: active
area: openapi
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, binding, protoc-plugin, adr-0006-adapter-modules
---

# OpenAPI 文档生成

> TL;DR: `adapter/kinopenapi` 从 `Router.Routes()` 的元数据生成 OpenAPI 3.1.0；支持 Build 和 Serve；只覆盖传统 struct tag 路线，protobuf 路线请过滤掉。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 用法

```go
import (
    "github.com/getkin/kin-openapi/openapi3"
    "github.com/plsenp/muxkit/adapter/kinopenapi"
)

doc, err := kinopenapi.Build(r, &openapi3.Info{Title: "用户服务", Version: "v1"},
    kinopenapi.WithServers(&openapi3.Server{URL: "http://localhost:8080"}),
    kinopenapi.WithValidation(true),
)

kinopenapi.Serve(r, "/openapi.json", &openapi3.Info{Title: "用户服务", Version: "v1"},
    kinopenapi.WithValidation(true),
)
```

- `Build` 返回 `*openapi3.T`，适合自己序列化、后处理或动态生成。
- `Serve` 在调用时构建一次文档并缓存 JSON，挂到 `r.Mux()` 的 `GET pattern` 上；必须在所有 muxkit 路由注册完成后调用。
- `Serve` 构建/校验/序列化失败会 panic，避免把坏文档留到线上。
- 适配器是独立 module，依赖 `github.com/getkin/kin-openapi`；核心不依赖它。

## 从路由元数据推导什么

| OpenAPI 部分 | 来源 |
|---|---|
| path | `RouteMeta.Pattern`，转换 `{x...}`、`{x=...}`、`{$}` |
| method | `RouteMeta.Method` |
| operationId/summary/description/tags/deprecated | Route 链式元数据 |
| path/query/header 参数 | 显式 `Params` 优先；否则从 `path/query/header` tag 推导 |
| 参数 required | path 总是 true；tag 推导时 query/header 还看 `validate:"required"`；显式 ParamSpec 的 query/header 不读 validate |
| requestBody | `AllowsBody()` 且 `ReqType != nil`；`Body.Field` 非 `*` 时用字段类型，否则整体 ReqType；固定 `application/json`、required |
| 成功响应 | 固定 200，schema 为 `RespType` |
| 错误响应 | default，schema 为 `muxkit.ErrorBody` |
| components/schemas | 具名 struct 进入 components；循环引用收敛为 `$ref` |

`paramsFromTags` 扫描 Req 的 JSON 可见字段，并展开匿名嵌入；非匿名嵌套字段仍用显式 `ParamSpec`（`Path/Query/Header`）并写字段路径。嵌入字段的 `json:"-"` 不会进入 schema，但 path/query/header tag 仍可用于参数推导。

## Schema 映射

| Go 类型 | JSON Schema |
|---|---|
| `bool` | boolean |
| `int/int8/int16/int32` | integer/int32 |
| `int64` | integer/int64 |
| `uint*` | integer/int64 |
| `float32` | number/float |
| `float64` | number/double |
| `string` | string |
| `[]byte` | string/byte |
| slice/array | array |
| `map[string]T` | object + additionalProperties |
| `time.Time` | string/date-time |
| 具名 struct | `$ref` 到 components |
| 匿名 struct | 内联 object |
| 指针 | nullable（OpenAPI 3.1 的 `null` 表达） |
| `interface{}` | 空 schema |

protobuf well-known types 只对三个类型做特殊处理（按类型全名匹配，不导入 protobuf）：`Timestamp` → date-time，`Duration` → duration，`Int64Value` → string。其他 WKT 会按普通 struct 展开，通常应把 protobuf 路线排除在 kinopenapi 之外。

## 选项

| 选项 | 作用 |
|---|---|
| `WithServers(...)` | 设置 `servers` |
| `WithTags(...)` | 预声明 tags |
| `WithRouteFilter(func(*RouteMeta) bool)` | 只保留符合条件的路由 |
| `WithValidation(bool)` | 生成后跑一遍 kin-openapi 校验；建议开启 |

`WithValidation` 的实现会先 `MarshalJSON`，再用 `Loader` 重新加载并 `Validate`；这是为了给程序化构建的 `$ref` 补上 `Value`，避免误报 unresolved。

## 已知边界

- 成功响应固定 200；handler 里 `SetStatus(201)` 不会反映到文档。
- requestBody 固定 `application/json`；form/multipart 不会生成对应 content。
- `Serve` 使用缓存的文档；`Serve` 之后新增路由不会反映，需要重新构建/启动。动态文档请直接用 `Build`。
- `Serve` 直接使用底层 `Mux`，只经过全局中间件；绕过路由级中间件、绑定、错误映射和 `HandlerContext`。
- protobuf 路线的参数映射写在 `google.api.http` 里，kinopenapi 的反射推导看不到；用 `WithRouteFilter` 排除，文档交给 gnostic。
- 不支持安全方案、回调、links 等 OpenAPI 特性；需要时对 `Build` 返回的文档做后处理。

## 怎么验证

```bash
cd adapter/kinopenapi && go test ./...
cd example && go test ./...
```

覆盖点：`TestBuild_PassesOpenAPIValidation`、`TestBuild_PathsAndParameters`、`TestBuild_RequestBodyAndComponents`、`TestBuild_CircularReference`、`TestToOpenAPIPath`、`TestServe`、`TestBuild_EmbeddedSchemaAndParams`、`TestServe_BuildsOnce`、`example` 的 `TestOpenAPI_LegacyOnly`。

## 相关

- [core-api](core-api.md)
- [binding](binding.md)
- [protoc-plugin](protoc-plugin.md)
- [ADR 0006](../adr/adr-0006-adapter-modules.md)
