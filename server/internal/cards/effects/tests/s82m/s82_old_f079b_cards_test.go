package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const f079TryMyDeck = "1a9ebfcf-3392-40a0-84fa-d195dc2adc5a"

func TestF079TryMyDeckElementalOffersDemonstrateOnCommanderSpellsOnly(t *testing.T) {
	f079Full(t, f079TryMyDeck, "Try-My-Deck Elemental")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f079Seats(g)
	effectstest.PushCatalogPermanent(g, me.ID, "Try-My-Deck Elemental", "Creature — Elemental", f079TryMyDeck, false)
	// An ordinary creature spell: no demonstrate.
	effectstest.CastCatalogSpell(t, g, "Bear Cub", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestTriggerPrompt(g, me.ID); c != nil {
		t.Fatal("a non-commander spell was offered demonstrate")
	}
	// A commander spell: offered.
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Cmdr Bear", TypeLine: "Legendary Creature — Bear", Owner: me.ID, Controller: me.ID, IsCommander: true})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the commander: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	if c == nil {
		t.Fatal("no demonstrate prompt for a commander spell")
	}
	if err := g.ResolveTriggerPrompt(c.ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
}

func TestF079TryMyDeckElementalExemptsOnlyYourCommandersFromTheLegendRule(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f079Seats(g)
	effectstest.PushCatalogPermanent(g, me.ID, "Try-My-Deck Elemental", "Creature — Elemental", f079TryMyDeck, false)
	push := func(owner *game.Player, name string, cmdr bool) uuid.UUID {
		id := uuid.New()
		g.WithWriteLock(func() {
			g.Battlefield.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Legendary Creature — Bear", Owner: owner.ID, Controller: owner.ID, IsCommander: cmdr, Power: 1, Toughness: 1})
		})
		return id
	}
	a, b := push(me, "Dup Commander", true), push(me, "Dup Commander", true)
	g.RunStateChecksForTest()
	if c := effectstest.LegendPrompt(g, me.ID); c != nil || !g.Battlefield.Contains(a) || !g.Battlefield.Contains(b) {
		t.Fatal("two commanders of mine were subject to the legend rule")
	}
	push(me, "Dup Plain", false)
	push(me, "Dup Plain", false)
	g.RunStateChecksForTest()
	if effectstest.LegendPrompt(g, me.ID) == nil {
		t.Error("two ordinary legends of mine were exempted")
	}
	push(opp, "Dup Theirs", true)
	push(opp, "Dup Theirs", true)
	g.RunStateChecksForTest()
	if effectstest.LegendPrompt(g, opp.ID) == nil {
		t.Error("an opponent's two commanders were exempted")
	}
}
