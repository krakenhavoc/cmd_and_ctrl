package suite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDeadlyDisputeDrainsTheLastOpponent pins #7634's
// Config.CastDeathDrainByLife on the board of judged-9c0352b2-1793-s1:
// the last opponent at 5, Cauldron of Essence on the battlefield, and
// Deadly Dispute castable with a 3/3 Elephant token to sacrifice. The
// frozen view predates the Cauldron's declared drain (#7748), so the
// position itself stays a known miss and this declares it on a copy, as a
// live view does.
func TestDeadlyDisputeDrainsTheLastOpponent(t *testing.T) {
	const id = "judged-9c0352b2-1793-s1"
	pos, err := LoadFile(filepath.Join(strengthDir, id+".json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	declared := false
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		if c.Name != "Cauldron of Essence" {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "triggered" {
				continue
			}
			if r.Purpose != nil {
				t.Fatal("the frozen view declares the drain; the position should pass by itself")
			}
			r.Purpose = &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}
			declared = true
		}
	}
	if !declared {
		t.Fatal("no Cauldron of Essence trigger on the battlefield")
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.CastDeathDrainByLife = on
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if agree := r.Outcome == OutcomeAgree; agree != on {
				t.Errorf("CastDeathDrainByLife %v chose %q", on, r.Label)
			}
		}
	}
}
