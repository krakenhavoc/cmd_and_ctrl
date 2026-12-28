package heuristic

import (
	"context"
	"testing"
)

// shield_before_combat_internal_test.go is judged115's logged window
// (Config.ShieldCommanderBeforeCombat, shield_commander.go):
// testdata/judged115-greaves-off-aurelia.json.gz is seed 11500101, round 8,
// seat 1, its first main phase. Lightning Greaves are on Aurelia, the Law
// Above, and the Phyrexian Germ carries Kaldra Compleat (5/5, first strike,
// trample, indestructible, haste). The bot moved the Greaves onto the Germ.
func TestLoggedGreavesStayOnAurelia(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged115-greaves-off-aurelia.json.gz")
	const germ = "Lightning Greaves: Equip {0} targeting Phyrexian Germ"
	chose := func(on bool) string {
		cfg := DefaultConfig()
		cfg.ShieldCommanderBeforeCombat = on
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(false); got != germ {
		t.Fatalf("switch off: chose %q, want the logged %q, or the test shows nothing", got, germ)
	}
	if got := chose(true); got == germ {
		t.Errorf("chose %q: the Greaves leave the commander for a Germ with haste of its own", got)
	}
}
