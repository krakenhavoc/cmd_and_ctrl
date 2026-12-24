package effects

import (
	"iter"
	"reflect"
)

// packed_spec.go: how the registry stores a Spec (#7516). A Spec is over
// 4 KB and a card sets about five of its 240-odd fields, so 36,000 of
// them held as written cost about 175 MB of zeroes. The registry keeps
// only the fields a card sets and rebuilds the Spec when it is read.

// PackedSpec is a Spec stored as the fields it sets. Read it with Spec.
type PackedSpec struct {
	fields []packedField
	// room is Spec.room. Reflection cannot write an unexported field, so
	// each one is carried by hand (TestPackedSpecCarriesEveryField).
	room bool
}

// packedField is one set field of a Spec: its index and its value.
type packedField struct {
	index int
	value any
}

// PackSpec stores a Spec as the fields it sets. The copy is as shallow as
// an assignment: slices, maps, pointers and funcs are shared with s.
func PackSpec(s Spec) PackedSpec {
	v := reflect.ValueOf(&s).Elem()
	t := v.Type()
	n := 0
	for i := range t.NumField() {
		if t.Field(i).IsExported() && !v.Field(i).IsZero() {
			n++
		}
	}
	p := PackedSpec{room: s.room, fields: make([]packedField, 0, n)}
	for i := range t.NumField() {
		if t.Field(i).IsExported() && !v.Field(i).IsZero() {
			p.fields = append(p.fields, packedField{index: i, value: v.Field(i).Interface()})
		}
	}
	return p
}

// Spec rebuilds the Spec that was packed.
func (p PackedSpec) Spec() Spec {
	var s Spec
	p.unpackInto(&s)
	return s
}

// unpackInto writes the packed fields over a zero Spec.
func (p PackedSpec) unpackInto(s *Spec) {
	v := reflect.ValueOf(s).Elem()
	for _, f := range p.fields {
		// Set, not a type switch: an interface-typed field takes the
		// dynamic value back as it was.
		v.Field(f.index).Set(reflect.ValueOf(f.value))
	}
	s.room = p.room
}

// Each yields every registered Spec, in no particular order. A walk that
// keeps only a few fields wants this rather than All, whose slice is over
// 150 MB.
func Each() iter.Seq[Spec] {
	requireCompleteCatalog("Each")
	return func(yield func(Spec) bool) {
		// One buffer for the walk: Spec would allocate one per card.
		buf := new(Spec)
		for _, p := range Registry {
			*buf = Spec{}
			p.unpackInto(buf)
			if !yield(*buf) {
				return
			}
		}
	}
}
