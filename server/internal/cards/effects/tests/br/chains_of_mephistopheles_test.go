package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const chainsOracle = "eae87919-6322-4bd2-ae9c-b1ce25d686da"

func TestChainsOfMephistophelesIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(chainsOracle)
	if !ok || spec.Name != "Chains of Mephistopheles" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func chainsTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Chains of Mephistopheles", "Enchantment", chainsOracle, false)
	return g, me
}

// CR 121.2 / the replacement: a second draw is replaced by a discard, and a
// discarded card draws a card, so the hand size is unchanged and the
// graveyard grows.
func TestChainsOfMephistophelesDiscardThenDraws(t *testing.T) {
	g, me := chainsTable(t)
	keep := effectstest.HandSpell(me, "Kept Card", "Sorcery", "{1}")
	top := effectstest.TopOfLibrary(me, "Top Card", "Sorcery", "{1}")
	hand, lib := me.Hand.Size(), me.Library.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	p := effectstest.ChooseCardsPrompt(t, g)
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{keep}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !me.Graveyard.Contains(keep) || !me.Hand.Contains(top) {
		t.Fatal("the discarded card is not in the graveyard, or the draw did not happen")
	}
	if me.Hand.Size() != hand || me.Library.Size() != lib-1 {
		t.Fatalf("hand %d (want %d), library %d (want %d)", me.Hand.Size(), hand, me.Library.Size(), lib-1)
	}
}

// With no card in hand nothing can be discarded, so the player mills a card
// instead and draws nothing.
func TestChainsOfMephistophelesEmptyHandMills(t *testing.T) {
	g, me := chainsTable(t)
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

// Applies to every player: an opponent's extra draw is replaced too.
func TestChainsOfMephistophelesAppliesToOpponents(t *testing.T) {
	g, me := chainsTable(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	keep := effectstest.HandSpell(opp, "Kept Card", "Sorcery", "{1}")
	_ = me
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	p := effectstest.ChooseCardsPrompt(t, g)
	if p.Chooser != opp.ID {
		t.Fatalf("discard asked of %v, want the drawing opponent", p.Chooser)
	}
	if err := g.ResolveChooseCards(p.ID, opp.ID, []uuid.UUID{keep}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !opp.Graveyard.Contains(keep) {
		t.Fatal("the opponent's card was not discarded")
	}
}

// The first card drawn in each draw step is exempt (CR 504.1).
func TestChainsOfMephistophelesFirstDrawStepDrawIsNotReplaced(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Chains of Mephistopheles", "Enchantment", chainsOracle, false)
	effectstest.AdvanceToDrawStepOfSeat(t, g, 1)
	opp := g.Seats[1]
	if len(g.PendingChoices) != 0 {
		t.Fatal("the first draw of the draw step was replaced")
	}
	// A second draw that step is replaced by a discard.
	effectstest.HandSpell(opp, "Kept Card", "Sorcery", "{1}")
	if got := effectstest.DrawFor(t, g, opp, 1); got != 0 {
		t.Fatalf("the second draw drew %d cards, want it replaced", got)
	}
	if effectstest.ChooseCardsPrompt(t, g).Chooser != opp.ID {
		t.Fatal("the second draw was not replaced by a discard")
	}
}
