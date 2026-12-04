---
id: issue-0002
title: 第二批：全局中间件、404/405 与 Recovery
type: issue
kind: task
status: done
priority: P1
area: middleware, errors, routing
owners: shen
created: 2026-12-04
updated: 2026-12-04
closed: 2026-12-04
related: core-api, error-mapping, overview-architecture
---

# 第二批：全局中间件、404/405 与 Recovery

> TL;DR: 让全局中间件覆盖未匹配路由，提供可定制的 404/405 默认 JSON 响应，并补一个可选的 Recovery 中间件。
> 验收: 中间件语义 + 404/405 + Recovery + 回归测试 ｜ 负责人:shen ｜ 创建:2026-12-04

## 背景 / 复现

当前 `Router` 把全局中间件在注册时逐条包进 handler，未匹配路由直接交给 `ServeMux`：

- access log / recover / CORS / 鉴权不会在 404/405 上执行；
- 404/405 返回 `text/plain` 的 `404 page not found`，与 `ErrorBody` 不一致；
- 无法定制 NotFound / MethodNotAllowed；
- handler panic 没有统一 JSON 500 的选项。

Gin 的 `Engine.Use` 覆盖 404/405/static files；chi 的 `Mux.NotFound` / `MethodNotAllowed` 可定制，且全局中间件链包住路由。muxkit 应该借鉴这两点，但保留 `ServeMux` 作为匹配器。

## 目标

- 全局中间件在 `ServeHTTP` 外层统一包裹 `ServeMux`，覆盖匹配与未匹配路由。
- 路由/Group 级中间件仍只作用于对应路由。
- 默认 404/405 返回 JSON `ErrorBody`；可通过 Option 或 Router 方法定制，传 nil 可恢复标准库文本。
- 提供 `Recovery()` / `RecoveryWithHandler()` 作为可选全局中间件。
- `Use` 在注册/开始服务后调用时 panic，避免“部分路由生效”的隐式行为。

## 非目标

- 不替换 `ServeMux`，不实现自定义路由树。
- 不为 404/405 做请求体绑定或 Req/Resp 类型推断。
- 不内置日志/监控依赖；Recovery 只提供默认 500 和自定义回调点。

## 验收标准

- [x] 全局中间件在 404/405 和通过 `Mux()` 注册的原始 handler 上执行；Group 路由只执行一次全局中间件。
- [x] 默认 404/405 返回 JSON，分别带 `not_found` / `method_not_allowed`；405 保留 `Allow` header。
- [x] `WithNotFoundHandler` / `WithMethodNotAllowedHandler` 与 `Router.NotFound` / `MethodNotAllowed` 可定制；传 nil 恢复标准库行为。
- [x] `Recovery()` 捕获 panic 返回 500 JSON；`http.ErrAbortHandler` 重新 panic；`RecoveryWithHandler` 可自定义处理。
- [x] `Use` 在注册路由或首次 `ServeHTTP` 后 panic；Group 的 `Use` 在注册该组路由后 panic。
- [x] 回归测试覆盖以上行为；全部 module 测试、`docsgen -check`、`issue check` 通过。

## 实现记录

分支：`issue-0002-global-middleware-error-handlers`

代码提交：`8a141d4`（`feat: 全局中间件覆盖 404/405 并增加 Recovery`）

关键改动：

- `router.go`：全局 `globalMws` 与 scoped `mws` 分离；`ServeHTTP` 构建全局链；`Use` 冻结；404/405 handler 字段。
- `notfound.go`：默认 JSON 404/405、`NotFound`/`MethodNotAllowed`、`errorResponseWriter`（保留 `Allow`，实现 `Unwrap`/`Flush`/`Hijack`/`Push`/`ReadFrom`）。
- `recovery.go`：`Recovery` / `RecoveryWithHandler`，`http.ErrAbortHandler` 重新 panic。
- `error.go`：`writeJSONError` 统一 404/405/Recovery 响应。
- `second_batch_test.go`：覆盖全局中间件、404/405、定制 handler、Recovery 与 `Use` 冻结。
- 文档：ADR 0009、core-api、error-mapping、overview、start 页与 OpenAPI 边界更新。

## 决策 / 讨论

- 全局中间件与 scoped 中间件分开：root 的 `Use`/`WithMiddleware` 是全局；Group 的 `Use` 是 scoped。
- 404/405 通过包装 `ResponseWriter` 拦截 `ServeMux` 的标准响应，避免二次路由匹配；包装器实现 `Unwrap` 与常用可选接口。
- 默认 404/405 改为 JSON 是行为变化；`NotFound(nil)` 可回退标准库文本。
- `Use` 采用冻结策略（chi 风格），而不是“静默只影响后续路由”。

## 关闭结论



根因: 全局中间件按路由注册织入，404/405 由 ServeMux 直接处理；ServeMux 没有 404/405 hook。
修复: 全局中间件移到 ServeHTTP 外层；默认 JSON 404/405 + 自定义 handler；ResponseWriter 包装拦截并保留 Allow；Use 冻结；新增 Recovery/RecoveryWithHandler。代码提交 8a141d4。
验证: go test -race ./...（根 module、adapter/kinopenapi、adapter/validator、example）；go vet ./...；go run ./tools/docsgen -check；go run ./tools/issue check。
影响/回滚: 默认 404/405 从文本变 JSON；Use 后置会 panic；Mux 原始 handler 会经过全局中间件。可用 NotFound(nil)/MethodNotAllowed(nil) 回退文本，回滚代码提交 8a141d4。
