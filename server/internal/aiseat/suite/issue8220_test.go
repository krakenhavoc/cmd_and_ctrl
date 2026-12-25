package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBot122GraveyardCardExilePosition pins bot122's window for #8220:
// Ghost Vacuum at upkeep with the bot's own Deadeye Navigator and Venser,
// Shaper Savant in its graveyard (seed 12212201 turn 9). Its row now
// declares ExilesFromGraveyard, so Config.PriceGraveyardExile prices the
// pick by what the exile takes away. It passes, and is missed with that
// switch off.
func TestBot122GraveyardCardExilePosition(t *testing.T) {
	const id = "judged-6e67dd6b-2169-s1"
	var pos []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = append(pos, p)
		}
	}
	if len(pos) != 1 {
		t.Fatalf("%s not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, pos, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceGraveyardExile = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
		}
	}
}
