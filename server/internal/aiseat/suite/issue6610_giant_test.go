package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTauntThenTectonicGiant pins #6610's Tectonic Giant window
// (Config.SelfAttackDamage): Taunt from the Rampart leaves the seat on 11
// no blockers, and the Giant's attack trigger deals 3 to each opponent on
// top of 9 power. The frozen view carries the Giant row's declaration
// ({Fires: self_attacks, DamageEachOpponent: 3}), re-applied additively
// as a live view has it. Answered as judged with the switch, missed
// without it.
func TestTauntThenTectonicGiant(t *testing.T) {
	positions := loadIDs(t, "judged-1689e581-1531-s3")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SelfAttackDamage = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with SelfAttackDamage off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
