package moderation

import "testing"

func TestKeyTellsNamesAtOneTableApart(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Ana", "ana", true},
		{"Ana", "  A.n.a ", true},
		{"José", "Jose", true},
		{"Ana", "\u0410na", true}, // a Cyrillic A
		{"Ana", "4na", true},
		{"Иван", "иван", true},
		{"李", "李", true},
		{"Player 2", "player 2", true},
		{"Player 2", "Player 6", false},
		{"Ana", "Ana 2", false},
		{"Иван", "Сара", false},
		{"Иван", "Галя", false},
		{"李", "王", false},
		{"Ana", "Bob", false},
	} {
		if got := Key(c.a) == Key(c.b); got != c.want {
			t.Errorf("Key(%q) == Key(%q) is %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
