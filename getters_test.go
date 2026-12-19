package fetchlayer_test

import (
	"reflect"
	"strings"
	"testing"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
)

// fill sets every field of v (recursively, one element per slice and map) to a
// non-zero value.
func fill(v reflect.Value, depth int) {
	switch v.Kind() {
	case reflect.Pointer:
		if depth > 8 {
			return
		}
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				fill(v.Field(i), depth)
			}
		}
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 { // json.RawMessage
			v.SetBytes([]byte(`{}`))
			return
		}
		s := reflect.MakeSlice(v.Type(), 1, 1)
		fill(s.Index(0), depth+1)
		v.Set(s)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		e := reflect.New(v.Type().Elem()).Elem()
		fill(e, depth+1)
		m.SetMapIndex(reflect.ValueOf("k"), e)
		v.Set(m)
	case reflect.String:
		v.SetString("s")
	case reflect.Int64:
		v.SetInt(7)
	case reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Interface:
		v.Set(reflect.ValueOf("any"))
	}
}

// Every getter on every response type returns the field's value, and the zero
// value on a nil receiver.
func TestGetters(t *testing.T) {
	c := fetchlayer.NewClient(fetchlayer.WithAPIKey("k"))
	seen := map[reflect.Type]bool{}
	var visit func(reflect.Type)
	visit = func(pt reflect.Type) { // pt is a pointer-to-struct type
		if seen[pt] || pt.Kind() != reflect.Pointer || pt.Elem().Kind() != reflect.Struct {
			return
		}
		seen[pt] = true
		full := reflect.New(pt.Elem())
		fill(full.Elem(), 0)
		null := reflect.Zero(pt)
		for i := 0; i < pt.NumMethod(); i++ {
			m := pt.Method(i)
			if !strings.HasPrefix(m.Name, "Get") || m.Type.NumIn() != 1 {
				continue
			}
			field := full.Elem().FieldByName(strings.TrimPrefix(m.Name, "Get"))
			got := m.Func.Call([]reflect.Value{full})[0]
			if field.IsValid() {
				want := field
				if field.Kind() == reflect.Pointer && field.Type().Elem().Kind() != reflect.Struct {
					want = field.Elem()
				}
				if !reflect.DeepEqual(got.Interface(), want.Interface()) {
					t.Errorf("%s.%s returned %v, want %v", pt.Elem(), m.Name, got, want)
				}
			}
			zero := m.Func.Call([]reflect.Value{null})[0]
			if !zero.IsZero() {
				t.Errorf("(*%s)(nil).%s = %v, want zero", pt.Elem(), m.Name, zero)
			}
			out := m.Type.Out(0)
			for out.Kind() == reflect.Slice || out.Kind() == reflect.Map {
				out = out.Elem()
			}
			if out.Kind() == reflect.Struct {
				out = reflect.PointerTo(out)
			}
			visit(out)
		}
	}
	for _, p := range fetchlayer.Platforms {
		svc := reflect.ValueOf(c).Elem().FieldByName(p.Field)
		for _, ep := range p.Endpoints {
			if ep.Method != "POST" {
				continue // media downloads return *http.Response
			}
			mt := svc.MethodByName(ep.GoMethod).Type()
			visit(mt.Out(0))
		}
	}
	if len(seen) < 500 {
		t.Errorf("visited %d response types, expected many more", len(seen))
	}
	t.Logf("checked getters on %d response types", len(seen))
}
