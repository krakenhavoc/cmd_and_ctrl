package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_work_test.go pins #10267's count of the planner's work
// (equipDryRunWork, equip_dry_run_cap.go): a decision whose base run makes
// more estimates than the budget gives no equip move a dry run, however few
// declarations it makes, and the board TestEquipDryRunCapRunsTheHardestHittersFirst
// plays is left to the declaration count.

// wideCapInput is capInput's board with walls more 0/4 walls with reach at
// the opponent's side: every declaration's planner weighs every flier
// against every wall.
func wideCapInput(t *testing.T, n, wide, walls int) aiseat.Input {
	in := capInput(t, n, wide)
	v := in.View
	v.Battlefield.Cards = append([]protocol.CardView(nil), v.Battlefield.Cards...)
	for i := range walls {
		v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(90+i), 1, "Wall", 0, 4, keywords("reach", "defender")))
	}
	in.View = v
	return in
}

func TestEquipDryRunWorkCutsAnExpensiveBaseRun(t *testing.T) {
	in := wideCapInput(t, 3, 16, 8)
	on, off := capReasons(capPolicy(true), in), capReasons(capPolicy(false), in)
	proven := 0
	for i := 1; i <= 3; i++ {
		if !strings.Contains(off[i], noProvenGain) {
			proven++
		}
		if !strings.Contains(on[i], noProvenGain) {
			t.Errorf("capped, move %d: %q; past the work budget no move has a dry run", i, on[i])
		}
	}
	if proven == 0 {
		t.Fatalf("uncapped, no move is proven (%v): the board shows nothing", off)
	}
}
