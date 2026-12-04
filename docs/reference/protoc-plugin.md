---
id: protoc-plugin
title: protoc 插件与 protobuf 路线
type: reference
status: active
area: protobuf
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: binding, rendering, openapi, core-api, adr-0005-protobuf-codegen, adr-0002-grpc-handler-signature
---

# protoc 插件与 protobuf 路线

> TL;DR: `protoc-gen-go-muxkit` 从 `google.api.http` 生成 `XxxHandler`、`RegisterXxxRoutes` 和零反射 `bindXxxRequest`；响应用 `ProtoJSONRenderer`；校验/文档不由插件生成。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 安装/构建

插件是独立 module：

```bash
cd cmd/protoc-gen-go-muxkit
go build -o "$(go env GOPATH)/bin/protoc-gen-go-muxkit" .
```

确保 `$(go env GOPATH)/bin` 在 `PATH` 中。也可以只在本仓库内构建到临时目录。

## 生成命令

以 `example/api` 为例（命令已在本仓库验证，生成的 `*.muxkit.go` 与 `example/pb` 一致）：

```bash
cd example/api
protoc -I . -I ../third_party \
  --go_out=../pb --go_opt=paths=source_relative \
  --go-grpc_out=../pb --go-grpc_opt=paths=source_relative \
  --go-muxkit_out=../pb --go-muxkit_opt=paths=source_relative,muxkit_import=github.com/plsenp/muxkit \
  user.proto optional.proto
```

- `--go-muxkit_opt=muxkit_import=...` 覆盖生成代码里的核心库 import path；默认是 `github.com/plsenp/muxkit`。
- `paths=source_relative` 让输出与 proto 文件同目录结构（这里是 `../pb`）。
- 需要 `google/api/annotations.proto`；示例把它放在 `example/third_party`。

## 生成什么

对每个包含可注册方法的 service，生成一个 `*.muxkit.go`：

| 产物 | 作用 |
|---|---|
| `XxxHandler` 接口 | 与 `protoc-gen-go-grpc` 的 `XxxServer` 方法签名一致（不含 mustEmbed）；同一个实现可同时注册 gRPC 和 HTTP |
| `RegisterXxxRoutes(r *muxkit.Router, srv XxxHandler)` | 按 `google.api.http` 注册路由，链式挂 `BindFunc` 和 `ProtoJSONRenderer` |
| `bindXxxRequest` | 完整绑定函数：body → path → query，零反射、零 tag |

`XxxHandler` 包含 service 的所有一元方法，**包括没有 HTTP 注解的方法**；`RegisterXxxRoutes` 只为带 `google.api.http` 的方法注册路由。流式方法被跳过。

## 绑定规则

### body

| 注解 | 行为 |
|---|---|
| `body: "*"` | `protojson.Unmarshal` 到整个 Req |
| `body: "user"` | 初始化 `dst.User`（nil 时），`protojson.Unmarshal` 到该 message 字段 |
| 无 body，方法为 POST/PUT/PATCH | 按 `body: "*"` 处理（REST 惯例） |
| 无 body，其他方法 | 不读 body |
| body 指向标量 | protoc 生成失败；body 只能是 message 字段或 `*` |

body 先解码，path/query 后覆盖。`body: "*"` 时不再生成 query 绑定。

### path

- 从 URL 模板提取 `{name}`、`{name=...}`、`{name...}` 的参数名。
- 在输入 message 中按 proto 字段名或 JSON 名查找字段。
- 找不到字段 → protoc 生成失败，不静默丢参数。
- 生成 `r.PathValue(name)` 读取；空值跳过。
- 支持标量、enum、bytes 和 proto3 optional 指针。

### query

- 使用 proto 字段的 JSON 名作为 query key（例如 `page_size` → `pageSize`）。
- 跳过：path 已使用的字段、`body` 指向的字段、嵌套 message、map、以及 `body: "*"` 时的所有 query。
- 支持标量、enum、bytes（base64）、repeated 标量。
- enum 接受数字或 proto 枚举名。
- 解析失败返回 `*muxkit.BindError`，默认 400；不会静默留零值。

### proto3 optional

- optional 字段在 Go 里是指针。
- 没传 → 保持 nil；传了零值（空串/0/false/枚举零值）→ 分配并写入。
- body 里的 presence 由 `protojson` 决定：只有 JSON 中出现的字段才有值。
- 插件显式声明支持 `FEATURE_PROTO3_OPTIONAL`，否则 protoc 会拒绝生成。

## 不生成什么

| 不生成 | 原因/替代 |
|---|---|
| 参数校验 | 建议 buf protovalidate，约束写在 proto 里 |
| OpenAPI 文档/OperationID/Tags/Summary | 建议 gnostic 直接从 proto 生成 |
| 响应渲染函数 | 统一用 `muxkit.ProtoJSONRenderer` |
| 流式 RPC | handler 形状只支持一元方法 |
| 请求体大小限制 | 生成绑定直接 `io.ReadAll`；`WithMaxBodyBytes` 不作用于 `BindFunc`，需要时在中间件/网关限制 |

## 错误处理

- 生成期错误（body 不是 message、path 参数找不到）会调用 `gen.Error`，让 protoc 失败；不会退化成反射绑定，避免参数静默丢失。
- 运行期绑定错误统一包成 `*muxkit.BindError`，默认 400。
- 业务错误由 handler 返回，走 [error-mapping](error-mapping.md)。

## 怎么验证

```bash
cd example && go test ./...
```

覆盖点：`TestProtobuf_GetUser_PathAndQuery`、`TestProtobuf_CreateUser_Body`、`TestProtobuf_UpdateUser_BodyFieldPlusPath`、`TestProtobuf_AdditionalBinding`、`TestProtobuf_Query_EnumAndRepeated`、`TestProtobuf_Query_EnumByNumber`、`TestProtobuf_Query_InvalidValue` 和 `example/optional_test.go` 全部用例。

## 相关

- [binding](binding.md)
- [rendering](rendering.md)
- [openapi](openapi.md)
- [core-api](core-api.md)
- [ADR 0005](../adr/adr-0005-protobuf-codegen.md)
- [ADR 0002](../adr/adr-0002-grpc-handler-signature.md)
