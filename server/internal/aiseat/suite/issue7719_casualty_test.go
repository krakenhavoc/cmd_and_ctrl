package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCasualtyCopyPosition pins #7719 (Config.PriceCasualtyCopy) on
// judged-15cb6502-1068-s3: with casualty's copy priced, the casualty Go for
// the Throat at Questing Beast is the bot's cast. #6903's FetchBeforeCasts
// cracks Verdant Catacombs ahead of it, since the Swamp makes Mortify
// castable, so the position stays a known miss; with the fetch switch off
// the bot takes the judge's move, and with the copy unpriced it passes.
func TestCasualtyCopyPosition(t *testing.T) {
	var pos []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-15cb6502-1068-s3" {
			pos = append(pos, p)
		}
	}
	if len(pos) != 1 {
		t.Fatalf("judged-15cb6502-1068-s3 not found in %s", strengthDir)
	}
	ctx := context.Background()
	run := func(edit func(*heuristic.Config)) Result {
		cfg := heuristic.DefaultConfig()
		edit(&cfg)
		return Run(ctx, pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(func(c *heuristic.Config) { c.FetchBeforeCasts = false }); r.Outcome != OutcomeAgree {
		t.Errorf("fetch first off: %s, chose %q (%s), want the casualty cast", r.Outcome, r.Label, r.Reason)
	}
	if r := run(func(*heuristic.Config) {}); !strings.HasPrefix(r.Label, "Verdant Catacombs") || !strings.Contains(r.Reason, "+23.99") {
		t.Errorf("default: chose %q (%s), want the fetch ahead of the casualty cast", r.Label, r.Reason)
	}
	if r := run(func(c *heuristic.Config) { c.FetchBeforeCasts, c.PriceCasualtyCopy = false, false }); r.Label != "Pass priority" {
		t.Errorf("PriceCasualtyCopy off: chose %q (%s), want the old hold", r.Label, r.Reason)
	}
}
