---
id: adr-0005-protobuf-codegen
title: "ADR 0005: protobuf 路线用代码生成绑定"
type: adr
status: active
area: protobuf
owners: shen
updated: 2026-12-04
related: protoc-plugin, binding, rendering, adr-0002-grpc-handler-signature, adr-0006-adapter-modules
---

# ADR 0005: protobuf 路线用代码生成绑定

> TL;DR: `google.api.http` 已在生成期给出 path/body/query 映射，插件直接生成完整绑定函数；运行期零反射，响应用 protojson。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

- protobuf 生成的结构体没有 `path`/`query` tag。
- `ServeMux` 的 path 参数只能 `PathValue` 逐个取，不像 query/header 能整体交给 form 库。
- 反射绑定无法知道 proto 字段的 wire 名和 `body` 映射；兜底反射会静默丢参数。
- `protojson` 与 `encoding/json` 的 JSON 约定不同：`int64` 输出字符串、enum 输出名字、零值省略。

## Decision

`protoc-gen-go-muxkit` 生成完整绑定函数：

- 顺序固定为 body → path → query；
- 通过 `Route.BindFunc` 注册，绕过 Binder 和 tag；
- 同时生成 `XxxHandler` 接口和 `RegisterXxxRoutes`；
- 响应统一挂 `muxkit.ProtoJSONRenderer{}`；
- 不生成校验、OpenAPI 元数据或渲染函数；
- 生成期错误（body 不是 message、path 参数找不到）让 protoc 失败，不退化。

## Consequences

- 运行期零反射、行为可预测，绑定成本低。
- 生成代码量增加；插件要处理 proto3 optional、repeated、enum、bytes。
- 校验交给 protovalidate，文档交给 gnostic，插件保持单一职责。
- 生成绑定直接 `io.ReadAll`，不继承核心默认 Binder 的 1 MiB 上限。

## Alternatives

- **运行期反射 proto 描述符**：少生成代码，但慢且复杂，仍要自己处理 body/query 划分。
- **grpc-gateway**：成熟，但引入另一套网关运行时；本项目想复用 handler 签名而不是做网关。
- **只生成路由不生成绑定**：protobuf 结构体没有 tag，参数会丢。
