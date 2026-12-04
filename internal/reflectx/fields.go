// Package reflectx 提供 muxkit 内部共享的结构体字段遍历。
package reflectx

import (
	"reflect"
	"strings"
	"sync"
)

// Field 描述一个结构体字段。Index 是从根结构体出发的字段索引路径，
// 已经展开匿名嵌入；调用方不要修改 Struct 或 Index。
type Field struct {
	Struct reflect.StructField
	Index  []int
	Name   string // JSON 名；json:"-" 的字段在 AllFields 中为空
}

type cacheKey struct {
	t   reflect.Type
	all bool
}

var fieldCache sync.Map // cacheKey -> []Field

// Fields 返回 t 的 JSON 可见字段，展开匿名嵌入结构体。
// t 可以是结构体或指向结构体的指针；返回值只读。
//
// 这里只实现常用的 encoding/json 语义：匿名嵌入展开、json:"-" 跳过、
// 显式 json 名优先。同名嵌入字段的 dominance 规则比标准库简化，
// 按遍历顺序返回；调用方应避免有歧义的同名字段。
func Fields(t reflect.Type) []Field { return fields(t, false) }

// AllFields 与 Fields 类似，但保留 json:"-" 的导出字段，供显式字段路径
// 和 path tag 扫描使用。被忽略字段的 Name 为空。
func AllFields(t reflect.Type) []Field { return fields(t, true) }

func fields(t reflect.Type, all bool) []Field {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	key := cacheKey{t: t, all: all}
	if cached, ok := fieldCache.Load(key); ok {
		return cached.([]Field)
	}
	var out []Field
	collect(t, nil, &out, map[reflect.Type]bool{}, all)
	fieldCache.Store(key, out)
	return out
}

// Lookup 按 Go 字段名或 JSON 名查找 JSON 可见字段，包含匿名嵌入展开后的字段。
func Lookup(t reflect.Type, name string) (reflect.StructField, []int, bool) {
	return lookup(Fields(t), name)
}

// LookupAll 按 Go 字段名或 JSON 名查找字段，包括 json:"-" 的导出字段。
func LookupAll(t reflect.Type, name string) (reflect.StructField, []int, bool) {
	return lookup(AllFields(t), name)
}

func lookup(fields []Field, name string) (reflect.StructField, []int, bool) {
	for _, f := range fields {
		if f.Struct.Name == name || (f.Name != "" && f.Name == name) {
			return f.Struct, f.Index, true
		}
	}
	return reflect.StructField{}, nil, false
}

func collect(t reflect.Type, prefix []int, out *[]Field, stack map[reflect.Type]bool, all bool) {
	if stack[t] {
		return
	}
	stack[t] = true
	defer delete(stack, t)

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag, _ := f.Tag.Lookup("json")
		name, _, _ := strings.Cut(tag, ",")
		hidden := name == "-"
		if hidden && !all {
			continue
		}
		if hidden {
			name = ""
		}

		index := append(append([]int{}, prefix...), i)
		fieldType := f.Type
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		if f.Anonymous && !hidden && name == "" && fieldType.Kind() == reflect.Struct {
			collect(fieldType, index, out, stack, all)
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" && !hidden {
			name = f.Name
		}
		*out = append(*out, Field{Struct: f, Index: index, Name: name})
	}
}
