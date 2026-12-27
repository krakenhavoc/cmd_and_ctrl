package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_evolve_8648_test.go — #8648: evolve's body
// declares its footprint in the engine's keyed-body table. Its real item,
// made by the engine as a greater creature enters through the entry path,
// is resolved beside an opponent's creature, and the test fails on
// anything it changes or emits outside what the trigger-order check reads
// off the declaration.
func TestEvolveFootprintDoesOnlyWhatItDeclares(t *testing.T) {
	steps := game.KeyedBodyFootprint("evolve/grow")
	if len(steps) == 0 {
		t.Fatal(`"evolve/grow" declares no footprint`)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
	raptor := effectstest.PushEvolveCreature(g, me.ID, "Cloudfin Raptor", 0, 1)
	effectstest.EnterCreature(t, g, me.ID, "Grizzly Bears", 2, 2)
	var item *game.StackItem
	for _, it := range g.StackMeta {
		if it != nil && it.Body == "evolve/grow" && it.SourceCardID == raptor {
			item = it
		}
	}
	if item == nil {
		t.Fatal(`no "evolve/grow" item on the stack`)
	}
	resolveWithinDeclaration(t, g, item, steps)
	if n := effectstest.PlusOnes(g, raptor); n != 1 {
		t.Fatalf("the evolver has %d +1/+1 counters, want 1", n)
	}
}
