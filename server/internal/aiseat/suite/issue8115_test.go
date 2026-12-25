package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTreasureEquipmentPostcombat8115 pins judged73's Gemcutter
// Buccaneer window (#8115): after combat, with every land tapped, a
// Treasure equip is paid by sacrificing the other Treasure, itself an
// Equipment. It passes with Config.EquipKeepsTreasureEquipment and is
// missed with it off, when the equip keeps its flat +0.90.
func TestTreasureEquipmentPostcombat8115(t *testing.T) {
	const id = "judged-8f655762-1030-s1"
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
	on := heuristic.DefaultConfig()
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(on), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.EquipKeepsTreasureEquipment = false
	for _, r := range Run(ctx, pos, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with EquipKeepsTreasureEquipment off; the switch is not what fixes it", r.ID)
		}
	}
}
