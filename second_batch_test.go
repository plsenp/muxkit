package muxkit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/plsenp/muxkit"
)

func okHandler(ctx context.Context, in *struct{}) (*struct{}, error) {
	return &struct{}{}, nil
}

func countMiddleware(calls *int) muxkit.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*calls = *calls + 1
			next.ServeHTTP(w, r)
		})
	}
}

func TestGlobalMiddlewareRunsOnNotFoundAndMethodNotAllowed(t *testing.T) {
	calls := 0
	r := muxkit.New(muxkit.WithMiddleware(countMiddleware(&calls)))
	r.GET("/only", okHandler)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 状态码 = %d", rec.Code)
	}
	if calls != 1 {
		t.Errorf("404 全局中间件调用次数 = %d，期望 1", calls)
	}
	if !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Errorf("404 不是 JSON not_found：%s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/only", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 状态码 = %d", rec.Code)
	}
	if calls != 2 {
		t.Errorf("405 全局中间件调用次数 = %d，期望 2", calls)
	}
	if !strings.Contains(rec.Body.String(), `"code":"method_not_allowed"`) {
		t.Errorf("405 不是 JSON method_not_allowed：%s", rec.Body.String())
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
		t.Errorf("405 Allow = %q，期望包含 GET", allow)
	}
}

func TestGlobalMiddlewareRunsOnRawMuxHandler(t *testing.T) {
	calls := 0
	r := muxkit.New(muxkit.WithMiddleware(countMiddleware(&calls)))
	r.Mux().HandleFunc("GET /raw", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/raw", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("状态码 = %d，期望 204", rec.Code)
	}
	if calls != 1 {
		t.Errorf("原始 Mux handler 的全局中间件调用次数 = %d，期望 1", calls)
	}
}

func TestGlobalMiddlewareRunsOnceForGroupRoute(t *testing.T) {
	calls := 0
	r := muxkit.New(muxkit.WithMiddleware(countMiddleware(&calls)))
	r.Group("/g").GET("/x", okHandler)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/g/x", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", rec.Code)
	}
	if calls != 1 {
		t.Errorf("Group 路由全局中间件调用次数 = %d，期望 1", calls)
	}
}

func TestUseAfterRoutePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("注册路由后调用 Use 应 panic")
		}
	}()
	r := muxkit.New()
	r.GET("/x", okHandler)
	r.Use(func(next http.Handler) http.Handler { return next })
}

func TestGroupUseAfterRoutePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Group 注册路由后调用 Use 应 panic")
		}
	}()
	r := muxkit.New()
	g := r.Group("/g")
	g.GET("/x", okHandler)
	g.Use(func(next http.Handler) http.Handler { return next })
}

func TestGroupMiddlewareScoped(t *testing.T) {
	r := muxkit.New()
	g := r.Group("/g")
	g.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("X-Group", "1")
			next.ServeHTTP(w, req)
		})
	})
	g.GET("/x", okHandler)
	r.GET("/root", okHandler)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/g/x", nil))
	if rec.Header().Get("X-Group") != "1" {
		t.Error("Group 中间件没有作用在组内路由")
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/root", nil))
	if rec.Header().Get("X-Group") != "" {
		t.Error("Group 中间件泄漏到了组外路由")
	}
}

func TestCustomNotFoundAndMethodNotAllowed(t *testing.T) {
	r := muxkit.New()
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("custom-404"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Custom", "1")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("custom-405"))
	})
	r.GET("/only", okHandler)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if rec.Code != http.StatusNotFound || rec.Body.String() != "custom-404" {
		t.Errorf("自定义 404 未生效：%d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/only", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Body.String() != "custom-405" {
		t.Errorf("自定义 405 未生效：%d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Custom") != "1" {
		t.Error("自定义 405 的响应头丢失")
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
		t.Errorf("自定义 405 的 Allow = %q", allow)
	}
}

func TestNotFoundNilFallsBackToStdlib(t *testing.T) {
	r := muxkit.New()
	r.NotFound(nil)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("状态码 = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "404 page not found") {
		t.Errorf("传 nil 后没有回退标准库文本：%s", rec.Body.String())
	}
}

func TestRecovery(t *testing.T) {
	r := muxkit.New(muxkit.WithMiddleware(muxkit.Recovery()))
	r.GET("/panic", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		panic("boom")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("状态码 = %d，期望 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"code":"internal"`) {
		t.Errorf("Recovery 响应不是 internal：%s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("Recovery 泄露了 panic 内容：%s", rec.Body.String())
	}
}

func TestRecoveryErrAbortHandler(t *testing.T) {
	r := muxkit.New(muxkit.WithMiddleware(muxkit.Recovery()))
	r.GET("/abort", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		panic(http.ErrAbortHandler)
	})

	defer func() {
		if recover() == nil {
			t.Fatal("http.ErrAbortHandler 应该重新 panic")
		}
	}()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/abort", nil))
}

func TestRecoveryWithHandler(t *testing.T) {
	var recovered any
	r := muxkit.New(muxkit.WithMiddleware(muxkit.RecoveryWithHandler(
		func(w http.ResponseWriter, req *http.Request, v any) {
			recovered = v
			w.WriteHeader(http.StatusTeapot)
			_, _ = w.Write([]byte("custom-panic"))
		},
	)))
	r.GET("/panic", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		panic("boom")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if rec.Code != http.StatusTeapot || rec.Body.String() != "custom-panic" {
		t.Errorf("自定义 Recovery 未生效：%d %q", rec.Code, rec.Body.String())
	}
	if recovered != "boom" {
		t.Errorf("RecoveryWithHandler 收到 %v", recovered)
	}
}
