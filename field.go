package muxkit

import (
	"encoding"
	"encoding/base64"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/plsenp/muxkit/internal/reflectx"
)

var textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()

type fieldPathKey struct {
	t    reflect.Type
	path string
}

type fieldPathResult struct {
	index []int
	err   error
}

var fieldPathCache sync.Map // fieldPathKey -> fieldPathResult

// fieldByPath 按 "a.b.c" 形式定位字段。沿途遇到 nil 指针会自动分配，
// 这样 protobuf 的嵌套 message / optional 字段可以被直接写入。
func fieldByPath(v reflect.Value, path string) (reflect.Value, error) {
	index, err := fieldIndexPath(v.Type(), path)
	if err != nil {
		return reflect.Value{}, err
	}

	cur := v
	for i, idx := range index {
		for cur.Kind() == reflect.Pointer {
			if cur.IsNil() {
				if !cur.CanSet() {
					return reflect.Value{}, fmt.Errorf("muxkit: 无法为路径 %q 分配 nil 指针", path)
				}
				cur.Set(reflect.New(cur.Type().Elem()))
			}
			cur = cur.Elem()
		}
		if cur.Kind() != reflect.Struct {
			return reflect.Value{}, fmt.Errorf("muxkit: 路径 %q 的字段不是结构体", path)
		}
		f := cur.Field(idx)
		if i == len(index)-1 {
			if !f.CanSet() {
				return reflect.Value{}, fmt.Errorf("muxkit: 字段路径 %q 不可写", path)
			}
			return f, nil
		}
		cur = f
	}
	return cur, nil
}

func fieldIndexPath(t reflect.Type, path string) ([]int, error) {
	key := fieldPathKey{t: t, path: path}
	if cached, ok := fieldPathCache.Load(key); ok {
		res := cached.(fieldPathResult)
		return res.index, res.err
	}
	index, err := buildFieldIndexPath(t, path)
	fieldPathCache.Store(key, fieldPathResult{index: index, err: err})
	return index, err
}

func buildFieldIndexPath(t reflect.Type, path string) ([]int, error) {
	cur := t
	var out []int
	for _, seg := range strings.Split(path, ".") {
		for cur.Kind() == reflect.Pointer {
			cur = cur.Elem()
		}
		if cur.Kind() != reflect.Struct {
			return nil, fmt.Errorf("muxkit: 路径 %q 中 %q 不是结构体", path, seg)
		}
		f, index, ok := reflectx.LookupAll(cur, seg)
		if !ok {
			// 兼容显式写嵌入字段名（如 Base.ID）：AllFields 展开了匿名嵌入，
			// 直接 FieldByName 仍能找到嵌入字段本身。
			if sf, found := cur.FieldByName(seg); found {
				f, index, ok = sf, sf.Index, true
			}
		}
		if !ok {
			return nil, fmt.Errorf("muxkit: 找不到字段 %q（路径 %q）", seg, path)
		}
		out = append(out, index...)
		cur = f.Type
	}
	return out, nil
}

// FieldType 按 "a.b.c" 形式的字段路径取类型。
// 导出它，是为了让 OpenAPI 适配包能给参数生成 schema，而不必重复实现反射寻址。
func FieldType(t reflect.Type, path string) (reflect.Type, error) {
	return typeByPath(t, path)
}

// typeByPath 是 fieldByPath 的类型层版本，供 OpenAPI 生成参数 schema 时使用。
func typeByPath(t reflect.Type, path string) (reflect.Type, error) {
	index, err := fieldIndexPath(t, path)
	if err != nil {
		return nil, err
	}
	cur := t
	for _, idx := range index {
		for cur.Kind() == reflect.Pointer {
			cur = cur.Elem()
		}
		cur = cur.Field(idx).Type
	}
	return cur, nil
}

// setFieldValue 把若干字符串写入目标值。
// 传多个值时用于 query 的重复参数（?tag=a&tag=b），单值时直接取第一个。
func setFieldValue(dst reflect.Value, vals []string) error {
	if len(vals) == 0 {
		return nil
	}
	if !dst.CanSet() {
		return fmt.Errorf("muxkit: 目标字段不可写")
	}

	for dst.Kind() == reflect.Pointer {
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		dst = dst.Elem()
	}

	if dst.CanAddr() && dst.Type().Implements(textUnmarshalerType) {
		return unmarshalText(dst, vals[0])
	}
	if dst.CanAddr() {
		if u, ok := dst.Addr().Interface().(encoding.TextUnmarshaler); ok {
			if err := u.UnmarshalText([]byte(vals[0])); err != nil {
				return fmt.Errorf("muxkit: 解析 %q 失败: %w", vals[0], err)
			}
			return nil
		}
	}

	switch dst.Kind() {
	case reflect.String:
		dst.SetString(vals[0])

	case reflect.Bool:
		b, err := strconv.ParseBool(vals[0])
		if err != nil {
			return fmt.Errorf("muxkit: %q 不是合法布尔值", vals[0])
		}
		dst.SetBool(b)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(vals[0], 10, dst.Type().Bits())
		if err != nil {
			return fmt.Errorf("muxkit: %q 不是合法整数", vals[0])
		}
		dst.SetInt(n)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(vals[0], 10, dst.Type().Bits())
		if err != nil {
			return fmt.Errorf("muxkit: %q 不是合法无符号整数", vals[0])
		}
		dst.SetUint(n)

	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(vals[0], dst.Type().Bits())
		if err != nil {
			return fmt.Errorf("muxkit: %q 不是合法浮点数", vals[0])
		}
		dst.SetFloat(f)

	case reflect.Slice:
		if dst.Type().Elem().Kind() == reflect.Uint8 {
			raw, err := base64.StdEncoding.DecodeString(vals[0])
			if err != nil {
				return fmt.Errorf("muxkit: %q 不是合法 base64", vals[0])
			}
			dst.SetBytes(raw)
			return nil
		}
		sl := reflect.MakeSlice(dst.Type(), len(vals), len(vals))
		for i, v := range vals {
			if err := setFieldValue(sl.Index(i), []string{v}); err != nil {
				return err
			}
		}
		dst.Set(sl)

	default:
		return fmt.Errorf("muxkit: 不支持的字段类型 %s", dst.Type())
	}
	return nil
}

func unmarshalText(dst reflect.Value, raw string) error {
	u, ok := dst.Addr().Interface().(encoding.TextUnmarshaler)
	if !ok {
		return fmt.Errorf("muxkit: %s 未实现 encoding.TextUnmarshaler", dst.Type())
	}
	if err := u.UnmarshalText([]byte(raw)); err != nil {
		return fmt.Errorf("muxkit: 解析 %q 失败: %w", raw, err)
	}
	return nil
}
