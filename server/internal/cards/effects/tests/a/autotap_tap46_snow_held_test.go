package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap46_snow_held_test.go — tap46 (#8149). With Snow-Covered
// Island, Snow-Covered Forest, an Island and a Forest, a {2} was paid with
// both snow lands, which strands a held card printing {S}{S} (CR 107.4h:
// only mana from a snow source pays an {S}). Leaving out one snow land
// keeps one snow source, which still pays no {S}{S}, so the held-cards
// climb saw no gain and stopped; its tie-break counted coloured pips only.

const (
	tap46SnowIslandOracle = "5b2460a5-6ae5-4cad-ba94-1a9e98e6e4c0"
	tap46SnowForestOracle = "5f0d3be8-e63e-4ade-ae58-6b0c14f2ce6d"
)

func tap46SnowBoard(t *testing.T) (g *game.Game, me *game.Player, snow []uuid.UUID, relic uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	snow = append(snow,
		effectstest.PushCatalogPermanent(g, me.ID, "Snow-Covered Island", "Basic Snow Land — Island", tap46SnowIslandOracle, false),
		effectstest.PushCatalogPermanent(g, me.ID, "Snow-Covered Forest", "Basic Snow Land — Forest", tap46SnowForestOracle, false))
	effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	relic = effectstest.PushHandCardWithManaCost(me, "Test Relic", "Artifact", "{2}")
	return g, me, snow, relic
}

// The filed board: the Island and the Forest pay the {2}, and the held
// {S}{S} is cast from the two snow lands.
func TestAutoTapKeepsBothSnowLandsForAHeldSnowSnowCard(t *testing.T) {
	g, me, snow, relic := tap46SnowBoard(t)
	held := effectstest.PushHandCardWithManaCost(me, "Test Snow Spell", "Instant", "{S}{S}")
	tap41Cast(t, g, me, relic, "the {2} artifact")
	for i, id := range snow {
		assertTapped(t, g, id, false, []string{"Snow-Covered Island", "Snow-Covered Forest"}[i])
	}
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, held, "the held {S}{S}")
}

// Guard: two held cards of one {S} each, cast one after the other. The
// climb already reached this (one snow land left out keeps both castable
// one at a time, and castable together is a count it ranks).
func TestAutoTapKeepsBothSnowLandsForTwoHeldSnowCards(t *testing.T) {
	g, me, snow, relic := tap46SnowBoard(t)
	a := effectstest.PushHandCardWithManaCost(me, "Test Snow A", "Instant", "{S}")
	b := effectstest.PushHandCardWithManaCost(me, "Test Snow B", "Instant", "{S}")
	tap41Cast(t, g, me, relic, "the {2} artifact")
	for i, id := range snow {
		assertTapped(t, g, id, false, []string{"Snow-Covered Island", "Snow-Covered Forest"}[i])
	}
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, a, "the first held {S}")
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, b, "the second held {S}")
}

// Guard: a lone held {S} still leaves one snow land, as before.
func TestAutoTapKeepsOneSnowLandForALoneHeldSnowCard(t *testing.T) {
	g, me, snow, relic := tap46SnowBoard(t)
	held := effectstest.PushHandCardWithManaCost(me, "Test Snow Spell", "Instant", "{S}")
	tap41Cast(t, g, me, relic, "the {2} artifact")
	untapped := 0
	for _, id := range snow {
		if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && !c.Tapped {
			untapped++
		}
	}
	if untapped == 0 {
		t.Fatalf("no snow land left untapped for the held {S}")
	}
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, held, "the held {S}")
}
