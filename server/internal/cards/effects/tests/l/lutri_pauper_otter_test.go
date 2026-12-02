package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const lutriPauperOtterOracle = "ffb6e274-dc19-4280-8dcd-020c5920ede2"

func TestLutriPauperOtterIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(lutriPauperOtterOracle)
	if !ok || spec.Name != "Lutri, Pauper Otter" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// Entering, it discards its controller's hand and then draws three.
func TestLutriPauperOtterDiscardsTheHandThenDrawsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.HandSpell(me, "Kept A", "Sorcery", "{1}")
	b := effectstest.HandSpell(me, "Kept B", "Sorcery", "{1}")
	effectstest.CastFromHandForTest(t, g, me, "Lutri, Pauper Otter", "Legendary Creature — Elemental Otter", "{3}{U/R}{U/R}", lutriPauperOtterOracle, game.CastSpellParams{})
	hand := me.Hand.Size()
	lib := me.Library.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(a) || !me.Graveyard.Contains(b) {
		t.Error("the hand was not discarded")
	}
	if me.Hand.Size() != 3 || me.Library.Size() != lib-3 {
		t.Errorf("hand %d (was %d), library %d (was %d): want three drawn after the discard", me.Hand.Size(), hand, me.Library.Size(), lib)
	}
}
