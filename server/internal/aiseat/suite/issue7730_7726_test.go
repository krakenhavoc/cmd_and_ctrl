package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBlocks7730And7726Windows pins two of #7141's judged block windows.
//
// judged-7f2eb85e-772-s3 (#7730, Config.BlockPricesSizeGrowth): its
// frozen view predates Old Stickfingers' size_counts, so as captured it
// stays a known miss. With what the server sends for it now, the double
// block on Satya spends the face-down Phyrexian Arena, not Stickfingers.
//
// judged-6d3a0a0e-2449-s3 (#7726, Config.BlockChargesWither): Valgavoth
// no longer blocks the wither Village Pillagers; Harsh Mentor can chump
// it and Valgavoth block a creature without wither.
//
// Each passes today and is missed with its switch off.
func TestBlocks7730And7726Windows(t *testing.T) {
	type window struct {
		stamp func(*Position) int
		off   func(*heuristic.Config)
	}
	windows := map[string]window{
		"judged-7f2eb85e-772-s3": {
			stamp: func(p *Position) int {
				n := 0
				cs := p.Input.View.Battlefield.Cards
				for i := range cs {
					if cs[i].Name == "Old Stickfingers" {
						cs[i].Purpose = &protocol.PurposeView{SizeCounts: "graveyard_creature"}
						n++
					}
				}
				return n
			},
			off: func(c *heuristic.Config) { c.BlockPricesSizeGrowth = false },
		},
		"judged-6d3a0a0e-2449-s3": {
			off: func(c *heuristic.Config) { c.BlockChargesWither = false },
		},
	}
	ctx := context.Background()
	found := 0
	for _, shared := range loadStrength(t) {
		w, ok := windows[shared.ID]
		if !ok {
			continue
		}
		found++
		// A private copy: loadStrength's positions are shared.
		pos, err := LoadFile(shared.path)
		if err != nil {
			t.Fatal(err)
		}
		if w.stamp != nil && w.stamp(&pos) != 1 {
			t.Fatalf("%s: stamped nothing", pos.ID)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		w.off(&cfg)
		for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
	if found != len(windows) {
		t.Fatalf("found %d of the %d windows in %s", found, len(windows), strengthDir)
	}
}
