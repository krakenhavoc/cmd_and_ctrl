package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCompanionWaitsPositions pins #6768 (Config.CompanionWaits) on the
// two judged windows where the bot spent its three open mana on Jegantha:
// over Nature's Lore and Arcane Signet, and over the Go for the Throat it
// held for Questing Beast. The second is still a known miss, since the
// judge casts the removal now.
func TestCompanionWaitsPositions(t *testing.T) {
	want := map[string]Outcome{
		"judged-89d511f4-598-s1":  OutcomeAgree,
		"judged-15cb6502-1068-s3": OutcomeDisagree,
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if _, ok := want[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(want), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != want[r.ID] {
			t.Errorf("%s: %s, want %s: chose %q (%s)", r.ID, r.Outcome, want[r.ID], r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.CompanionWaits = false
	// #7719: casualty's copy prices the Go for the Throat over Jegantha
	// on its own, so it is off here to see the companion switch alone.
	cfg.PriceCasualtyCopy = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if !strings.Contains(r.Label, "(companion)") {
			t.Errorf("%s: with CompanionWaits off chose %q; the switch is not what fixes it", r.ID, r.Label)
		}
	}
}
