package testsst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// "Exile this artifact" names the Clock whose twelfth counter it was (CR
// 400.7): one that left and came back meanwhile is another object and stays,
// while the shuffle and the draw still happen (#9033).
func TestMidnightClockThatCameBackIsNotExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	clock := effectstest.PushCatalogPermanent(g, me.ID, "Midnight Clock", "Artifact", effectstest.MidnightClockOracle, false)
	effectstest.SeedLibrary(me, "L1", "L2", "L3", "L4", "L5", "L6", "L7", "L8", "L9", "L10")
	effectstest.AdvanceToMain(t, g)
	if err := g.AddCounter(clock, "hour", 12); err != nil {
		t.Fatal(err)
	}
	effectstest.FlickerInResponse(t, g, clock)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 7 {
		t.Errorf("hand = %d, want 7", got)
	}
	if !g.Battlefield.Contains(clock) {
		t.Error("the new Midnight Clock was exiled")
	}
}
