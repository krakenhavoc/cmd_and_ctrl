package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestLoyaltyAbilityBeforeTheHoldPositions pins #7060
// (Config.FreeBeforeHold) on two judged16 windows re-played on develop
// 2908e671d:
//
//   - free-before-hold-09be7838-1024-s1 (65d743b3-1024, T1 seed 81111,
//     turn 28): esper-control holds Archivist of Oghma's mana and passed
//     with Elspeth, Sun's Champion's +1 unused;
//   - free-before-hold-da8ca022-794-s1 (3bde76d6-794, T4 seed 81412,
//     turn 21): orzhov-aristocrats holds four mana up for Utter End and
//     passed with Sorin, Lord of Innistrad's +1 unused.
//
// Today's heuristic activates the +1 first; with the switch off each
// window is the hold's bare pass again.
func TestLoyaltyAbilityBeforeTheHoldPositions(t *testing.T) {
	want := map[string]bool{
		"free-before-hold-09be7838-1024-s1": true,
		"free-before-hold-da8ca022-794-s1":  true,
	}
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #7060 positions in %s", len(positions), len(want), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.FreeBeforeHold = false
	// #7088: once Despark's exile at Purphoros is priced as removal, the
	// cast outranks the +1 in 09be7838-1024, and LoyaltyBeforeCast puts
	// the free +1 first instead; both rules are off here.
	cfg.LoyaltyBeforeCast = false
	// #6699: with Grumgully's counters priced, Utter End is worth casting
	// in da8ca022-794 rather than holding, which the position accepts too.
	cfg.OpposingEntryCounters = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with FreeBeforeHold off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
		}
	}
}
