package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestChapterExilesSolRing pins #8103's Config.RemovalPricesRockTurns on
// judged-d4271053-510-s3: Summon: Yojimbo's chapter I, round 4, takes
// heuristic0's Sol Ring, and with the switch off it takes the Benthic
// Biomancer that the bot's own Redemption Arc goads.
func TestChapterExilesSolRing(t *testing.T) {
	const id = "judged-d4271053-510-s3"
	var pos []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = append(pos, p)
		}
	}
	if len(pos) != 1 {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
	ctx := context.Background()
	if r := Run(ctx, pos, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.RemovalPricesRockTurns = false
	if r := Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; !strings.Contains(r.Label, "Benthic Biomancer") {
		t.Errorf("%s with RemovalPricesRockTurns off: chose %q (%s), want the Biomancer as before", id, r.Label, r.Reason)
	}
}
