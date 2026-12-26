package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestColorGapDiscards7242 is Config.DiscardColorGapWeighs
// (heuristic/discard_color_gap.go, #7242) on its frozen window
// judged-9f30b188-1068-s3: Storm of Memories, {2}{R}{R}{R} on one red
// source, was kept over a castable Leaping Ambush. It passes with the
// switch on and misses with it off.
func TestColorGapDiscards7242(t *testing.T) {
	for _, id := range []string{"judged-9f30b188-1068-s3"} {
		pos, err := LoadFile(loadIDs(t, id)[0].path)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		cfg.DiscardColorGapWeighs = false
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with DiscardColorGapWeighs off it still agrees; the switch is not what fixes it", id)
			}
		}
	}
}
