package muxkit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/plsenp/muxkit"
)

type EmbeddedBase struct {
	ID    string `path:"id" json:"id"`
	Page  int    `query:"page" json:"page"`
	Token string `header:"X-Token" json:"-"`
}

type EmbeddedReq struct {
	EmbeddedBase
	Name string `query:"name" json:"name"`
}

func TestEmbeddedStructBinding(t *testing.T) {
	var got EmbeddedReq
	r := muxkit.New()
	r.GET("/embedded/{id}", func(ctx context.Context, in *EmbeddedReq) (*struct{}, error) {
		got = *in
		return &struct{}{}, nil
	})

	rq := httptest.NewRequest(http.MethodGet, "/embedded/42?page=3&name=yan", nil)
	rq.Header.Set("X-Token", "tok")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, rq)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200；body=%s", rec.Code, rec.Body.String())
	}
	if got.ID != "42" || got.Page != 3 || got.Token != "tok" || got.Name != "yan" {
		t.Errorf("嵌入字段绑定不完整：%+v", got)
	}
}

func TestFieldType_EmbeddedAndJSONName(t *testing.T) {
	typ := reflect.TypeFor[EmbeddedReq]()
	for _, path := range []string{"ID", "id", "EmbeddedBase.ID"} {
		ft, err := muxkit.FieldType(typ, path)
		if err != nil {
			t.Errorf("FieldType(%q) 失败：%v", path, err)
			continue
		}
		if ft.Kind() != reflect.String {
			t.Errorf("FieldType(%q) = %v，期望 string", path, ft)
		}
	}
}

func TestExplicitBinding_EmbeddedJSONName(t *testing.T) {
	type lookupBase struct {
		ID string `json:"id"`
	}
	type lookupReq struct {
		lookupBase
	}
	var got lookupReq
	r := muxkit.New()
	r.GET("/explicit/{id}", func(ctx context.Context, in *lookupReq) (*struct{}, error) {
		got = *in
		return &struct{}{}, nil
	}).Path("id", "id") // 用 JSON 名寻址嵌入字段

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/explicit/42", nil))
	if rec.Code != http.StatusOK || got.ID != "42" {
		t.Errorf("显式嵌入绑定失败：code=%d id=%q body=%s", rec.Code, got.ID, rec.Body.String())
	}
}

func TestDuplicateRouteDoesNotLeaveMetadata(t *testing.T) {
	r := muxkit.New()
	h := func(ctx context.Context, in *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	r.GET("/dup", h)

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("重复注册应该 panic")
			}
		}()
		r.GET("/dup", h)
	}()

	if got := len(r.Routes()); got != 1 {
		t.Errorf("失败注册后 Routes() 长度 = %d，期望 1", got)
	}
}

func TestNilHandlerPanicsAtRegistration(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil handler 应在注册时 panic")
		}
	}()
	var h muxkit.HandlerFunc[struct{}, struct{}]
	muxkit.New().GET("/nil", h)
}

func TestNilBindFuncPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil BindFunc 应 panic")
		}
	}()
	h := func(ctx context.Context, in *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	muxkit.New().GET("/nil-bind", h).BindFunc(nil)
}

func TestEmptyParamPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("空参数名/字段路径应 panic")
		}
	}()
	h := func(ctx context.Context, in *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	muxkit.New().GET("/empty", h).Path("", "ID")
}

func TestEmptyPatternPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("空 pattern 应 panic")
		}
	}()
	h := func(ctx context.Context, in *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	muxkit.New().GET("", h)
}
