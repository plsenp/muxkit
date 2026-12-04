---
id: binding
title: 请求绑定
type: reference
status: active
area: binding
owners: shen
updated: 2026-12-04
review_after: 2027-03-01
related: core-api, protoc-plugin, rendering, adr-0004-binding-modes, adr-0005-protobuf-codegen
---

# 请求绑定

> TL;DR: 三种模式互斥——显式 `Params/Body`、struct tag、`BindFunc`；优先级 `BindFunc > 显式 > tag`。body 先解码，path/query 后覆盖；缺失的指针字段保持 nil。
> 适用：当前 main 分支 ｜ 负责人：shen ｜ 最后核对：2026-12-04

## 结论

## 模式选择

`Router.serve` 的选择顺序：

1. `RouteMeta.bind != nil`（由 `Route.BindFunc` 设置）→ 用生成/手写函数，零反射、零 tag。
2. 否则用 Binder：路由级 `Binder` 覆盖优先，否则全局 Binder。
3. 默认 Binder 再看 `RouteMeta`：
   - `len(Params) > 0 || Body != nil` → 显式模式，不看 struct tag。
   - 否则 → tag 模式。

| 模式 | 触发 | 读 struct tag | 反射 | 典型来源 |
|---|---|---|---|---|
| `BindFunc` | `Route.BindFunc(fn)` | 否 | 否 | protoc 插件、手写高性能绑定 |
| 显式 | `Params` 或 `Body` 非空 | 否 | 是 | 外部结构体、protobuf 手写映射 |
| tag | 两者都空 | 是 | 是 | 传统 REST 开发 |

三种模式不要混用。显式模式一旦有 `Params` 或 `Body`，该路由的所有绑定都按声明走。

## 显式模式

```go
r.GET("/users/{id}", handler).
    Path("id", "ID").
    Query("page", "Page").
    Header("X-Token", "Token").
    Body("User")
```

| 方法 | 请求侧名字 | 目标 |
|---|---|---|
| `Path(name, field)` | `r.PathValue(name)` | Req 字段路径 |
| `Query(name, field)` | query key | Req 字段路径 |
| `Header(name, field)` | header 名 | Req 字段路径 |
| `Body(field)` | 请求体 | `"*"` 整体，或字段路径 |

规则：

- 字段路径用 `.` 分隔，如 `User.ID`；先按 Go 字段名找，找不到再按 `json` tag 名找。
- 匿名嵌入字段也会展开；`Base.ID` 和直接用 `ID`/JSON 名都可以定位。
- 沿途遇到 nil 指针会自动分配；参数缺失时直接跳过，不会分配，因此 optional 指针保持 nil。
- query 重复参数（`?tag=a&tag=b`）写入 slice；单值取第一个。
- `[]byte` 参数按 base64 解码。
- 目标类型优先使用 `encoding.TextUnmarshaler`；否则支持 string、bool、有/无符号整数、浮点数、slice。
- 显式模式先解 body，再写 path/query/header，后者覆盖前者。

## tag 模式

```go
type GetUserReq struct {
    ID      string `path:"id"`
    Verbose bool   `query:"verbose"`
    Token   string `header:"X-Token"`
}
```

- `path`、`query`、`header`、`form` 是默认 Binder 识别的 tag。
- `header` tag 大小写不敏感：内部会把 tag 名映射到 canonical header 名，`x-token`、`X-Token`、`X-TOKEN` 都能命中 `X-Token`。
- tag 值取逗号前的名字；空名字回退到字段名；`-` 表示跳过。
- 匿名嵌入结构体会按 `encoding/json` 语义展开；嵌入字段的 `path/query/header` tag 都会参与绑定。
- 不写 `Body(...)` 时，`POST`、`PUT`、`PATCH` 默认读 body，其他方法不读。要给 GET 等方法显式读 body，使用 `.Body(...)`，那会切到显式模式。
- body 先解码，path/query/header 依次覆盖。
- path 参数通过 `r.PathValue` 收集后交给 form 解码器；query/header 用 `go-playground/form`。
- 指针字段同样支持：没传保持 nil，传了零值也会分配。
- `WithStrictBody(false)` 关闭 JSON 未知字段拒绝，只影响默认 Binder。

## BindFunc 模式

```go
r.GET("/x/{id}", handler).BindFunc(func(r *http.Request, dst *Req) error {
    dst.ID = r.PathValue("id")
    return nil
})
```

- 优先级最高，完全绕开 Binder 和 struct tag。
- 返回的错误通常包成 `*muxkit.BindError`，默认映射 400。
- protoc 插件生成的就是这种函数，见 [protoc-plugin](protoc-plugin.md)。

## 请求体解码

默认 Binder 按 `Content-Type` 的媒体类型（去掉 `;charset=...` 后）选择解码器：

| Content-Type | 行为 |
|---|---|
| `application/json` 或空 | `encoding/json`；默认 `DisallowUnknownFields`；最多读 `maxBody`（默认 `DefaultMaxBodyBytes` = 1 MiB，可用 `WithMaxBodyBytes` 调整）；超限 413，尾随数据 400 |
| `application/x-www-form-urlencoded` | `r.ParseForm()`，再按 `form` tag 解码 |
| `multipart/form-data` | `r.ParseMultipartForm(maxBody)`，内存阈值默认 1 MiB，超出部分落临时文件；只解 value 字段，文件字段不处理 |
| 其他 | 返回 `*BindError`，默认 400 |

其他规则：

- 所有 Content-Type 的请求体都会先应用 `maxBody` 上限：`ContentLength` 预检 + `http.MaxBytesReader`。
- `r.Body == nil` 或 `ContentLength == 0` 时跳过 body。
- JSON 的 strict 行为可用 `WithStrictBody(false)` 关闭；这会接受未知字段。
- 默认上限是 `DefaultMaxBodyBytes`（1 MiB）；`WithMaxBodyBytes(n)` 可调整，`n <= 0` 恢复默认。
- protobuf 生成绑定不走这张表：它用 `protojson` 且直接 `io.ReadAll`，`WithMaxBodyBytes` 不生效。见 [protoc-plugin](protoc-plugin.md)。

## 类型转换

`field.go` 的 `setFieldValue` 支持：

| 目标类型 | 规则 |
|---|---|
| `string` | 原样 |
| `bool` | `strconv.ParseBool` |
| 有符号整数 | 十进制 `ParseInt`，按目标位宽 |
| 无符号整数 | 十进制 `ParseUint`，按目标位宽 |
| 浮点数 | `ParseFloat`，按目标位宽 |
| `[]byte` | base64 |
| slice | 多值逐个转换 |
| `encoding.TextUnmarshaler` | 优先调用 `UnmarshalText` |
| 其他 | 返回不支持错误 |

## optional / presence

- 指针字段表达 presence：参数缺失 → nil；参数存在（包括空串、0、false）→ 分配并写入。
- proto3 optional 在 Go 里是指针；生成绑定用临时变量取地址，保证显式零值也算“传了”。
- JSON body 的 presence 由 `protojson` 决定：只有出现在 JSON 里的字段才有值。

## 怎么验证

```bash
go test ./...
(cd example && go test ./...)
```

覆盖点：`TestGET_PathQueryHeaderBinding`、`TestGET_QueryTypes`、`TestPOST_BodyBinding`、`TestPOST_StrictBodyRejectsUnknownField`、`TestHeaderTag_CaseInsensitive`、`TestMaxBodyBytes_DefaultOversize`、`TestMaxBodyBytes_CustomLimitAndChunkedBody`、`TestJSONBody_TrailingDataRejected`、`TestEmbeddedStructBinding`、`TestExplicitBinding_EmbeddedJSONName`、`TestFieldType_EmbeddedAndJSONName`、`TestExplicitBinding_PointerFields`、`TestExplicitBinding_AbsentPointerStaysNil`、`TestExplicitBinding_ZeroValueIsPresent`、`TestTagBinding_PointerFields`、`example/optional_test.go`。

## 相关

- [core-api](core-api.md)
- [protoc-plugin](protoc-plugin.md)
- [ADR 0004](../adr/adr-0004-binding-modes.md)
- [ADR 0005](../adr/adr-0005-protobuf-codegen.md)
