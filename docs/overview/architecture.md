---
id: overview-architecture
title: 系统架构与请求生命周期
type: overview
status: active
area: architecture
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, binding, rendering, error-mapping, validation, openapi, protoc-plugin, adr-0001-serve-mux, adr-0006-adapter-modules, adr-0009-global-middleware
---

# 系统架构与请求生命周期

> TL;DR: muxkit 是 `http.ServeMux` 的薄封装：核心负责注册、绑定、校验、渲染和错误映射；OpenAPI、validator v10 和 protobuf 代码生成放在可选 module。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

- 核心是一个 `Router`，包装 `http.ServeMux`，不自己维护路由树。
- handler 签名与 gRPC 一元方法一致：`func(context.Context, *Req) (*Resp, error)`。
- 两条开发路线共用同一个 Router：
  1. **protobuf 路线**：proto + `google.api.http` → `protoc-gen-go-muxkit` 生成 Handler/注册/绑定；响应走 `ProtoJSONRenderer`。
  2. **传统路线**：手写 Req/Resp + struct tag；默认 Binder + 可选 validator/kinopenapi。
- 绑定有三种互斥模式：显式 `Params/Body`、struct tag、`BindFunc`。优先级 `BindFunc > 显式 > tag`。
- 核心的直接第三方依赖是 `go-playground/form/v4`（默认绑定）和 `google.golang.org/protobuf`（protojson 渲染）。

## 模块边界

| 路径 | 角色 | 关键依赖 |
|---|---|---|
| 仓库根 `muxkit` | 核心：Router/Route/Binder/Validator/Renderer/ErrorMapper | `form/v4`、`protobuf` |
| `adapter/validator` | 把 validator v10 接到 `muxkit.Validator` | `validator/v10` |
| `adapter/kinopenapi` | 从路由元数据生成 OpenAPI 3.1 | `kin-openapi` |
| `cmd/protoc-gen-go-muxkit` | 从 proto 生成路由、Handler、绑定 | `protogen`、`genproto` |
| `example` | 两条路线的可运行示例 | 以上全部 |

适配器和插件是独立 Go module，不需要就不要引入。设计理由见 [ADR 0006](../adr/adr-0006-adapter-modules.md)。

## 两条路线

| 维度 | protobuf 路线 | 传统路线 |
|---|---|---|
| 请求/响应类型 | protoc 生成的结构体 | 手写结构体 |
| 路由来源 | `google.api.http` 注解 | `r.GET(...)` 等调用 |
| 参数映射 | 插件生成 `BindFunc`，零反射 | 默认 Binder 读 struct tag |
| 校验 | 建议 protovalidate（本仓库未内置） | `adapter/validator` 或自定义 |
| 渲染 | `ProtoJSONRenderer` | `JSONRenderer` |
| OpenAPI | 建议 gnostic（本仓库未内置） | `adapter/kinopenapi` |
| 示例 | `example/pb/*.muxkit.go` | `example/main.go` 的 legacy 路由 |

两条路线能在同一个进程里共存；示例就是这么做的。

## 请求生命周期

```text
ServeHTTP
  → 全局中间件
  → http.ServeMux 匹配
      匹配路由 → Group scoped 中间件 → 路由级中间件 → serve
        1. 创建 HandlerContext，注入 request context
        2. 绑定：meta.bind（BindFunc）> 路由级 Binder > 全局 Binder
        3. 校验：路由级 Validator > 全局 Validator
        4. 调用 handler
        5. 渲染：路由级 Renderer > 全局 Renderer
        任一步返回 error：ErrorMapper → writeError（应用 HandlerContext 头）
      未匹配 → 404/405 默认 JSON 或自定义 handler
```

关键顺序：

- 全局中间件在 `ServeHTTP` 外层执行，覆盖匹配路由、404/405 和 `Mux()` 原始 handler。
- scoped/路由级中间件在绑定之前执行，所以鉴权失败可以直接短路，不解析 body。
- `Use` 在路由注册或首次 `ServeHTTP` 后 panic；Group 只复制当时的 scoped 中间件。见 [ADR 0009](../adr/adr-0009-global-middleware.md)。
- body 先解码，path/query 后覆盖，因此路径参数不会被 body 的零值抹掉。
- 成功路径和错误路径都会应用 `HandlerContext` 里的响应头。

## 关键约束

| 约束 | 后果 |
|---|---|
| Go 1.27+ | 注册 API 使用泛型方法；低版本无法编译 |
| 路由冲突 panic | 启动阶段暴露程序员错误，不兜底 500 |
| 全局/ scoped 中间件分层 | 全局在 ServeHTTP 外层；scoped 注册时织入；`Use` 后置会 panic |
| 绑定模式互斥 | 有 `Params`/`Body` 就不再读 tag；`BindFunc` 再优先 |
| 404/405 默认 JSON | 全局中间件覆盖；可用 NotFound/MethodNotAllowed 定制 |
| 注册期 fail fast | nil handler/BindFunc、空 method/pattern/参数名 panic；失败不写入 `Routes()` |
| OpenAPI adapter 绕过路由处理 | `kinopenapi.Serve` 只经过全局中间件；文档在 `Serve` 调用时构建并缓存 |

## 怎么验证

```bash
go test ./...
(cd adapter/kinopenapi && go test ./...)
(cd adapter/validator && go test ./...)
(cd cmd/protoc-gen-go-muxkit && go test ./...)
(cd example && go test ./...)
```

- `example/main_test.go` 覆盖两条路线的绑定、校验和 OpenAPI 过滤。
- `example/optional_test.go` 覆盖 proto3 optional 的 presence 语义。
- `muxkit_test.go` 覆盖中间件顺序、冲突 panic、BindFunc、Renderer 覆盖和 HandlerContext 响应头。
- `first_batch_test.go` 覆盖请求体上限、header 大小写、5xx 隐藏、Group 拼接、nil 安全。
- `second_batch_test.go` 覆盖全局中间件、404/405、自定义错误处理器和 Recovery。
- `third_batch_test.go` 覆盖嵌入字段绑定、注册失败回滚、注册期校验。
- `bench_test.go` 提供路由分发和 explicit 绑定的性能基线。

## 相关

- [core-api](../reference/core-api.md)
- [binding](../reference/binding.md)
- [rendering](../reference/rendering.md)
- [error-mapping](../reference/error-mapping.md)
- [ADR 0001：基于 ServeMux](../adr/adr-0001-serve-mux.md)
- [ADR 0006：适配器独立 module](../adr/adr-0006-adapter-modules.md)
- [ADR 0009：全局中间件与 404/405](../adr/adr-0009-global-middleware.md)
