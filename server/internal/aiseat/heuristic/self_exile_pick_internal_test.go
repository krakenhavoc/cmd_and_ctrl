package heuristic

import "testing"

// The enters trigger exiles nothing, and a label that returns "it" from
// exile is not the shape: only a trigger that exiles its own source first
// skips it.
func TestSelfExileShapeIsReadFromTheLabel(t *testing.T) {
	for key, want := range map[string]bool{
		"x|triggered|1|Greenwarden of Murasa — exile it and return a card from your graveyard to your hand|step0": true,
		"x|triggered|0|Greenwarden of Murasa — return a card from your graveyard to your hand|step0":              false,
		"x|triggered|0|Eternal Witness — return target card in your graveyard to your hand|step0":                 false,
		"x|triggered|0|Banisher Priest — return the exiled card to the battlefield|step0":                         false,
		"": false,
	} {
		if got := exilesItsSourceFirst(key); got != want {
			t.Errorf("%q: exiles its source first = %v, want %v", key, got, want)
		}
	}
}
