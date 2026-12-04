# 文档系统

本目录是 muxkit 的长期文档。根目录 [README](../README.md) 只做项目入口；这里回答“系统是什么、现在怎么工作、为什么这么选”。

## 先从哪里读

- 接入方：[start/integrator.md](start/integrator.md)
- 改代码：[start/developer.md](start/developer.md)
- 跑示例/排障：[start/operator.md](start/operator.md)
- 了解能力边界：[start/product.md](start/product.md)
- 全量索引：[INDEX.md](INDEX.md)（生成文件，不要手改）

## 文档类型

| 类型 | 回答的问题 | 生命周期 |
|---|---|---|
| overview | 系统是什么，一条请求怎么走 | 少改，链接到 reference |
| reference | 现在是什么：API、默认值、协议、表 | 随代码更新 |
| adr | 为什么这么选，否决了什么 | 决策后冻结，可被取代 |
| plan | 还没做什么，怎么验收 | 完成后归档 |
| runbook | 出事时照着做什么 | 随部署/告警更新 |
| start | 某类读者先读哪几篇 | 只做导航 |
| archive | 当时是什么 | 不追代码 |

当前没有生产部署和进行中的计划，因此 `runbooks/` 与 `plans/` 按需创建。后续改动用 `docs/issues/` 跟踪：

```bash
go run ./tools/issue new -title "..." -kind bug -priority P1 -area binding
go run ./tools/issue list
go run ./tools/issue check
```

索引和看板由 `go run ./tools/issue board` 生成，不要手改。

## Frontmatter

每个条目必须以 frontmatter 开头：

```yaml
---
id: binding
title: 请求绑定
type: reference
status: active
area: binding
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, protoc-plugin
---
```

必填：`id,title,type,status,area,owners,updated`。`id` 全局唯一，只能用小写字母、数字和连字符。`related` 里的 id 必须存在。`review_after` 是复查提醒，不是过期时间。

状态：`draft`（提案）→ `active`（当前事实）→ `deprecated`（已被替代，保留指针）→ `archived`（历史快照，只允许勘误）。

## 写作规则

1. 结论先行：开头 TL;DR 三行内说清。
2. 一篇文档只回答一个问题；超过约 200 行就拆。
3. “是什么”放 reference，“为什么”放 adr，“还没做”放 plan。
4. 同一个事实只在一个条目里维护，其他条目链接过去。
5. 代码路径、命令、默认值必须能在仓库里核对。
6. 历史原文放 `archive/`，不要混进 reference。

## 生成与校验

在仓库根目录执行：

```bash
go run ./tools/docsgen          # 重新生成 docs/INDEX.md
go run ./tools/docsgen -check   # 校验 frontmatter、related、链接和索引
go run ./tools/docsgen -area binding  # 只看一个领域
```

`docs/INDEX.md` 由工具生成，不要手改。新增或修改条目后必须重新生成并跑 `-check`。
