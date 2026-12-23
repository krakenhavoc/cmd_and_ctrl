package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// auroraShifterCopyReason is the reflexive pick's reason since #7422.
const auroraShifterCopyReason = "another target creature you control for this creature to become a copy of"

// TestAuroraShifterDoesNotCopyItsLegendaryCommanderPosition pins #7422 on
// judged39's judged-0dce49f8-1253-s3 (seed 7390110, round 7): Aurora
// Shifter's "becomes a copy of another target creature you control" among
// Eldrazi Displacer, Overclocked Electromancer and Satya, Aetherflux
// Genius. The frozen view predates the wording (its reason is "another
// target creature you control"), so it stays a known miss; a copy with the
// reason the card now asks takes a creature that is not legendary.
func TestAuroraShifterDoesNotCopyItsLegendaryCommanderPosition(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-0dce49f8-1253-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #7422 positions in %s", len(positions), strengthDir)
	}
	frozen := positions
	pos := positions[0]
	choices := append([]protocol.PendingChoiceView(nil), pos.Input.View.PendingChoices...)
	found := false
	for i := range choices {
		if choices[i].Kind == "pick_target" && choices[i].Source == pos.Input.Moves[0].Source.String() {
			choices[i].Reason = auroraShifterCopyReason
			found = true
		}
	}
	if !found {
		t.Fatal("no Aurora Shifter pick_target in the window")
	}
	pos.Input.View.PendingChoices = choices
	positions = []Position{pos}

	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s with the copy wording: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	// The frozen view, without the wording, is the known miss: Satya.
	for _, r := range Run(ctx, frozen, cur, RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: the frozen view agrees too; the wording is not what fixes it", r.ID)
		}
	}
	// With the copy pricing off the wording still keeps the gain rule
	// off the pick (own_pick_gain.go reads "copy"), so the first offer,
	// a creature that is not legendary, is taken either way.
	cfg := heuristic.DefaultConfig()
	cfg.PriceBecomeCopyPicks = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s with the copy wording and PriceBecomeCopyPicks off: chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
}
