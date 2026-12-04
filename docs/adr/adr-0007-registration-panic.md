---
id: adr-0007-registration-panic
title: "ADR 0007: 路由冲突直接 panic"
type: adr
status: active
area: routing
owners: shen
updated: 2026-12-04
related: core-api, adr-0001-serve-mux
---

# ADR 0007: 路由冲突直接 panic

> TL;DR: 冲突是启动阶段的程序员错误，交给 ServeMux panic；不 recover、不降级成 500。
> 状态：已采纳 ｜ 负责人：shen ｜ 核对：2026-12-04

## Context

路由冲突（重复注册同一 pattern，或两个 pattern 重叠但分不出谁更具体）是配置错误，不是运行时输入错误。如果库把它兜底成 500，问题会被藏到线上，而且很难定位到具体是哪两处注册冲突。

## Decision

注册时不做 recover，不返回 error，直接让 `http.ServeMux` 在冲突时 panic。panic 消息会带上两处 pattern 的注册位置。能分出具体程度的 pattern（如 `/a/b` 与 `/a/{x}`）由 ServeMux 正常共存，不算冲突。

## Consequences

- 服务启动立即失败，问题在部署前暴露。
- 不会把启动错误变成线上 500。
- 测试需要 `recover` 断言冲突，示例见 `muxkit_test.go`。
- 动态注册路由的场景要自己保证不冲突。

## Alternatives

- **返回 error**：调用点要处理，且容易被忽略。
- **记录日志并跳过**：服务带病启动，问题更隐蔽。
- **运行时返回 500**：把启动错误变成线上错误。
