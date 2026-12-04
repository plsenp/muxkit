---
id: start-integrator
title: 接入 muxkit
type: start
status: active
area: docs
owners: shen
updated: 2026-12-04
related: overview-architecture, core-api, binding, protoc-plugin, validation, openapi, error-mapping, rendering
---

# 接入 muxkit

> 目标：把一个 Go HTTP 服务接到 muxkit 上。
> 先读：[overview-architecture](../overview/architecture.md) → [core-api](../reference/core-api.md)；用 proto 的话直接看 [protoc-plugin](../reference/protoc-plugin.md)。

## 选路线

| 你的情况 | 路线 | 需要什么 |
|---|---|---|
| 已有 proto / gRPC service | protobuf | `protoc-gen-go-muxkit` + `ProtoJSONRenderer`；校验/文档另配 |
| 手写 REST，结构体可控 | struct tag | 默认 Binder；可选 validator、kinopenapi |
| 结构体来自外部包，不能加 tag | 显式映射 | 在 Route 上写 `.Path/.Query/.Header/.Body` |
| 已有自己的绑定代码 | `BindFunc` | 传入 `func(*http.Request, *Req) error` |

两条路线的边界见 [overview-architecture](../overview/architecture.md)。不要在同一条路由上混用多种绑定方式。

## 最小例子

```go
package main

import (
	"context"
	"net/http"

	"github.com/plsenp/muxkit"
)

type GetUserReq struct {
	ID string `path:"id"`
}

type User struct {
	ID string `json:"id"`
}

func main() {
	r := muxkit.New()
	r.GET("/users/{id}", func(ctx context.Context, req *GetUserReq) (*User, error) {
		return &User{ID: req.ID}, nil
	})
	http.ListenAndServe(":8080", r)
}
```

要点：

- handler 签名固定为 `func(context.Context, *Req) (*Resp, error)`，见 [ADR 0002](../adr/adr-0002-grpc-handler-signature.md)。
- `*muxkit.Router` 本身实现 `http.Handler`，可以直接交给 `http.ListenAndServe`。
- 默认校验器是 `NopValidator`，不会自动校验；需要时接 [validation](../reference/validation.md)。
- 默认渲染器是 `JSONRenderer`；protobuf 路线必须换成 `ProtoJSONRenderer`。

## 常用能力

| 需要 | 看 |
|---|---|
| 路由注册、Group、中间件 | [core-api](../reference/core-api.md) |
| 自定义 404/405、Recovery | [core-api](../reference/core-api.md)、[error-mapping](../reference/error-mapping.md) |
| path/query/header/body 规则 | [binding](../reference/binding.md) |
| 错误状态码与响应体 | [error-mapping](../reference/error-mapping.md) |
| 自定义状态码/响应头/渲染 | [rendering](../reference/rendering.md) |
| go-playground/validator | [validation](../reference/validation.md) |
| OpenAPI 3.1 | [openapi](../reference/openapi.md) |
| proto + google.api.http | [protoc-plugin](../reference/protoc-plugin.md) |

## 依赖与版本

- Go 1.27+。
- 核心 module：`github.com/plsenp/muxkit`。核心的 `go.mod` 直接依赖 `github.com/go-playground/form/v4` 和 `google.golang.org/protobuf`。
- 适配器是独立 module：`adapter/validator`、`adapter/kinopenapi`；不需要就不要引入。
- protobuf 插件是独立 module：`cmd/protoc-gen-go-muxkit`。

示例工程 `example/` 通过 `replace` 指向本仓库的各个 module，可作为接入参考。
