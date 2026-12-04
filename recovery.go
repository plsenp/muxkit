package muxkit

import "net/http"

// PanicHandler 处理 Recovery 捕获到的 panic。实现必须自己写响应；
// 适合在这里记录日志、上报监控或返回业务定制的错误体。
type PanicHandler func(w http.ResponseWriter, r *http.Request, recovered any)

// Recovery 返回一个捕获 panic 并写 500 JSON 错误体的中间件。
// http.ErrAbortHandler 会重新 panic；如果 panic 发生在响应已写出之后，
// 这里无法撤销已经发送的响应。
func Recovery() Middleware { return RecoveryWithHandler(nil) }

// RecoveryWithHandler 与 Recovery 相同，但把 panic 交给自定义处理器。
// h 为 nil 时使用默认 500 JSON 响应。
func RecoveryWithHandler(h PanicHandler) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					if recovered == http.ErrAbortHandler {
						panic(recovered)
					}
					if h != nil {
						h(w, r, recovered)
						return
					}
					writeJSONError(w, http.StatusInternalServerError, ErrorBody{
						Code:    "internal",
						Message: http.StatusText(http.StatusInternalServerError),
					})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
