---
id: validation
title: 参数校验
type: reference
status: active
area: validation
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: binding, error-mapping, core-api, adr-0006-adapter-modules
---

# 参数校验

> TL;DR: 核心只定义 `Validator` 接口，默认 `NopValidator`；`adapter/validator` 用 go-playground/validator v10 把失败转成 `ValidationError`（422 + details）。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 核心接口

```go
type Validator interface {
    Validate(any) error
}

type ValidatorFunc func(any) error
```

- 默认 `NopValidator`：什么都不做。
- 选择顺序：路由级 `Route.Validator` → 全局 `WithValidator` → `NopValidator`。
- 校验发生在绑定之后、handler 之前；失败直接走错误映射，不调用 handler。

## validator v10 适配器

```go
import (
    "github.com/plsenp/muxkit"
    "github.com/plsenp/muxkit/adapter/validator"
)

r := muxkit.New(muxkit.WithValidator(validator.New()))
```

`adapter/validator` 是独立 module，依赖 `github.com/go-playground/validator/v10`。它把 v10 的 `ValidationErrors` 转成 `*muxkit.ValidationError`：

- `Message` 固定为 `"参数校验失败"`。
- `Details` 每个失败项一条 `FieldError{Field, Message}`。
- 默认映射 422，响应体带 `code: "invalid_argument"` 和 `details`。

## 字段名规则

`validator.New()` 默认按以下顺序取错误字段名：

1. `json` tag
2. `path` tag
3. `query` tag
4. `header` tag
5. `form` tag
6. Go 字段名

这样 `query:"page"` 没有 `json` tag 时，客户端看到的是 `page`，不是 `Page`。可以用 `WithTagNameFunc` 覆盖。

## tag 语义

使用 v10 的规则，不是自研语法：

| tag | 含义 |
|---|---|
| `required` | 必填（零值失败） |
| `min` / `max` | 字符串是长度，数字是数值 |
| `len` | 长度等于 |
| `oneof` | 枚举值之一 |
| `email` / `url` / `uuid` | 格式校验 |
| `gt/gte/lt/lte` | 数值比较 |
| `omitempty` | 字段为零值时跳过后续规则 |

注意：v10 的 `min/max` 对字符串是长度、对数字是数值，和某些自研校验器的 `minlen` 不同。

## 选项

| 选项 | 作用 |
|---|---|
| `WithTagNameFunc(f)` | 自定义字段名 |
| `WithMessage(tag, msg)` | 覆盖某条规则的默认文案 |
| `WithValidate(func(*validator.Validate))` | 注册自定义规则/配置底层实例 |

默认中文文案覆盖 `required`、`min/max`、`len`、`oneof`、`email`、`url`、`uuid`、`gt/gte/lt/lte`；其他规则回退为“不满足规则 <tag>”。

## 自定义校验器

```go
r := muxkit.New(muxkit.WithValidator(muxkit.ValidatorFunc(func(v any) error {
    req, ok := v.(*CreateReq)
    if !ok {
        return nil
    }
    if req.Name == "" {
        return &muxkit.ValidationError{
            Message: "参数校验失败",
            Details: []muxkit.FieldError{{Field: "name", Message: "不能为空"}},
        }
    }
    return nil
})))
```

自定义校验器应返回 `*muxkit.ValidationError` 才能得到 422 + details；返回其他错误就按普通错误映射处理。

## 怎么验证

```bash
go test ./...
(cd adapter/validator && go test ./...)
(cd example && go test ./...)
```

覆盖点：`TestCustomValidator_CanBeReplaced`、`TestPOST_ValidationFailure`、`adapter/validator` 的字段名/文案/状态码测试、`example` 的 `TestLegacy_ValidationWithV10` 和 `TestLegacy_OmitemptySkipsAbsent`。

## 相关

- [binding](binding.md)
- [error-mapping](error-mapping.md)
- [core-api](core-api.md)
- [ADR 0006](../adr/adr-0006-adapter-modules.md)
