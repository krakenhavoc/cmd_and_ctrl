package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const laraCroftOracle = "ddfd9dca-c886-4e13-b467-990469c31a61"

func TestLaraCroftTombRaiderIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(laraCroftOracle)
	if !ok || spec.Name != "Lara Croft, Tomb Raider" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func laraGraveyardCard(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// The attack trigger offers only legendary artifact and legendary land
// cards in graveyards, exiles the chosen one with a discovery counter,
// and lets its controller play it this turn: a land in the second main
// phase (CR 305.1). Raid makes a Treasure at end of combat. The
// permission is gone next turn, and the opponent never had it.
func TestLaraCroftExilesWithADiscoveryCounterAndPlaysItThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	lara := effectstest.PushCatalogPermanent(g, me.ID, "Lara Croft, Tomb Raider", "Legendary Creature — Human Ranger", laraCroftOracle, false)
	land := laraGraveyardCard(g, opp, "Legendary Ruin", "Legendary Land", "")
	relic := laraGraveyardCard(g, opp, "Legendary Relic", "Legendary Artifact", "{2}")
	plain := laraGraveyardCard(g, opp, "Plain Relic", "Artifact", "{1}")
	hero := laraGraveyardCard(g, me, "Legendary Hero", "Legendary Creature — Human", "{1}")

	effectstest.DeclareAttack(t, g, opp.ID, lara)
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("no target prompt for the attack trigger")
	}
	for _, id := range []uuid.UUID{land, relic} {
		if !effectstest.HasID(prompt.PickTargetCards, id) {
			t.Errorf("a legendary artifact or land card is not offered: %s", id)
		}
	}
	for _, id := range []uuid.UUID{plain, hero} {
		if effectstest.HasID(prompt.PickTargetCards, id) {
			t.Errorf("a card that is not a legendary artifact or land is offered: %s", id)
		}
	}
	effectstest.PickCard(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.CardInExile(t, g, land); c.Counters["discovery"] != 1 {
		t.Fatalf("the exiled land has counters %v, want one discovery counter", c.Counters)
	}

	// Raid: a Treasure at end of combat.
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.NamedOnBattlefield(g, "Treasure", me.ID); n != 1 {
		t.Fatalf("Treasures = %d, want 1", n)
	}

	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if err := g.CastSpell(opp.ID, land, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("the opponent played a card Lara's permission is not theirs to use")
	}
	if !effectstest.ViewCastable(t, g, me.ID, land) {
		t.Error("the client is not offered the discovered land")
	}
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("play the discovered land: %v", err)
	}
	if !g.Battlefield.Contains(land) {
		t.Fatal("the land did not enter the battlefield")
	}
}

// "You may play a card from exile with a discovery counter on it this
// turn" is a rule about exile, not about the card the trigger exiled: a
// card already in exile with a discovery counter is opened too, and a
// card in exile without one is not. Next turn the permission is over.
func TestLaraCroftPermissionCoversEveryDiscoveryCardThisTurnOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	lara := effectstest.PushCatalogPermanent(g, me.ID, "Lara Croft, Tomb Raider", "Legendary Creature — Human Ranger", laraCroftOracle, false)
	old := uuid.New()
	bare := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: old, Name: "Old Find", TypeLine: "Sorcery", ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID,
			Counters: map[string]int{"discovery": 1}})
		g.Exile.PushTop(game.Card{InstanceID: bare, Name: "Bare Find", TypeLine: "Sorcery", ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
	})

	// No legendary artifact or land card anywhere: the trigger has no
	// target and still grants the permission.
	effectstest.DeclareAttack(t, g, opp.ID, lara)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)

	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, bare, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("a card without a discovery counter was cast from exile")
	}
	if err := g.CastSpell(me.ID, old, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast a card with a discovery counter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	// Next turn: over.
	again := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: again, Name: "Later Find", TypeLine: "Instant", ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID,
			Counters: map[string]int{"discovery": 1}})
	})
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("advance into the next turn: %v", err)
	}
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, again, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("the permission outlived its turn")
	}
}
