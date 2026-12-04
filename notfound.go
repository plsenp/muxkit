package muxkit

import (
	"bufio"
	"io"
	"net"
	"net/http"
)

func defaultNotFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeJSONError(w, http.StatusNotFound, ErrorBody{
		Code:    "not_found",
		Message: http.StatusText(http.StatusNotFound),
	})
}

func defaultMethodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	writeJSONError(w, http.StatusMethodNotAllowed, ErrorBody{
		Code:    "method_not_allowed",
		Message: http.StatusText(http.StatusMethodNotAllowed),
	})
}

// NotFound 设置未匹配路由的处理器。传 nil 恢复 net/http 默认文本响应。
// 它作用于整个 Router（包括 Group），因为 404 没有路由级作用域。
func (rt *Router) NotFound(h http.HandlerFunc) {
	rt.rootRouter().notFound = h
}

// MethodNotAllowed 设置方法不匹配的处理器。传 nil 恢复 net/http 默认文本响应。
// 它作用于整个 Router（包括 Group）；405 响应会保留标准库设置的 Allow header。
func (rt *Router) MethodNotAllowed(h http.HandlerFunc) {
	rt.rootRouter().methodNotAllowed = h
}

// errorResponseWriter 拦截 ServeMux 生成的 404/405。
// 只有 r.Pattern == "" 时才拦截，因此业务 handler 自己返回的 404/405 不会受影响。
type errorResponseWriter struct {
	http.ResponseWriter
	r                *http.Request
	notFound         http.HandlerFunc
	methodNotAllowed http.HandlerFunc
	handled          bool
}

func (w *errorResponseWriter) WriteHeader(code int) {
	if w.handled {
		return
	}
	if w.r.Pattern == "" {
		var h http.HandlerFunc
		switch code {
		case http.StatusNotFound:
			h = w.notFound
		case http.StatusMethodNotAllowed:
			h = w.methodNotAllowed
		}
		if h != nil {
			w.handled = true
			// 清掉 http.Error 留下的文本响应头；405 的 Allow 保留。
			w.Header().Del("Content-Type")
			w.Header().Del("X-Content-Type-Options")
			h(w.ResponseWriter, w.r)
			return
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *errorResponseWriter) Write(p []byte) (int, error) {
	if w.handled {
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}

// Unwrap 让 http.NewResponseController 能找到底层 writer。
func (w *errorResponseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *errorResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *errorResponseWriter) FlushError() error {
	if f, ok := w.ResponseWriter.(interface{ FlushError() error }); ok {
		return f.FlushError()
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
		return nil
	}
	return http.ErrNotSupported
}

func (w *errorResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := w.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

func (w *errorResponseWriter) Push(target string, opts *http.PushOptions) error {
	if p, ok := w.ResponseWriter.(http.Pusher); ok {
		return p.Push(target, opts)
	}
	return http.ErrNotSupported
}

func (w *errorResponseWriter) ReadFrom(src io.Reader) (int64, error) {
	if w.handled {
		return io.Copy(io.Discard, src)
	}
	if rf, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return rf.ReadFrom(src)
	}
	return io.Copy(w.ResponseWriter, src)
}
