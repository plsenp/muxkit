---
id: issue-0001
title: 第一批：绑定/渲染/错误处理正确性修复
type: issue
kind: task
status: done
priority: P0
area: binding, rendering, errors, routing
owners: shen
created: 2026-12-04
updated: 2026-12-04
closed: 2026-12-04
related: binding, rendering, error-mapping, core-api
---

# 第一批：绑定/渲染/错误处理正确性修复

> TL;DR: 收掉第一批已实测的 P0 正确性问题：请求体上限、header tag、5xx 错误、路径拼接、nil Context 与 nil 响应状态码。
> 验收: 6 项行为修复 + 回归测试 ｜ 负责人:shen ｜ 创建:2026-12-04

## 背景 / 复现

Review 中发现以下行为与预期不符，且都有可复现用例：

- `io.LimitReader` 不判断超限：1 MiB 后的多余内容会被忽略，请求仍然 200；没有 413。
- `header:"x-token"` 配 `X-Token: ...` 时字段为空；HTTP header 本应大小写不敏感。
- `StatusError{Code: 500, Msg: "..."}` 会原样返回消息，违背默认错误映射“5xx 不泄露细节”的约定。
- `Group("/v1/")` + `GET("/ping")` 生成 `/v1//ping`，启动时 panic。
- `Ctx(context.Background()).Header().Add(...)` 对 nil 返回 nil map，直接 panic。
- handler 设置 `SetStatus(201)` 后返回 nil，渲染器固定写 204，状态码丢失。

## 验收标准

- [x] 默认与 `WithMaxBodyBytes` 配置的上限都严格生效；超限返回 413 + `request_too_large`，JSON 尾随数据返回 400。
- [x] `header` tag 大小写不敏感：`x-token`、`X-Token`、`X-TOKEN` 都能绑定到 `X-Token`。
- [x] 5xx `HTTPError` 默认返回 `internal` 和状态文本，不泄露原始消息；4xx 行为不变。
- [x] `Group` 的前缀与子 pattern 会规范化斜杠，`/v1/` + `/ping`、`v1` + `ping` 等组合可正常注册。
- [x] nil `HandlerContext` 的 `SetStatus`/`Status`/`Request`/`Header().Add` 全部安全。
- [x] nil 响应优先使用 handler 设置的 `SetStatus`，未设置时保持 204。
- [x] 回归测试覆盖以上行为；根模块与各子 module 的 `go test ./...`、`docsgen -check`、`issue check` 全部通过。

## 实现记录

分支：`issue-0001-first-batch-correctness-fixes`

代码提交：`93ecfe9`（`fix: 收紧绑定与渲染边界`）

关键改动：

- `binder.go`：`http.MaxBytesReader` + 413；JSON 尾随数据校验；header tag 别名规范化。
- `router.go`：`WithMaxBodyBytes`；`joinPaths`；Group 复制 maxBody。
- `error.go`：`*http.MaxBytesError` → 413；HTTPError 5xx 隐藏消息。
- `render.go`：nil 响应优先 `SetStatus`；nil `Header()` 返回临时可写 map。
- `first_batch_test.go`：覆盖上述行为与 host pattern 回归。

## 决策 / 讨论

- 请求体上限只作用于默认 Binder；`BindFunc`/protobuf 生成绑定仍由调用方负责限制。
- 5xx 错误默认隐藏是安全默认值；需要暴露细节时使用自定义 `ErrorMapper`。
- `Group` 采用与 Gin 类似的 `joinPaths` 语义，保留 trailing slash。

## 关闭结论



根因: 默认 Binder 用 LimitReader 不检超限；header tag 直接走大小写敏感的表；5xx HTTPError 未参与隐藏；Group 直接字符串拼接；nil Context 返回 nil header；nil 响应固定写 204。
修复: 引入 MaxBytesReader/413 与尾随 JSON 校验；header tag 别名 canonical；5xx 统一 internal；joinPaths；nil header 返回临时 map；nil 响应优先 SetStatus。代码提交 93ecfe9。
验证: go test -race ./...（根 module、adapter/kinopenapi、adapter/validator、example）；go vet ./...；go run ./tools/docsgen -check；go run ./tools/issue check。
影响/回滚: 默认 Binder 的 body 上限与 5xx 错误消息行为变化；回滚代码提交 93ecfe9。
