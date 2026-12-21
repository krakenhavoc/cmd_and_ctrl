package heuristic

import "testing"

// The catalog's discard-then-draw prompts (#7074), and two that are not.
func TestRummageDrawCountReadsTheCatalogsPrompts(t *testing.T) {
	cases := []struct {
		reason string
		named  int
		want   int
		ok     bool
	}{
		{"Thrilling Discovery — discard two cards to draw three?", 2, 3, true},
		{"Thrilling Discovery — discard two cards to draw three?", 0, 0, true},
		{"Kickoff Celebrations — discard a card to draw two?", 1, 2, true},
		{"Hangar Scrounger — you may discard a card; if you do, draw a card", 1, 1, true},
		{"Curse of Chaos — discard a card? If you do, draw a card.", 1, 1, true},
		{"Fable of the Mirror-Breaker — discard up to two cards, then draw that many", 2, 2, true},
		{"Celes, Rune Knight — discard any number of cards, then draw that many plus one", 0, 1, true},
		{"Veronica, Dissident Scribe — discard a card, then draw a card", 1, 1, true},
		{"Jecht Beam — each opponent discards a card and you draw a card", 1, 0, false},
		{"Faithless Looting — discard two cards", 2, 0, false},
	}
	for _, c := range cases {
		got, ok := rummageDrawCount(c.reason, c.named)
		if got != c.want || ok != c.ok {
			t.Errorf("rummageDrawCount(%q, %d) = %d, %v; want %d, %v", c.reason, c.named, got, ok, c.want, c.ok)
		}
	}
}
