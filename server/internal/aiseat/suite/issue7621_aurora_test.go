package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAuroraShifterPicksWithTheirWordingAreNotLegends is #7621's reading of
// two more of Aurora Shifter's copy picks, beside #7422's
// (issue7422_aurora_test.go). Both frozen views predate the wording #7422
// gave the prompt: nothing in them says the pick is copied, so they stay
// known misses. Asked as the card asks today, the bot copies the creature
// that is not legendary.
func TestAuroraShifterPicksWithTheirWordingAreNotLegends(t *testing.T) {
	want := map[string]bool{"judged-0947c92c-565-s3": true, "judged-085cef26-668-s0": true}
	var positions []Position
	for _, p := range loadStrength(t) {
		if !want[p.ID] {
			continue
		}
		choices := append([]protocol.PendingChoiceView(nil), p.Input.View.PendingChoices...)
		for i := range choices {
			choices[i].Reason = auroraShifterCopyReason
		}
		p.Input.View.PendingChoices = choices
		positions = append(positions, p)
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(want), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s with the copy wording: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceBecomeCopyPicks = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with PriceBecomeCopyPicks off too: the test shows nothing", r.ID)
		}
	}
}
