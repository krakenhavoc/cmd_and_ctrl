package game

import "testing"

// "Protection from enemy-colored multicolored" (Frenemy of the Guildpact, S82
// gap7 f038, #6479): a closed grammar phrase whose quality matches a source
// that is exactly two colours forming an enemy pair, and nothing else.
func TestProtectionFromEnemyColoredMulticoloredMatchesOnlyEnemyPairs(t *testing.T) {
	q, ok := ParseProtectionQuality(ProtectionFromEnemyColoredMulticolored)
	if !ok || q.Kind != ProtectionQualityEnemyColoredMulticolored || q.Kind.String() != "enemy_colored_multicolored" {
		t.Fatalf("parsed (%+v, %v), want the enemy_colored_multicolored kind", q, ok)
	}
	if toks, ok := ProtectionTokens("protection from enemy-colored multicolored"); !ok || len(toks) != 1 {
		t.Errorf("ProtectionTokens = %v, %v", toks, ok)
	}
	for _, tc := range []struct {
		name   string
		colors []string
		match  bool
	}{
		{"white-black", []string{"W", "B"}, true},
		{"blue-red", []string{"R", "U"}, true},
		{"black-green", []string{"B", "G"}, true},
		{"red-white", []string{"W", "R"}, true},
		{"green-blue", []string{"U", "G"}, true},
		{"white-blue (allies)", []string{"W", "U"}, false},
		{"blue-black (allies)", []string{"U", "B"}, false},
		{"black-red (allies)", []string{"B", "R"}, false},
		{"red-green (allies)", []string{"R", "G"}, false},
		{"green-white (allies)", []string{"G", "W"}, false},
		{"a monocoloured source", []string{"B"}, false},
		{"a colourless source", nil, false},
		{"three colours holding an enemy pair", []string{"W", "U", "B"}, false},
	} {
		src := Characteristic{Colors: tc.colors}
		if got := q.Matches(&src); got != tc.match {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.match)
		}
	}
}
