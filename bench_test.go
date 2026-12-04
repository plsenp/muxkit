package muxkit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plsenp/muxkit"
)

type benchWriter struct {
	header http.Header
	code   int
}

func (w *benchWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *benchWriter) WriteHeader(code int)        { w.code = code }
func (w *benchWriter) Write(p []byte) (int, error) { return len(p), nil }

func BenchmarkRouteDispatch(b *testing.B) {
	r := muxkit.New()
	r.GET("/users/{id}", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return &struct{}{}, nil
	})
	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	w := &benchWriter{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.ServeHTTP(w, req)
	}
}

func BenchmarkExplicitBinding(b *testing.B) {
	type req struct {
		ID   string
		Page int
		Name string
	}
	type resp struct {
		ID string `json:"id"`
	}
	r := muxkit.New()
	r.GET("/users/{id}", func(ctx context.Context, in *req) (*resp, error) {
		return &resp{ID: in.ID}, nil
	}).Path("id", "ID").Query("page", "Page").Query("name", "Name")
	httpReq := httptest.NewRequest(http.MethodGet, "/users/42?page=3&name=yan", nil)
	w := &benchWriter{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.ServeHTTP(w, httpReq)
	}
}
