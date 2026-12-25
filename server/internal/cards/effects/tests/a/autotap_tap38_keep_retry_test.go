package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap38_keep_retry_test.go — tap38 (#8018). #6834's Keep retry
// asks for a plan that taps no mana creature or utility source, and
// tapaudit10's plain plan was returned with no look at the held cards.
// Sol Ring {1} beside Delighted Halfling, a Forest and Flooded Grove: the
// held-card judge paid with the Halfling's {C}, which leaves the Forest's
// {G} and the Grove's filter for Pongify {U} and the Forest for
// Exploration {G}. The retry put the Grove's {C} back, and Pongify was
// stranded: the Halfling's coloured mana is for legendary spells only.

const tap38HalflingOracle = "f9d3b046-0b95-4103-a630-4b3fb88bb60b"

// tap38Board seats the Halfling, a Forest and Flooded Grove, with Sol Ring
// in hand, in seat 0's main phase.
func tap38Board(t *testing.T) (g *game.Game, me *game.Player, halfling, forest, grove, ring uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	halfling = effectstest.PushCatalogPermanent(g, me.ID, "Delighted Halfling", "Creature — Halfling Citizen", tap38HalflingOracle, false)
	forest = effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	grove = effectstest.PushCatalogPermanent(g, me.ID, "Flooded Grove", "Land", effectstest.B02cFloodedGroveOracle, false)
	ring = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: ring, Name: "Sol Ring", TypeLine: "Artifact", OracleID: effectstest.SolRingOracle,
		ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	return g, me, halfling, forest, grove, ring
}

func tap38Cast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, what string) {
	t.Helper()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// The filed board (seed 3870023 r2): the Halfling pays, and each held
// card is still castable after the Sol Ring.
func TestAutoTapKeepRetryKeepsTheHeldCardsTheHalflingSpares(t *testing.T) {
	for _, second := range []string{"Pongify", "Exploration"} {
		g, me, halfling, forest, grove, ring := tap38Board(t)
		pongify := effectstest.PushHandCardWithManaCost(me, "Pongify", "Instant", "{U}")
		explo := effectstest.PushHandCardWithManaCost(me, "Exploration", "Enchantment", "{G}")
		tap38Cast(t, g, me, ring, "Sol Ring")
		effectstest.ResolveTopOfStack(t, g)
		assertTapped(t, g, halfling, true, "Delighted Halfling")
		assertTapped(t, g, forest, false, "the Forest")
		assertTapped(t, g, grove, false, "Flooded Grove")
		if second == "Pongify" {
			tap38Cast(t, g, me, pongify, "Pongify after Sol Ring")
		} else {
			tap38Cast(t, g, me, explo, "Exploration after Sol Ring")
		}
	}
}

// Guard (#6690): with nothing held at stake the Grove's {C} still pays,
// and the Halfling stays untapped.
func TestAutoTapKeepRetryStillSparesTheHalflingWithNothingHeld(t *testing.T) {
	g, me, halfling, forest, grove, ring := tap38Board(t)
	tap38Cast(t, g, me, ring, "Sol Ring")
	assertTapped(t, g, halfling, false, "Delighted Halfling")
	assertTapped(t, g, forest, false, "the Forest")
	assertTapped(t, g, grove, true, "Flooded Grove")
}

// Guard: a held card the Grove's {C} leaves payable as well (Exploration
// alone, which the Forest pays) keeps the plain plan and the Halfling.
func TestAutoTapKeepRetryStillSparesTheHalflingWhenTheHeldCardStaysPayable(t *testing.T) {
	g, me, halfling, _, grove, ring := tap38Board(t)
	explo := effectstest.PushHandCardWithManaCost(me, "Exploration", "Enchantment", "{G}")
	tap38Cast(t, g, me, ring, "Sol Ring")
	effectstest.ResolveTopOfStack(t, g)
	assertTapped(t, g, halfling, false, "Delighted Halfling")
	assertTapped(t, g, grove, true, "Flooded Grove")
	tap38Cast(t, g, me, explo, "Exploration after Sol Ring")
}
