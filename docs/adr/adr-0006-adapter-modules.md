---
id: adr-0006-adapter-modules
title: "ADR 0006: 适配器独立 module"
type: adr
status: active
area: architecture
owners: shen
updated: 2026-12-04
related: overview-architecture, validation, openapi, protoc-plugin
---

# ADR 0006: 适配器独立 module

> TL;DR: 核心只定义接口和默认实现；validator v10、kin-openapi、protoc 插件各自独立 module，按需引入。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

校验和 OpenAPI 是常见需求，但不同项目会选不同实现。如果核心直接依赖 `validator/v10` 和 `kin-openapi`，所有用户都要承担这些依赖和升级节奏。protoc 插件的 `protogen` 依赖也不应该进入运行时核心。

## Decision

- 核心定义 `Binder`、`Validator`、`Renderer`、`ErrorMapper` 接口，并提供默认实现。
- `adapter/validator`、`adapter/kinopenapi` 是独立 Go module。
- `cmd/protoc-gen-go-muxkit` 是独立 Go module。
- 仓库内 `example` 用 `replace` 指向本地 module，开发时不需要先发版。

## Consequences

- 用户只为用到的能力引入依赖。
- 各 adapter 独立升级，版本边界清楚。
- 核心仍直接依赖 `form/v4` 和 `protobuf`：默认 Binder 和 `ProtoJSONRenderer` 需要它们。
- 多 module 仓库的测试要逐个目录跑，不能只跑根目录的 `go test ./...`。

## Alternatives

- **单一 module 全量依赖**：接入简单，但把 kin-openapi/validator 强加给所有用户。
- **核心内置所有实现**：二进制更大，替换实现更难。
- **插件放核心 module**：`protogen` 依赖会进入核心，违背按需引入。
