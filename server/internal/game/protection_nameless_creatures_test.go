package game

import "testing"

// "Protection from creatures with no names" (Fear of Forgetting Names, gap7
// f179): a closed grammar phrase whose quality matches a creature source whose
// name is empty, and nothing else.
func TestProtectionFromNamelessCreaturesMatchesOnlyCreaturesWithNoName(t *testing.T) {
	q, ok := ParseProtectionQuality(ProtectionFromNamelessCreatures)
	if !ok || q.Kind != ProtectionQualityNamelessCreatures || q.Kind.String() != "nameless_creatures" {
		t.Fatalf("parsed (%+v, %v), want the nameless_creatures kind", q, ok)
	}
	for _, tc := range []struct {
		name  string
		src   Characteristic
		match bool
	}{
		{"a creature with no name", Characteristic{Types: []string{"creature"}}, true},
		{"a creature with a name", Characteristic{Name: "Grizzly Bears", Types: []string{"creature"}}, false},
		{"a nameless artifact", Characteristic{Types: []string{"artifact"}}, false},
	} {
		src := tc.src
		if got := q.Matches(&src); got != tc.match {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.match)
		}
	}
	if _, ok := ParseProtectionQuality("protection from creatures with names"); ok {
		t.Error("the grammar is closed")
	}
}
