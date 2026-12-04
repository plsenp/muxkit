package kinopenapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plsenp/muxkit"
	"github.com/plsenp/muxkit/adapter/kinopenapi"

	"github.com/getkin/kin-openapi/openapi3"
)

type EmbeddedBase struct {
	ID    string `json:"id" path:"id"`
	Page  int    `json:"page" query:"page"`
	Token string `json:"-" header:"X-Token"`
}

type EmbeddedUser struct {
	EmbeddedBase
	Name string `json:"name"`
}

type EmbeddedReq struct {
	EmbeddedBase
	Filter string `json:"filter" query:"filter"`
}

func TestBuild_EmbeddedSchemaAndParams(t *testing.T) {
	r := muxkit.New()
	r.GET("/embedded/{id}", func(ctx context.Context, in *EmbeddedReq) (*EmbeddedUser, error) {
		return &EmbeddedUser{}, nil
	})

	doc, err := kinopenapi.Build(r, &openapi3.Info{Title: "t", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}

	user := doc.Components.Schemas["EmbeddedUser"]
	if user == nil || user.Value == nil {
		t.Fatalf("缺少 EmbeddedUser schema：%v", doc.Components.Schemas)
	}
	for _, want := range []string{"id", "page", "name"} {
		if _, ok := user.Value.Properties[want]; !ok {
			t.Errorf("schema 缺少展开字段 %q：%v", want, user.Value.Properties)
		}
	}
	if _, ok := user.Value.Properties["EmbeddedBase"]; ok {
		t.Error("匿名嵌入被当成普通属性 EmbeddedBase")
	}
	if _, ok := user.Value.Properties["X-Token"]; ok {
		t.Error("json:\"-\" 的 header 字段不应进入 schema")
	}

	op := doc.Paths.Find("/embedded/{id}").Get
	byName := map[string]*openapi3.Parameter{}
	for _, p := range op.Parameters {
		if p.Value != nil {
			byName[p.Value.Name] = p.Value
		}
	}
	for _, want := range []string{"id", "page", "filter", "X-Token"} {
		if _, ok := byName[want]; !ok {
			t.Errorf("缺少嵌入字段参数 %q：%v", want, byName)
		}
	}
	if !byName["id"].Required {
		t.Error("path 参数 id 应 required")
	}
	if byName["page"].Required {
		t.Error("query 参数 page 不应 required")
	}
}

func TestServe_BuildsOnce(t *testing.T) {
	r := buildRouter()
	calls := 0
	kinopenapi.Serve(r, "/openapi.json", &openapi3.Info{Title: "t", Version: "v1"},
		kinopenapi.WithRouteFilter(func(*muxkit.RouteMeta) bool {
			calls++
			return true
		}))
	if calls == 0 {
		t.Fatal("Serve 没有在注册时构建文档")
	}
	before := calls

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("第 %d 次请求状态码 = %d", i, rec.Code)
		}
	}
	if calls != before {
		t.Errorf("请求期间重复构建文档：before=%d after=%d", before, calls)
	}
}
