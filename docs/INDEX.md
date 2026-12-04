<!-- 由 tools/docsgen 生成,不要手改;运行 go run ./tools/docsgen 更新 -->

# 文档索引

> 先按角色进入,再用下面的表过滤。文档规范见 [README](README.md)。

## 按角色

- [接手 / 改代码](start/developer.md)
- [运维 / 排障](start/operator.md)
- [外部接入](start/integrator.md)
- [产品 / 管理](start/product.md)
- [执行队列](issues/INDEX.md)

## 总览

| ID | 标题 | 状态 | 领域 | 负责人 | 更新 |
|---|---|---|---|---|---|
| [`overview-architecture`](overview/architecture.md) | 系统架构与请求生命周期 | active | architecture | shen | 2026-12-04 |

## 当前实现

| ID | 标题 | 状态 | 领域 | 负责人 | 更新 |
|---|---|---|---|---|---|
| [`binding`](reference/binding.md) | 请求绑定 | active | binding | shen | 2026-12-04 |
| [`core-api`](reference/core-api.md) | 核心 API | active | core | shen | 2026-12-04 |
| [`error-mapping`](reference/error-mapping.md) | 错误映射 | active | errors | shen | 2026-12-04 |
| [`openapi`](reference/openapi.md) | OpenAPI 文档生成 | active | openapi | shen | 2026-12-04 |
| [`protoc-plugin`](reference/protoc-plugin.md) | protoc 插件与 protobuf 路线 | active | protobuf | shen | 2026-12-04 |
| [`rendering`](reference/rendering.md) | 响应渲染 | active | rendering | shen | 2026-12-04 |
| [`validation`](reference/validation.md) | 参数校验 | active | validation | shen | 2026-12-04 |

## 决策记录

| ID | 标题 | 状态 | 领域 | 负责人 | 更新 |
|---|---|---|---|---|---|
| [`adr-0001-serve-mux`](adr/adr-0001-serve-mux.md) | ADR 0001: 基于 net/http.ServeMux 而不是自研路由 | active | routing | shen | 2026-12-04 |
| [`adr-0002-grpc-handler-signature`](adr/adr-0002-grpc-handler-signature.md) | ADR 0002: handler 签名与 gRPC 一元方法一致 | active | handler | shen | 2026-12-04 |
| [`adr-0003-generic-method-registration`](adr/adr-0003-generic-method-registration.md) | ADR 0003: 用泛型方法做注册入口 | active | api | shen | 2026-12-04 |
| [`adr-0004-binding-modes`](adr/adr-0004-binding-modes.md) | ADR 0004: 三种绑定模式互斥 | active | binding | shen | 2026-12-04 |
| [`adr-0005-protobuf-codegen`](adr/adr-0005-protobuf-codegen.md) | ADR 0005: protobuf 路线用代码生成绑定 | active | protobuf | shen | 2026-12-04 |
| [`adr-0006-adapter-modules`](adr/adr-0006-adapter-modules.md) | ADR 0006: 适配器独立 module | active | architecture | shen | 2026-12-04 |
| [`adr-0007-registration-panic`](adr/adr-0007-registration-panic.md) | ADR 0007: 路由冲突直接 panic | active | routing | shen | 2026-12-04 |
| [`adr-0008-middleware-at-registration`](adr/adr-0008-middleware-at-registration.md) | ADR 0008: 中间件在注册时织入 | deprecated | middleware | shen | 2026-12-04 |
| [`adr-0009-global-middleware`](adr/adr-0009-global-middleware.md) | ADR 0009: 全局中间件覆盖未匹配路由 | active | middleware | shen | 2026-12-04 |

## 维护

- `go run ./tools/docsgen` 重新生成本页;
- `go run ./tools/docsgen -check` 校验 frontmatter、链接与索引;
- `go run ./tools/docsgen -area binding` 只看一个领域。
