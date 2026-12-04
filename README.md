# muxkit

在 `net/http.ServeMux`（Go 1.22 增强路由）之上提供类型安全的 handler 注册、自动参数绑定，以及可插拔的校验、渲染与 OpenAPI 文档生成。

## 核心约定

handler 签名与 gRPC 生成的服务方法一致：

```go
func(ctx context.Context, req *Req) (*Resp, error)
```

同一个实现既可以作为 gRPC service 注册，也可以挂到 HTTP 路由上。

## 快速开始

```go
type GetUserReq struct {
	ID string `path:"id"`
}

type User struct {
	ID string `json:"id"`
}

r := muxkit.New()
r.GET("/users/{id}", func(ctx context.Context, req *GetUserReq) (*User, error) {
	return &User{ID: req.ID}, nil
})
http.ListenAndServe(":8080", r)
```

## 特性

- 类型安全的路由注册：`r.GET(pattern, handler)` / `r.POST(...)`，类型由 handler 推断
- 自动请求参数绑定（path / query / header / body）
- 可插拔的请求校验（Validator）与响应渲染（Renderer）
- 统一错误映射（ErrorMapper）
- 配套 OpenAPI 3.1 生成与 go-playground/validator 适配器
- protobuf 路线：从 `google.api.http` 生成路由和零反射绑定
- 标准 net/http 中间件形状

## 要求

- Go 1.27+

## 文档

- [接入指南](docs/start/integrator.md)
- [架构与请求生命周期](docs/overview/architecture.md)
- [完整索引](docs/INDEX.md)

## License

[MIT](LICENSE)
