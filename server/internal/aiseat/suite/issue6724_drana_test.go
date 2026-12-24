package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestDranasHitMakesTheAllInLethal pins #6724's judged18 window
// (Config.FirstStrikeHitCounters): heuristic0 is on 14 with a 2/2 and a
// 1/1 lifelinker untapped and no flier. Drana's first-strike hit can't
// be blocked, so every other attacker deals its regular damage a point
// bigger and the all-in kills; the bot attacks heuristic0 with
// everything, as the judge did. The frozen view's Drana row carries its
// `attacker_counters` declaration, as a live view does. Without the
// switch the all-in reads 4 short and the bot sends Olivia at heuristic1
// as a two-turn race. #7413's Config.RaceSpendsSpareReserve is off in
// that check too: with it on, the race goes at heuristic0 instead ("13
// now + 9 next turn"), whose next-turn kill one removal can't stop, so
// the window agrees without Drana's counters.
func TestDranasHitMakesTheAllInLethal(t *testing.T) {
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-dc8e04b7-1840-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6724 positions in %s", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	// RaceSturdySeat reaches the same seat as a race, so it is held off
	// for both halves of the comparison.
	cfg := heuristic.DefaultConfig()
	cfg.RaceSturdySeat = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: without the sturdy race it chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg.FirstStrikeHitCounters = false
	cfg.RaceSpendsSpareReserve = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
