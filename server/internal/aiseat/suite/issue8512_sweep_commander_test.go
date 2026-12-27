package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestAWipeWaitsForALoneCommander pins #8512's turn-5 window: every
// opponent holds four or five cards, and the only creature on the board
// is golgari-reanimator's commander Meren of Clan Nel Toth. Priced at
// its whole body, Meren cleared the wipe reserve and Austere Command was
// cast (+0.53). Priced at its recast (Config.SweepCommanderRecast), as
// spot removal prices it, the bot passes.
func TestAWipeWaitsForALoneCommander(t *testing.T) {
	positions := loadIDs(t, "judged-bb5bbf6f-651-s0")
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
	cfg.SweepCommanderRecast = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with SweepCommanderRecast off it still passes; the switch is not what fixes it", r.ID)
		}
	}
}

// TestASevenCreatureSweepKeepsItsCast pins why #8512 needs its second
// switch: Showstopping Surprise takes 7 of the 10 opposing creatures at an
// opponent's end step, Kaust among them. With Kaust at his recast and the
// whole wipe reserve, the sweep falls under the instant bar and the bot
// passes; with Config.WipeReserveThinsOnBoards the reserve thins for a
// board that size, and it is cast.
func TestASevenCreatureSweepKeepsItsCast(t *testing.T) {
	positions := loadIDs(t, "counted-sweep-5b90cd0c-1019-s1")
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.WipeReserveThinsOnBoards = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with WipeReserveThinsOnBoards off it still casts; the reserve is not what keeps it", r.ID)
		}
	}
}
