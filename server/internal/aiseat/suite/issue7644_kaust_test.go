package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestKaustStaysHomeForTheFaceDownAttacker pins #7644
// (Config.PriceFaceUpTapper) on the real window: the face-down Salt Road
// Ambushers attack and Kaust stays home to turn them up. It is missed with
// the switch off.
func TestKaustStaysHomeForTheFaceDownAttacker(t *testing.T) {
	for _, p := range loadIDs(t, "judged-60db2b8c-505-s1") {
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			cfg.PriceFaceUpTapper = on
			r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q", p.ID, on, r.Label)
			}
		}
	}
}
