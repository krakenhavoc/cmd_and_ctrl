package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestEarthFromTheGraveyard8034 is judged68's Heaven // Earth window
// (judged-506f1cd3-1633-s3): at 2 life against two creatures without
// flying, Earth for X=3 is the sweep the face declares
// (CardFaceView.Purpose, stamped in the frozen view as the server now
// sends it). Today's heuristic casts it; with FaceCastReadsPurpose off the
// face carries no purpose and Genesis Hydra wins, as in the game.
func TestEarthFromTheGraveyard8034(t *testing.T) {
	const id = "judged-506f1cd3-1633-s3"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.FaceCastReadsPurpose = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with FaceCastReadsPurpose off it still agrees; the switch is not what fixes it")
		}
	}
}
