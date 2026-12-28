package heuristic

import (
	"context"
	"strings"
	"testing"
)

// ninja_hold_casts_internal_test.go pins #8272's Config.NinjaHoldKeepsCasts
// (ninja_hold_casts.go) on bot129's seed 12901000 game 15519579, round 10,
// seat 1 (dimir-ninjas): at 14 life under Avenger of Zendikar and twelve
// Plants, Kindred Dominance (+65.77) is held for this combat's ninjutsu.
// Off, the turn plan Silver-Fur Master → Ledger Shredder (+6.56) spends
// its mana, as logged. On, nothing is cast before combat that leaves the
// wipe unpaid, and the same window after combat casts the wipe.
func TestNinjaHoldKeepsTheHeldCastsMana(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot129-kindred-dominance.json.gz")
	chose := func(on bool, step string) (string, string) {
		t.Helper()
		cfg := DefaultConfig()
		cfg.NinjaHoldKeepsCasts = on
		// #9123 (chosen_type_sweep.go) reads the Dominance whole, and then
		// Cauldron of Essence's drains on the fourteen deaths kill the bot
		// at 14 life, so the cast is refused (chosen_type_sweep_internal_test.go).
		// The hold is pinned at the Partial price it was logged at.
		cfg.ChosenTypeSweepPricesPick = false
		in := in
		v := in.View
		v.Turn.Step = step
		in.View = v
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label, d.Reason
	}
	if got, why := chose(false, "precombat_main"); got != "Cast Silver-Fur Master" || !strings.HasPrefix(why, "plan: Silver-Fur Master → Ledger Shredder") {
		t.Errorf("switch off: chose %q (%s), want the logged plan, or the test shows nothing", got, why)
	}
	got, why := chose(true, "precombat_main")
	if got != "Pass priority" || !strings.Contains(why, "Kindred Dominance") {
		t.Errorf("switch on: chose %q (%s), want a pass that holds Kindred Dominance for after combat", got, why)
	}
	if got, why := chose(true, "postcombat_main"); got != "Cast Kindred Dominance" {
		t.Errorf("after combat: chose %q (%s), want Kindred Dominance", got, why)
	}
}
