package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const ravenGuildInitiateOracle = "67a1529f-aa37-4df8-97e3-5b1d8c03a76f"

func TestRavenGuildInitiateIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(ravenGuildInitiateOracle)
	if !ok || spec.Name != "Raven Guild Initiate" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// ravenTable casts Raven Guild Initiate face down beside a Bird and a
// Bear its controller controls.
func ravenTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bird := effectstest.B12Creature(g, me.ID, "Test Bird", "Creature — Bird", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Test Bear", "Creature — Bear", 2, 2)
	raven := effectstest.RfdHandCard(me, "Raven Guild Initiate", "Creature — Human Wizard", "{2}{U}", ravenGuildInitiateOracle, 1, 4)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, raven, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, raven); !ok || !c.FaceDown {
		t.Fatal("the face-down Initiate is not on the battlefield")
	}
	return g, me, raven, bird, bear
}

// Morph—Return a Bird: a Bear can't pay it; the Bird does, goes to its
// owner's hand, and the Initiate is a 1/4.
func TestRavenGuildInitiateReturnsABird(t *testing.T) {
	g, me, raven, bird, bear := ravenTable(t)
	for name, ids := range map[string][]uuid.UUID{"none": nil, "a Bear": {bear}, "two": {bird, bear}, "itself": {raven}} {
		if err := g.PerformSpecialAction(me.ID, raven, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: ids}); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	if err := g.PerformSpecialAction(me.ID, raven, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: []uuid.UUID{bird}}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if !me.Hand.Contains(bird) {
		t.Fatal("the Bird did not return to its owner's hand")
	}
	if _, on := effectstest.BattlefieldCard(g, bear); !on {
		t.Fatal("the Bear left the battlefield")
	}
	c := effectstest.LayeredCard(t, g, raven)
	if c.FaceDown {
		t.Fatal("the Initiate stayed face down")
	}
	if e := c.Effective(); e.Power != 1 || e.Toughness != 4 {
		t.Fatalf("P/T = %d/%d, want 1/4", e.Power, e.Toughness)
	}
}

// With no Bird it can't be turned face up.
func TestRavenGuildInitiateNeedsABird(t *testing.T) {
	g, me, raven, bird, _ := ravenTable(t)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(bird) })
	if err := g.PerformSpecialAction(me.ID, raven, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up with no Bird")
	}
}
