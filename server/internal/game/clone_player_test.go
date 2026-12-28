package game

import (
	"reflect"
	"testing"
)

// Every plain exported field of a Player survives a clone, and with it an
// undo (#9777: StartingDeckSize and AttemptedEmptyDraw did not).
func TestClonePlayerKeepsEveryPlainField(t *testing.T) {
	p := newPlayer("Alice", 0)
	v := reflect.ValueOf(p).Elem()
	plain := func(f reflect.Value) bool {
		return f.CanSet() && (f.CanInt() || f.CanUint() || f.Kind() == reflect.Bool || f.Kind() == reflect.String)
	}
	for i := range v.NumField() {
		switch f := v.Field(i); {
		case !plain(f):
		case f.CanInt():
			f.SetInt(7)
		case f.CanUint():
			f.SetUint(7)
		case f.Kind() == reflect.Bool:
			f.SetBool(true)
		default:
			f.SetString("x")
		}
	}
	got := reflect.ValueOf(clonePlayer(p)).Elem()
	for i := range v.NumField() {
		if plain(v.Field(i)) && !reflect.DeepEqual(got.Field(i).Interface(), v.Field(i).Interface()) {
			t.Errorf("%s: %v after the clone, want %v", v.Type().Field(i).Name, got.Field(i), v.Field(i))
		}
	}
}
