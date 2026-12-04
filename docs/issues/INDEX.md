<!-- 由 tools/issue 生成,不要手改;运行 go run ./tools/issue board 更新 -->

# Issue 索引

> 本地执行队列。状态说明:open / in-progress / blocked / done / wontfix。
> 流程见 [文档系统](../README.md);看板见 [BOARD](BOARD.md)。

## Open

（无）

## In Progress

（无）

## Blocked

（无）

## Done(最近 30 天)

| ID | 优先级 | 领域 | 标题 | 负责人 | 更新 |
|---|---|---|---|---|---|
| [issue-0001](0001-first-batch-correctness-fixes.md) | P0 | binding, rendering, errors, routing | 第一批：绑定/渲染/错误处理正确性修复 | shen | 2026-12-04 |
| [issue-0002](0002-global-middleware-and-error-handlers.md) | P1 | middleware, errors, routing | 第二批：全局中间件、404/405 与 Recovery | shen | 2026-12-04 |
| [issue-0003](0003-hardening-and-openapi-cache.md) | P1 | binding, openapi, core, performance | 第三批：嵌入结构体、注册一致性与 OpenAPI 缓存 | shen | 2026-12-04 |

## Wontfix(最近 30 天)

（无）

## 维护

- `go run ./tools/issue new -title ... -kind ... -priority ... -area ...`
- `go run ./tools/issue list` / `go run ./tools/issue close -id 1 -resolution ...`
- `go run ./tools/issue board` 重新生成此页与看板;`go run ./tools/issue check` 校验
