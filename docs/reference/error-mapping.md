---
id: error-mapping
title: 错误映射
type: reference
status: active
area: errors
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, rendering, validation, adr-0002-grpc-handler-signature, adr-0009-global-middleware
---

# 错误映射

> TL;DR: handler 返回 error，Router 用 `ErrorMapper` 转成状态码 + `ErrorBody`；默认 400/413/422/504/499/500 有固定规则，5xx 不泄露内部细节；未匹配的 404/405 默认也返回 JSON。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 默认映射

`DefaultErrorMapper` 的判定顺序：

| 错误 | 状态码 | 响应体 |
|---|---|---|
| 实现 `HTTPError`，4xx | `StatusCode()` | `{"message": err.Error()}`，不带 code |
| 实现 `HTTPError`，5xx | `StatusCode()` | `code: "internal"`，message 为状态文本 |
| `*http.MaxBytesError`（可被 `BindError` 包装） | 413 | `code: "request_too_large"`，message 含上限字节数 |
| `*BindError` | 400 | `code: "invalid_argument"`，message 含字段路径 |
| `*ValidationError` | 422 | `code: "invalid_argument"`，message + `details` |
| `context.DeadlineExceeded` | 504 | `code: "internal"`，message 为状态文本 |
| `context.Canceled` | 499 | `{"message": "context canceled"}`，不带 code |
| 其他 | 500 | `code: "internal"`，message 为状态文本，不暴露原始错误 |

注意：

- `HTTPError` 的 5xx 响应也会隐藏 `err.Error()`；需要暴露细节时使用自定义 `ErrorMapper`。
- 普通 5xx 只返回 `http.StatusText(code)`，原始错误应写日志。
- 错误响应固定 `Content-Type: application/json; charset=utf-8`，并会应用 `HandlerContext` 里设置的头。

## 未匹配路由

这类响应不经过 `ErrorMapper`，由 Router 的 NotFound/405 处理器直接生成：

| 场景 | 状态码 | code |
|---|---|---|
| 没有匹配的 pattern | 404 | `not_found` |
| 路径存在但方法不匹配 | 405 | `method_not_allowed`（保留 `Allow` header） |

- 默认是 JSON；`WithNotFoundHandler` / `WithMethodNotAllowedHandler` 或 `Router.NotFound` / `Router.MethodNotAllowed` 可定制。
- 传 `nil` 恢复 `net/http` 的纯文本响应。
- 全局中间件覆盖 404/405；业务 handler 自己返回的 404/405 不会被拦截。
- `Recovery` 捕获 panic 后默认返回 500 `ErrorBody{Code: "internal"}`，同样不走 `ErrorMapper`。

## 错误类型

| 类型 | 构造 | 用途 |
|---|---|---|
| `HTTPError` | 实现 `error` + `StatusCode() int` | 业务错误自带状态码 |
| `*StatusError` | `NewStatusError(code, msg)` | 开箱即用的 HTTPError |
| 便捷构造 | `BadRequest`、`Unauthorized`、`Forbidden`、`NotFound`、`Conflict` | 常用状态码 |
| `*BindError` | `&BindError{Field, Err}` | 请求数据无法绑定 |
| `*ValidationError` | `&ValidationError{...}` | 绑定成功但校验失败 |
| `FieldError` | `Field` + `Message` | 单个字段的校验失败原因 |

`ErrorBody`：

```json
{
  "code": "invalid_argument",
  "message": "参数校验失败",
  "details": [
    {"field": "name", "message": "长度不能小于 2"}
  ]
}
```

`code` 和 `details` 是 `omitempty`。

## 自定义映射

```go
var errRateLimited = errors.New("rate limited")

r := muxkit.New(muxkit.WithErrorMapper(func(req *http.Request, err error) (int, any) {
    if errors.Is(err, errRateLimited) {
        return http.StatusTooManyRequests, muxkit.ErrorBody{
            Code: "rate_limited", Message: "稍后再试",
        }
    }
    return muxkit.DefaultErrorMapper(req, err)
}))
```

- `StatusCodeOf(err)` 可复用默认状态码判定，但只返回状态码，不生成响应体。
- `ErrorMapper` 返回的 `any` 会被 `json.Encoder` 编码；通常用 `muxkit.ErrorBody`。
- 自定义 mapper 也要遵守“5xx 不泄露内部细节”的原则。
- 需要返回 413、422 等具体状态时，先判断错误类型，再回退到 `DefaultErrorMapper`。

## 怎么验证

```bash
go test ./...
(cd adapter/validator && go test ./...)
```

覆盖点：`TestHTTPError_MapsStatusCode`、`TestHTTPError_5xxHidesMessage`、`TestHTTPError_4xxKeepsMessage`、`TestMaxBodyBytes_DefaultOversize`、`TestMaxBodyBytes_CustomLimitAndChunkedBody`、`TestJSONBody_TrailingDataRejected`、`TestGlobalMiddlewareRunsOnNotFoundAndMethodNotAllowed`、`TestCustomNotFoundAndMethodNotAllowed`、`TestNotFoundNilFallsBackToStdlib`、`TestRecovery`、`TestRecoveryWithHandler`、`TestPOST_ValidationFailure`、`TestPOST_StrictBodyRejectsUnknownField`、`adapter/validator` 的 `TestInvalid_StatusMapping`。

## 相关

- [core-api](core-api.md)
- [rendering](rendering.md)
- [validation](validation.md)
- [ADR 0002](../adr/adr-0002-grpc-handler-signature.md)
