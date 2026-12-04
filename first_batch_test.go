package muxkit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/plsenp/muxkit"
)

func TestHeaderTag_CaseInsensitive(t *testing.T) {
	type req struct {
		Lower string `header:"x-token"`
		Upper string `header:"X-OTHER"`
	}
	var got req
	r := muxkit.New()
	r.GET("/header", func(ctx context.Context, in *req) (*struct{}, error) {
		got = *in
		return &struct{}{}, nil
	})

	rq := httptest.NewRequest(http.MethodGet, "/header", nil)
	rq.Header.Set("X-Token", "lower")
	rq.Header.Set("X-Other", "upper")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200；body=%s", rec.Code, rec.Body.String())
	}
	if got.Lower != "lower" {
		t.Errorf("小写 tag 没绑上 X-Token：%q", got.Lower)
	}
	if got.Upper != "upper" {
		t.Errorf("非 canonical tag 没绑上 X-Other：%q", got.Upper)
	}
}

func TestMaxBodyBytes_DefaultOversize(t *testing.T) {
	type req struct {
		Name string `json:"name"`
	}
	r := muxkit.New()
	r.POST("/body", func(ctx context.Context, in *req) (*struct{}, error) {
		return &struct{}{}, nil
	})

	body := `{"name":"ok"}` + strings.Repeat(" ", muxkit.DefaultMaxBodyBytes)
	rq := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader(body))
	rq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("状态码 = %d，期望 413；body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "request_too_large") {
		t.Errorf("413 响应缺少 request_too_large：%s", rec.Body.String())
	}
}

func TestMaxBodyBytes_CustomLimitAndChunkedBody(t *testing.T) {
	type req struct {
		Name string `json:"name"`
	}
	r := muxkit.New(muxkit.WithMaxBodyBytes(16))
	r.POST("/body", func(ctx context.Context, in *req) (*struct{}, error) {
		return &struct{}{}, nil
	})

	rq := httptest.NewRequest(http.MethodPost, "/body",
		strings.NewReader(`{"name":"0123456789abcdef"}`))
	rq.ContentLength = -1 // 模拟 chunked，强制走 MaxBytesReader 的读取路径
	rq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("状态码 = %d，期望 413；body=%s", rec.Code, rec.Body.String())
	}
}

func TestJSONBody_TrailingDataRejected(t *testing.T) {
	type req struct {
		Name string `json:"name"`
	}
	r := muxkit.New()
	r.POST("/body", func(ctx context.Context, in *req) (*struct{}, error) {
		return &struct{}{}, nil
	})

	rq := httptest.NewRequest(http.MethodPost, "/body",
		strings.NewReader(`{"name":"ok"}{"name":"extra"}`))
	rq.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("状态码 = %d，期望 400；body=%s", rec.Code, rec.Body.String())
	}
}

func TestHTTPError_5xxHidesMessage(t *testing.T) {
	r := muxkit.New()
	r.GET("/secret", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return nil, muxkit.NewStatusError(http.StatusInternalServerError, "db password leaked")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/secret", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("状态码 = %d，期望 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("5xx 泄露了原始消息：%s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"internal"`) {
		t.Errorf("5xx 响应缺少 internal code：%s", rec.Body.String())
	}
}

func TestHTTPError_4xxKeepsMessage(t *testing.T) {
	r := muxkit.New()
	r.GET("/bad", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return nil, muxkit.BadRequest("bad input")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/bad", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("状态码 = %d，期望 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "bad input") {
		t.Errorf("4xx 消息被隐藏了：%s", rec.Body.String())
	}
}

func TestGroup_PathJoinNormalizesSlashes(t *testing.T) {
	h := func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return &struct{}{}, nil
	}
	r := muxkit.New()
	r.Group("/v1/").GET("ping", h)
	r.Group("v2").GET("/ping", h)
	r.GET("/root", h)

	for _, path := range []string{"/v1/ping", "/v2/ping", "/root"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s 状态码 = %d，期望 200", path, rec.Code)
		}
	}
}

func TestHostPatternPreserved(t *testing.T) {
	r := muxkit.New()
	r.GET("example.com/host", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return &struct{}{}, nil
	})

	rq := httptest.NewRequest(http.MethodGet, "/host", nil)
	rq.Host = "example.com"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)
	if rec.Code != http.StatusOK {
		t.Fatalf("host pattern 状态码 = %d，期望 200；body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerContext_NilSafe(t *testing.T) {
	c := muxkit.Ctx(context.Background())
	if c != nil {
		t.Fatalf("Ctx(context.Background()) = %v，期望 nil", c)
	}

	c.SetStatus(http.StatusCreated)
	if got := c.Status(); got != 0 {
		t.Errorf("nil Context 的 Status() = %d，期望 0", got)
	}
	if got := c.Request(); got != nil {
		t.Errorf("nil Context 的 Request() = %v，期望 nil", got)
	}
	h := c.Header()
	if h == nil {
		t.Fatal("nil Context 的 Header() = nil，期望可写的空 header")
	}
	h.Add("X-Test", "1") // 不应 panic
}

func TestNilResponse_UsesSetStatus(t *testing.T) {
	r := muxkit.New()
	r.GET("/created", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		muxkit.Ctx(ctx).SetStatus(http.StatusCreated)
		return nil, nil
	})
	r.GET("/empty", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		return nil, nil
	})
	r.GET("/no-content", func(ctx context.Context, in *struct{}) (*struct{}, error) {
		muxkit.Ctx(ctx).SetStatus(http.StatusNoContent)
		return nil, nil
	})

	cases := []struct {
		path string
		want int
	}{
		{"/created", http.StatusCreated},
		{"/empty", http.StatusNoContent},
		{"/no-content", http.StatusNoContent},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s 状态码 = %d，期望 %d", tc.path, rec.Code, tc.want)
		}
	}
}
