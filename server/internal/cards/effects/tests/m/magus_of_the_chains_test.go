package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const magusOfTheChainsOracle = "401c5a8a-25f7-493a-b8d7-8679dd6949d6"

func TestMagusOfTheChainsIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(magusOfTheChainsOracle)
	if !ok || spec.Name != "Magus of the Chains" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func magusTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Magus of the Chains", "Creature — Human Wizard", magusOfTheChainsOracle, 2, 2)
	return g, me
}

// An extra draw is a discard; the discard buys one draw, which the Magus
// does not replace again (CR 614.5).
func TestMagusOfTheChainsDiscardsThenDrawsOnce(t *testing.T) {
	g, me := magusTable(t)
	keep := effectstest.HandSpell(me, "Kept Card", "Sorcery", "{1}")
	effectstest.HandSpell(me, "Other Card", "Sorcery", "{1}")
	top := effectstest.TopOfLibrary(me, "Top Card", "Sorcery", "{1}")
	hand, lib := me.Hand.Size(), me.Library.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	p := effectstest.ChooseCardsPrompt(t, g)
	if p.Chooser != me.ID {
		t.Fatalf("discard asked of %v, want the drawer", p.Chooser)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{keep}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !me.Graveyard.Contains(keep) || !me.Hand.Contains(top) {
		t.Fatal("the discarded card is not in the graveyard, or the draw did not happen")
	}
	if me.Hand.Size() != hand || me.Library.Size() != lib-1 {
		t.Fatalf("hand %d (want %d), library %d (want %d): the bought draw was replaced again", me.Hand.Size(), hand, me.Library.Size(), lib-1)
	}
}

// With an empty hand the player mills a card and draws nothing.
func TestMagusOfTheChainsEmptyHandMills(t *testing.T) {
	g, me := magusTable(t)
	for me.Hand.Size() > 0 {
		me.Hand.PopTop()
	}
	top := effectstest.TopOfLibrary(me, "Top Card", "Sorcery", "{1}")
	lib := me.Library.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Hand.Size() != 0 || !me.Graveyard.Contains(top) || me.Library.Size() != lib-1 {
		t.Fatalf("hand %d, milled=%v, library %d (want %d)", me.Hand.Size(), me.Graveyard.Contains(top), me.Library.Size(), lib-1)
	}
}
