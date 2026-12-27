package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8571: which entries are harm alone. An X of damage is burn, priced by
// what it kills.
func TestHarmsPlayerOnly(t *testing.T) {
	for _, tc := range []struct {
		name string
		e    *protocol.TargetPurposeView
		want bool
	}{
		{"undeclared", nil, false},
		{"Mind Rot", &protocol.TargetPurposeView{Discards: 2}, true},
		{"Bump in the Night", &protocol.TargetPurposeView{LifeLoss: 3}, true},
		{"Ozai's Cruelty", &protocol.TargetPurposeView{Damage: 2, Discards: 2}, true},
		{"Geth's Verdict", &protocol.TargetPurposeView{Sacrifices: "creature", LifeLoss: 1}, true},
		{"Cruel Edict", &protocol.TargetPurposeView{Sacrifices: "creature"}, false},
		{"Lightning Bolt", &protocol.TargetPurposeView{Damage: 3}, false},
		{"Sign in Blood", &protocol.TargetPurposeView{Draws: 2, LifeLoss: 2}, false},
		{"Wistful Thinking", &protocol.TargetPurposeView{Draws: 2, Discards: 4}, false},
	} {
		if got := harmsPlayerOnly(tc.e); got != tc.want {
			t.Errorf("%s: harmsPlayerOnly = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The kill bonus is for a kill: 3 life at a player on 4 is not one, at a
// player on 3 it is.
func TestPlayerHarmValueKillsOnlyWhenItKills(t *testing.T) {
	p := New()
	st := &state{w: p.cfg.Weights, view: &protocol.GameView{}, evals: map[string]*SeatEval{}}
	at := func(life int) float64 {
		v, _ := p.playerHarmValue(st, &SeatEval{Life: life}, "seat", &protocol.TargetPurposeView{LifeLoss: 3})
		return v
	}
	if v := at(4); v >= p.cfg.LethalBonus {
		t.Errorf("3 life at a player on 4 is priced %+.2f, a kill's price", v)
	}
	if v := at(3); v < p.cfg.LethalBonus {
		t.Errorf("3 life at a player on 3 is priced %+.2f, under the kill bonus %+.2f", v, p.cfg.LethalBonus)
	}
}
