package game

import "testing"

// "Protection from non-shiny cards" (Secret Lair, the plane; S8-39): the
// quality matches a source that is a card (it has a printing) and is
// neither foil-marked nor a Secret Lair printing. A source with no
// printing (a token, a copy) is not a card and is not matched.
func TestProtectionFromNonShinyCardsMatchesOnlyNonShinyCards(t *testing.T) {
	q, ok := ParseProtectionQuality(ProtectionFromNonShinyCards)
	if !ok || q.Kind != ProtectionQualityNonShinyCards || q.Kind.String() != "non_shiny_cards" {
		t.Fatalf("parsed (%+v, %v), want the non_shiny_cards kind", q, ok)
	}
	for _, tc := range []struct {
		name    string
		printed *PrintedFacts
		match   bool
	}{
		{"a non-shiny card", &PrintedFacts{SetCode: "m21", SetName: "Core Set 2021"}, true},
		{"a foil card", &PrintedFacts{SetCode: "m21", SetName: "Core Set 2021", Foil: true}, false},
		{"a Secret Lair card", &PrintedFacts{SetCode: "sld", SetName: "Secret Lair Drop"}, false},
		{"a token or a copy (no printing)", nil, false},
	} {
		src := Characteristic{Types: []string{"creature"}, SourcePrinted: tc.printed}
		if got := q.Matches(&src); got != tc.match {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.match)
		}
	}
}
