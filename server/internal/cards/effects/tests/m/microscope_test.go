package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const microscopeOracle = "8dde3f91-ebc8-4de6-9261-88010e1a7c73"

func TestMicroscopeIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(microscopeOracle)
	if !ok || spec.Name != "Microscope" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func microscopeGraveyardCard(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID, Colors: []string{"U"}})
	return id
}

func microscopeLook(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) error {
	t.Helper()
	scope := effectstest.B12Push(g, me.ID, "Microscope", "Artifact", microscopeOracle, 0, 0)
	return g.ActivateCatalogAbility(me.ID, scope, 1, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}},
	})
}

func microscopeIsGerm(g *game.Game, id uuid.UUID) (creature, black, germ bool, power, toughness int) {
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return
	}
	creature = c.IsCreature()
	germ = c.HasSubtype("Germ")
	for _, col := range c.EffectiveColors() {
		if col == "B" {
			black = true
		}
	}
	power, toughness = c.CurrentPower(), c.CurrentToughness()
	return
}

// An artifact card in a graveyard becomes a 0/0 black Germ creature in
// addition to what it was, until end of turn.
func TestMicroscopeMakesAGraveyardCardAGermUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	relic := microscopeGraveyardCard(opp, "Old Relic", "Artifact")
	if err := microscopeLook(t, g, me, relic); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	creature, black, germ, p, tough := microscopeIsGerm(g, relic)
	if !creature || !black || !germ || p != 0 || tough != 0 {
		t.Fatalf("the card is creature=%v black=%v Germ=%v %d/%d, want a 0/0 black Germ creature", creature, black, germ, p, tough)
	}
	if c, _ := g.LookupCardForEffect(relic); !c.IsArtifact() {
		t.Error("it lost its other types")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if creature, _, _, _, _ := microscopeIsGerm(g, relic); creature {
		t.Error("it is still a creature after the turn ended")
	}
}

// Leaving the graveyard ends it: back in a graveyard it is a new object.
func TestMicroscopeEndsWhenTheCardLeavesTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	relic := microscopeGraveyardCard(me, "Old Relic", "Artifact")
	if err := microscopeLook(t, g, me, relic); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}, relic); err != nil {
		t.Fatalf("exile: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, relic); err != nil {
		t.Fatalf("back to the graveyard: %v", err)
	}
	if creature, _, _, _, _ := microscopeIsGerm(g, relic); creature {
		t.Error("the card is still a creature after it left the graveyard and came back")
	}
}

// Only a permanent card can be targeted.
func TestMicroscopeTargetsOnlyPermanentCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bolt := microscopeGraveyardCard(me, "Old Bolt", "Instant")
	if err := microscopeLook(t, g, me, bolt); err == nil {
		t.Error("an instant card was targeted")
	}
}
