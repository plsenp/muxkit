---
id: issue-0003
title: 第三批：嵌入结构体、注册一致性与 OpenAPI 缓存
type: issue
kind: task
status: done
priority: P1
area: binding, openapi, core, performance
owners: shen
created: 2026-12-04
updated: 2026-12-04
closed: 2026-12-04
related: binding, openapi, core-api, adr-0004-binding-modes
---

# 第三批：嵌入结构体、注册一致性与 OpenAPI 缓存

> TL;DR: 收掉第三批硬化项：嵌入结构体字段统一遍历、注册失败不留幽灵路由、OpenAPI Serve 只构建一次、explicit query 只解析一次，并补 benchmark。
> 验收: 4 项行为修复 + 性能基线 ｜ 负责人:shen ｜ 创建:2026-12-04

## 背景 / 复现

前两批解决了绑定/错误处理边界。Review 仍发现以下问题：

- 嵌入结构体里的 `path` tag 不会被 `pathNamesOf` 收集；OpenAPI 把匿名嵌入当成普通属性，嵌入的 query 参数也漏掉。
- `Handle` 在 `mux.Handle` 之前追加 `RouteMeta`；注册 panic 后 `Routes()` 会留下不存在的路由。
- nil handler / nil `BindFunc` 直到请求时才 panic，错误暴露太晚。
- `kinopenapi.Serve` 每次请求都重新 `Build`，开了 `WithValidation(true)` 时代价更高。
- explicit 模式下每个 query 参数都会重新调用 `r.URL.Query()`；字段路径每次请求都重新做反射寻址。

## 目标

- 共享一套 JSON 可见字段遍历逻辑，正确展开匿名嵌入。
- 注册期失败要 fail fast，且不污染 `Routes()` / OpenAPI。
- `kinopenapi.Serve` 在注册时构建一次并缓存字节；文档更新需要重新启动/重新调用。
- explicit query 一次解析；字段路径寻址缓存索引路径。
- 增加路由分发与绑定的 benchmark，作为后续优化基线。

## 非目标

- 不实现完整 `encoding/json` 字段冲突/dominance 规则；同名嵌入字段按遍历顺序处理，文档提示避免歧义。
- 不替换 ServeMux，不改中间件/404/405 语义。
- 不引入 CI；benchmark 只在本地运行。

## 验收标准

- [x] 嵌入结构体的 path/query/header tag 能绑定；显式字段路径可用 JSON 名寻址。
- [x] OpenAPI schema 展开匿名嵌入字段，`paramsFromTags` 能看到嵌入的 path/query/header 参数。
- [x] 重复注册/非法 pattern 失败后，`Routes()` 不包含未成功注册的 `RouteMeta`。
- [x] nil handler、nil `BindFunc`、空参数名/字段路径在注册期 panic，并给出明确消息。
- [x] `kinopenapi.Serve` 在调用时构建一次；后续请求不再调用 `Build`。
- [x] explicit 模式每个请求只解析一次 query；字段路径索引缓存生效。
- [x] 新增 benchmark；全部 module 测试、`docsgen -check`、`issue check` 通过。

## 实现记录

分支：`issue-0003-hardening-and-openapi-cache`

代码提交：`0791db3`（`feat: 嵌入字段、注册一致性与 OpenAPI 缓存`）

关键改动：

- `internal/reflectx`：`Fields`/`AllFields` 统一 JSON 字段遍历，展开匿名嵌入；`Lookup`/`LookupAll` 支持 Go 名和 JSON 名。
- `field.go`：字段索引路径缓存；显式路径支持嵌入字段、JSON 名和 `Base.ID` 兼容写法。
- `binder.go`：`pathNamesOf` 使用共享字段遍历；explicit query 每请求只解析一次。
- `router.go` / `route.go`：nil handler/BindFunc、空 method/pattern/参数名在注册期 panic；`RouteMeta` 只在 `mux.Handle` 成功后追加。
- `adapter/kinopenapi`：schema/params 使用共享字段遍历；`Serve` 注册时构建并缓存 JSON。
- `third_batch_test.go`、`adapter/kinopenapi/third_batch_test.go`、`bench_test.go`：覆盖嵌入字段、注册回滚、OpenAPI 缓存，并提供 benchmark。

本地 benchmark 基线（Apple M1，`go test -bench . -benchmem -run '^$'`）：

- `BenchmarkRouteDispatch`: ~494 ns/op，528 B/op，8 allocs/op
- `BenchmarkExplicitBinding`: ~891 ns/op，1000 B/op，14 allocs/op

## 决策 / 讨论

- 字段遍历放到 `internal/reflectx`，核心绑定和 OpenAPI adapter 共用，避免两套反射逻辑漂移。
- `kinopenapi.Serve` 改为注册时构建；动态文档继续用 `Build` 自行处理。

## 关闭结论



根因: pathNamesOf/OpenAPI 字段遍历只扫顶层；Handle 在 mux.Handle 前追加 RouteMeta；nil handler/BindFunc 无注册期校验；kinopenapi.Serve 每请求 Build；explicit query 每参数重解析。
修复: internal/reflectx 统一嵌入字段遍历；字段索引缓存；注册期 fail fast 且成功后才追加 RouteMeta；explicit query 每请求解析一次；Serve 注册时构建并缓存 JSON；新增 benchmark。代码提交 0791db3。
验证: go test -race ./...（根 module、adapter/kinopenapi、adapter/validator、example）；go vet ./...；go run ./tools/docsgen -check；go run ./tools/issue check；benchmark 基线见 issue 实现记录。
影响/回滚: 嵌入字段冲突采用简化的遍历顺序；kinopenapi.Serve 不再每请求更新，动态文档用 Build；回滚代码提交 0791db3。
