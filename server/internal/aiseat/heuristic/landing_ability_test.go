package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAWalkerCastCountsTheRemovalItLandsWith pins Config.PriceLandingAbility
// (#6715, owner decision 2026-12-22).
func TestAWalkerCastCountsTheRemovalItLandsWith(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	off := cfg
	off.PriceLandingAbility = false
	dragon := creature(cardID(20), 1, "Shivan Dragon", 5, 5)
	mine := creature(cardID(21), 0, "Craw Wurm", 6, 4)
	walker := func(a ...protocol.LandingAbilityView) protocol.CardView {
		c := elspeth(cardID(1))
		c.LandingAbilities = a
		return c
	}
	gain := func(c protocol.CardView, bf ...protocol.CardView) float64 {
		with, _ := castRank(t, cfg, c, bf...)
		without, _ := castRank(t, off, c, bf...)
		return with - without
	}
	indestructible := dragon
	indestructible.Abilities = []string{"indestructible"}
	on := func(a protocol.LandingAbilityView, id string) protocol.LandingAbilityView {
		a.LoyaltyCost, a.Targets = -3, []string{id}
		return a
	}
	for _, tc := range []struct {
		name string
		c    protocol.CardView
		bf   protocol.CardView
		want bool
	}{
		{"a destroy", walker(on(protocol.LandingAbilityView{Destroys: true}, cardID(20))), dragon, true},
		{"an exile of an indestructible", walker(on(protocol.LandingAbilityView{Exiles: true}, cardID(20))), indestructible, true},
		{"a destroy of an indestructible", walker(on(protocol.LandingAbilityView{Destroys: true}, cardID(20))), indestructible, false},
		{"lethal damage", walker(on(protocol.LandingAbilityView{Damage: 5}, cardID(20))), dragon, true},
		{"too little damage", walker(on(protocol.LandingAbilityView{Damage: 4}, cardID(20))), dragon, false},
		{"only its own creature", walker(on(protocol.LandingAbilityView{Destroys: true}, cardID(21))), mine, false},
		{"no removal", walker(), dragon, false},
	} {
		if got := gain(tc.c, tc.bf); (got > 0) != tc.want {
			t.Errorf("%s adds %.2f to the cast, want more than nothing: %v", tc.name, got, tc.want)
		}
	}
	if heuristic.BaselineConfig().PriceLandingAbility || !heuristic.DefaultConfig().PriceLandingAbility {
		t.Error("want PriceLandingAbility on in DefaultConfig and off in BaselineConfig")
	}
}
