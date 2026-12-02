package game

import "testing"

// #6084: a repeatable optional cost that exiles graveyard cards (squad's
// "Exile four cards from your graveyard") is one clause whose count is
// summed over the payments; every other plan's clause is returned as is.
func TestCastExileCardsCostSumsARepeatedClause(t *testing.T) {
	squad := AdditionalCost{
		Optional:   true,
		Key:        "squad",
		Repeat:     20,
		ExileCards: &ExileCost{N: 4, Label: "four cards", From: ZoneGraveyard},
	}
	optional := []AdditionalCost{squad}
	for _, tc := range []struct {
		chosen []int
		want   int
	}{
		{nil, -1},
		{[]int{0}, 4},
		{[]int{0, 0}, 8},
		{[]int{0, 0, 0}, 12},
	} {
		got := CastExileCardsCost(nil, optional, tc.chosen)
		switch {
		case tc.want < 0 && got != nil:
			t.Errorf("chosen %v: clause %+v, want none", tc.chosen, got)
		case tc.want >= 0 && (got == nil || got.N != tc.want || got.Zone() != ZoneGraveyard):
			t.Errorf("chosen %v: clause %+v, want %d graveyard cards", tc.chosen, got, tc.want)
		}
	}
	if squad.ExileCards.N != 4 {
		t.Errorf("summing rewrote the catalog's clause: N = %d", squad.ExileCards.N)
	}
	mandatory := &AdditionalCost{ExileCards: &ExileCost{N: 6, From: ZoneGraveyard}}
	if got := CastExileCardsCost(mandatory, nil, nil); got != mandatory.ExileCards {
		t.Errorf("a mandatory clause came back as %+v, want the clause itself", got)
	}
}
