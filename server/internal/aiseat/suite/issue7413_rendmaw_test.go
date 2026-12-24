package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRaceSpendsTheSpareReserveAtASeatOnThree pins #7413's second
// judged40 window (Config.RaceSpendsSpareReserve): the goaded Bird is
// already attacking heuristic1 on 3, and Rendmaw, Creaking Nest (5/5
// menace) and Bolg of the North (5/5) are home at 33 life against a
// crack-back of 6. heuristic1's three blockers can't touch the Bird, so
// the race's kill next turn was the Bird's alone, and the bot passed.
// With the switch on it adds Rendmaw: the race reads that a menace
// attacker takes two blockers, so the kill no longer rests on the Bird.
// With it off the bot passes again.
func TestRaceSpendsTheSpareReserveAtASeatOnThree(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-ed97f330-1181-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #7413 positions in %s", len(positions), strengthDir)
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
	cfg := heuristic.DefaultConfig()
	cfg.RaceSpendsSpareReserve = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
