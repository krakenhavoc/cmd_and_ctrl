package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAWalkerCastCountsTheSweepItLandsWith pins Config.PriceLandingSweep
// (#7633): what the switch adds to a planeswalker's cast.
func TestAWalkerCastCountsTheSweepItLandsWith(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	off := cfg
	off.PriceLandingSweep = false
	walker := func(label string, sweep protocol.SweepView) protocol.CardView {
		c := elspeth(cardID(1))
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "activated", Label: "+1: Create three 1/1 white Soldier creature tokens."},
			{Kind: "activated", Label: label, Purpose: &protocol.PurposeView{Sweep: &sweep}},
		}
		return c
	}
	const minus3 = "−3: Destroy all creatures with power 4 or greater."
	theirs := creature(cardID(20), 1, "Shivan Dragon", 5, 5)
	small := creature(cardID(21), 1, "Meren of Clan Nel Toth", 3, 4)
	mine := creature(cardID(22), 0, "Craw Wurm", 6, 4)
	for _, tc := range []struct {
		name string
		c    protocol.CardView
		bf   []protocol.CardView
		want bool
	}{
		{"an opposing 5/5 in range", walker(minus3, powerSweep), []protocol.CardView{theirs}, true},
		{"nothing in range", walker(minus3, powerSweep), []protocol.CardView{small}, false},
		{"only the bot's own creature", walker(minus3, powerSweep), []protocol.CardView{mine}, false},
		{"loyalty it does not have", walker("−7: Destroy all creatures.", powerSweep), []protocol.CardView{theirs}, false},
		{"its last loyalty", walker("−4: Destroy all creatures.", powerSweep), []protocol.CardView{theirs}, false},
		{"a −X", walker("−X: Destroy all creatures.", powerSweep), []protocol.CardView{theirs}, false},
		{"an ability that is no loyalty ability", walker("{3}: Destroy all creatures.", powerSweep), []protocol.CardView{theirs}, false},
	} {
		with, _ := castRank(t, cfg, tc.c, tc.bf...)
		without, _ := castRank(t, off, tc.c, tc.bf...)
		if got := with - without; got < 0 || (got > 0) != tc.want {
			t.Errorf("%s adds %.2f to the cast, want more than nothing: %v", tc.name, got, tc.want)
		}
	}

	// One loyalty ability a turn (CR 606.3): the better of the sweep and
	// the targeted removal, not both.
	both := walker(minus3, powerSweep)
	both.LandingAbilities = []protocol.LandingAbilityView{{Destroys: true, LoyaltyCost: -3, Targets: []string{cardID(20)}}}
	sweep, _ := castRank(t, cfg, walker(minus3, powerSweep), theirs)
	removal, _ := castRank(t, off, both, theirs)
	if got, _ := castRank(t, cfg, both, theirs); got != max(sweep, removal) {
		t.Errorf("the sweep is worth %.2f, the removal %.2f and both %.2f, want the better one", sweep, removal, got)
	}
	if heuristic.BaselineConfig().PriceLandingSweep || !heuristic.DefaultConfig().PriceLandingSweep {
		t.Error("want PriceLandingSweep on in DefaultConfig and off in BaselineConfig")
	}
}
