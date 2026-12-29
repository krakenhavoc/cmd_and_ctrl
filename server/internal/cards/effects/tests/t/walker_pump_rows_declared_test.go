package testst

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9794 (bot284): a planeswalker's "+1: Target creature gets +N/+M ...
// until end of turn" declares its printed amounts, so the heuristic prices
// the attack it opens (temporary_effect.go). Elspeth, Knight-Errant's
// row declared only the direction, and in 60 heads-up Oathbreaker games
// the bot never used it (0 of 178 offers).
func TestWalkerPumpRowsDeclareTheirAmounts(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		row          int
		want         game.Pump
	}{
		{"Elspeth, Knight-Errant", "eab0d8b9-c66f-402f-b259-f46f15cefd78", 1, game.Pump{Power: 3, Toughness: 3, Keywords: []string{"flying"}}},
		{"The Royal Scions", "4ecde8d1-e4ec-4bd9-8a80-49885b032557", 1, game.Pump{Power: 2, Keywords: []string{"first strike", "trample"}}},
		// Tomik's double strike is not declared: it is not on every pick.
		{"Ral, Smitten with Order", "8f8aefe6-3364-49c8-b559-1853c778a403", 0, game.Pump{Power: 1, Toughness: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, ok := effects.Lookup(tc.oracle)
			if !ok || len(spec.Activated) <= tc.row {
				t.Fatalf("%s is not registered with row %d", tc.name, tc.row)
			}
			tp := spec.Activated[tc.row].Purpose.Targets
			if tp == nil {
				t.Fatalf("%s row %d declares no target entry", tc.name, tc.row)
			}
			ts := *tp
			if len(ts) != 1 || ts[0].UntilEndOfTurn != game.TargetBenefit || ts[0].Pump == nil {
				t.Fatalf("%s row %d declares %+v, want a benefit with its Pump", tc.name, tc.row, ts)
			}
			p := ts[0].Pump
			if p.Power != tc.want.Power || p.Toughness != tc.want.Toughness || !slices.Equal(p.Keywords, tc.want.Keywords) {
				t.Errorf("%s row %d declares %+v, want %+v", tc.name, tc.row, *p, tc.want)
			}
		})
	}
}

// #9794: and Elspeth's other +1 declares the 1/1 body it makes, as
// Garruk Wildspeaker's Beast and Liliana, Death's Majesty's Zombie do.
// With `Tokens: 1` alone the Soldier was priced as no body at all, so once
// the pump was priced it won nearly every activation.
func TestElspethSoldierRowDeclaresItsBody(t *testing.T) {
	spec, ok := effects.Lookup("eab0d8b9-c66f-402f-b259-f46f15cefd78")
	if !ok || len(spec.Activated) != 3 {
		t.Fatal("Elspeth, Knight-Errant is not registered with three loyalty rows")
	}
	p := spec.Activated[0].Purpose
	if p.Tokens != 1 || p.CreatureTokens != 1 || p.CreatureTokenPower != 1 || p.CreatureTokenToughness != 1 {
		t.Errorf("Elspeth's Soldier row declares %+v, want one 1/1 creature token", p)
	}
}
