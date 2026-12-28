package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The foretell cost Dream Devourer gives is the card's mana cost reduced by {2},
// {X} included, and X is chosen as the spell is cast for it (CR 107.3a).
func TestDreamDevourerForetellCostKeepsX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Dream Devourer", "Creature — Demon Cleric", "0ff7440b-b831-40a9-81c4-99d77bf93b8d", false)
	card := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: card, Name: "X Spell", TypeLine: "Sorcery", ManaCost: "{X}{2}{R}",
		Layout: "normal", Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionForetell, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.AdvanceToMain(t, g)
	cast := func(x int) error {
		return g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, FromZone: "exile", AlternativeCost: "foretell", XValue: x})
	}
	effectstest.DcMana(t, g, me.ID, "{C}{C}{C}{R}")
	if err := cast(4); err == nil {
		t.Fatal("X=4 was paid for with four mana: the foretell cost is {X}{R}")
	}
	if err := cast(3); err != nil {
		t.Fatalf("X=3 for {3}{R}: %v", err)
	}
	if it := g.StackMeta[card]; it == nil || it.XValue != 3 {
		t.Errorf("the spell on the stack does not have X = 3")
	}
}
