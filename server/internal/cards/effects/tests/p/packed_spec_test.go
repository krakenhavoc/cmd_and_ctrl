package testsp

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestPackedSpecCarriesEveryField sets every field of a Spec in turn and
// packs it (#7516). Reflection cannot write an unexported field, so a new
// one has to be added to PackedSpec by hand; this names the known ones.
func TestPackedSpecCarriesEveryField(t *testing.T) {
	carried := map[string]bool{"room": true}
	typ := reflect.TypeFor[effects.Spec]()
	for i := range typ.NumField() {
		f := typ.Field(i)
		if !f.IsExported() {
			if !carried[f.Name] {
				t.Errorf("Spec.%s is unexported and PackedSpec does not carry it: add it to PackSpec and unpackInto", f.Name)
			}
			continue
		}
		var s effects.Spec
		want := nonZero(f.Type)
		reflect.ValueOf(&s).Elem().Field(i).Set(want)
		got := reflect.ValueOf(effects.PackSpec(s).Spec()).Field(i)
		if !same(got, want) {
			t.Errorf("Spec.%s = %v after packing, want %v", f.Name, got, want)
		}
	}
	if !reflect.ValueOf(effects.PackSpec(effects.Spec{}).Spec()).IsZero() {
		t.Error("an empty Spec did not come back empty")
	}
}

// nonZero is a value of t that is not its zero: the shallowest one.
func nonZero(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.String:
		v.SetString("x")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Slice:
		// Empty but not nil: a card can tell the two apart.
		v.Set(reflect.MakeSlice(t, 0, 1))
	case reflect.Map:
		v.Set(reflect.MakeMap(t))
	case reflect.Pointer:
		v.Set(reflect.New(t.Elem()))
	case reflect.Func:
		v.Set(reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { return nil }))
	case reflect.Array:
		v.Index(0).Set(nonZero(t.Elem()))
	case reflect.Struct:
		for i := range t.NumField() {
			if t.Field(i).IsExported() {
				v.Field(i).Set(nonZero(t.Field(i).Type))
				return v
			}
		}
		panic("no exported field in " + t.String())
	default:
		panic("nonZero: add a case for " + t.String())
	}
	return v
}

// same compares by identity where Go has no ==: a packed slice, map or
// func has to be the one the Spec held, not a copy.
func same(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.Slice, reflect.Map, reflect.Func:
		return a.IsNil() == b.IsNil() && a.Pointer() == b.Pointer()
	case reflect.Struct:
		for i := range a.NumField() {
			if a.Type().Field(i).IsExported() && !same(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	}
	return a.Interface() == b.Interface()
}

func BenchmarkLookup(b *testing.B) {
	id := effects.All()[0].OracleID
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := effects.Lookup(id); !ok {
			b.Fatal("missing")
		}
	}
}
