package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const graveyardDigOracle = "12e1237d-acb0-4d2e-9696-82e3e847e31f"

func TestGraveyardDigRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(graveyardDigOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registration: %+v", spec)
	}
}

func graveyardDigCreature(me *game.Player, name, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Zombie", ManaCost: cost,
		Colors: colors, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	return id
}

func graveyardDigInHand(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.HandCardOf(g, me, "Graveyard Dig", "Sorcery", "{1}{B/G}", graveyardDigOracle)
}

func graveyardDigTargets(ids ...uuid.UUID) []game.TargetRef {
	var out []game.TargetRef
	for _, id := range ids {
		out = append(out, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	return out
}

func inHand(me *game.Player, id uuid.UUID) bool {
	for _, c := range me.Hand.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

func TestGraveyardDigHardCastReturnsBlackAndGreenCreaturesOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	black := graveyardDigCreature(me, "Dig Black", "{B}", "B")
	green := graveyardDigCreature(me, "Dig Green", "{G}", "G")
	white := graveyardDigCreature(me, "Dig White", "{W}", "W")
	dig := graveyardDigInHand(g, me)

	if err := g.CastSpell(me.ID, dig, game.CastSpellParams{Strict: true, Targets: graveyardDigTargets(white)}); err == nil {
		t.Fatal("hard-cast Graveyard Dig targeted a white creature card")
	}
	effectstest.FloatForTest(g, me, "BG")
	if err := g.CastSpell(me.ID, dig, game.CastSpellParams{Strict: true, Targets: graveyardDigTargets(black, green)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !inHand(me, black) || !inHand(me, green) {
		t.Error("the black and green creature cards did not return")
	}
	if inHand(me, white) {
		t.Error("the white creature card returned")
	}
}

func TestGraveyardDigAlternativeCostIgnoresTheBracketedColors(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	white := graveyardDigCreature(me, "Dig White", "{W}", "W")
	red := graveyardDigCreature(me, "Dig Red", "{R}", "R")
	dig := graveyardDigInHand(g, me)

	effectstest.FloatForTest(g, me, "BG")
	if err := g.CastSpell(me.ID, dig, game.CastSpellParams{Strict: true, AlternativeCost: "graveyard_dig_unbracketed", Targets: graveyardDigTargets(white)}); err == nil {
		t.Fatal("cast for the alternative cost with only {B}{G} floating")
	}
	effectstest.FloatForTest(g, me, "CCBG")
	if err := g.CastSpell(me.ID, dig, game.CastSpellParams{Strict: true, AlternativeCost: "graveyard_dig_unbracketed", Targets: graveyardDigTargets(white, red)}); err != nil {
		t.Fatalf("cast for {2}{B/G}{B/G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !inHand(me, white) || !inHand(me, red) {
		t.Error("the unbracketed cast did not return both creature cards")
	}
}

func TestGraveyardDigWithNoTargetsResolves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	dig := graveyardDigInHand(g, me)
	effectstest.FloatForTest(g, me, "BG")
	if err := g.CastSpell(me.ID, dig, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a cast with no targets (\"up to two\"): %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}
