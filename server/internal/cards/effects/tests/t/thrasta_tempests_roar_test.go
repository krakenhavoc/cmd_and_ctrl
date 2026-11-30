package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// thrasta_tempests_roar_test.go — S82 seam trample-over-planeswalkers
// (#5458, #5501).

const thrastaOracle = "19d258fb-4cda-4cbb-b07a-8b4670488867"

func TestThrastaIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(thrastaOracle)
	if !ok {
		t.Fatal("Thrasta is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

// {3} less for each spell cast this turn, by any player.
func TestThrastaCostsThreeLessPerSpellCastThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	if got := effectstest.SelfPricedMV(t, g, me, thrastaOracle, "Legendary Creature — Dinosaur", "{10}{G}{G}"); got != 12 {
		t.Errorf("with no spells cast: %d, want 12", got)
	}
	g.WithWriteLock(func() {
		if g.SpellsCastThisTurn == nil {
			g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{}
		}
		g.SpellsCastThisTurn[me.ID] = game.CastTally{Total: 1}
		g.SpellsCastThisTurn[g.Seats[1].ID] = game.CastTally{Total: 2}
	})
	if got := effectstest.SelfPricedMV(t, g, me, thrastaOracle, "Legendary Creature — Dinosaur", "{10}{G}{G}"); got != 3 {
		t.Errorf("with three spells cast: %d, want 3", got)
	}
}

// Trample, haste and trample over planeswalkers are printed; hexproof only
// the turn it entered.
func TestThrastaKeywordsAndHexproofTheTurnItEntered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	thrasta := effectstest.PushCatalogPermanent(g, me.ID, "Thrasta, Tempest's Roar", "Legendary Creature — Dinosaur", thrastaOracle, true)
	old := effectstest.B12Push(g, me.ID, "Thrasta, Tempest's Roar", "Legendary Creature — Dinosaur", thrastaOracle, 7, 7)
	g.WithWriteLock(func() {
		if g.TurnTally.Entered == nil {
			g.TurnTally.Entered = map[uuid.UUID]int{}
		}
		g.TurnTally.Entered[thrasta] = 1
		g.BumpLayerVersionForTest()
	})
	if effectstest.HasKeywordOf(g, old, "hexproof") {
		t.Error("a Thrasta that did not enter this turn has hexproof")
	}
	for _, kw := range []string{"trample", "haste", game.KeywordTrampleOverPlaneswalkers, "hexproof"} {
		if !effectstest.HasKeywordOf(g, thrasta, kw) {
			t.Errorf("Thrasta lacks %s the turn it entered", kw)
		}
	}
}

// The clause the card was skipped for: attacking a planeswalker with three
// loyalty, unblocked, it deals 3 to the walker and 4 to its controller.
func TestThrastaTramplesOverAPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	thrasta := effectstest.B12Push(g, me.ID, "Thrasta, Tempest's Roar", "Legendary Creature — Dinosaur", thrastaOracle, 7, 7)
	pw := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Walker", TypeLine: "Legendary Planeswalker — Test",
		Owner: opp.ID, Controller: opp.ID, Counters: map[string]int{game.CounterLoyalty: 3},
	})
	life := opp.Life
	effectstest.DeclareAttack(t, g, pw, thrasta)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if g.Battlefield.Contains(pw) {
		t.Error("the walker survived")
	}
	if got := life - opp.Life; got != 4 {
		t.Errorf("the walker's controller lost %d, want 4", got)
	}
}
