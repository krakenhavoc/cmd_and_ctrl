package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap41_first_spell_test.go — tap41. The held-card judge priced a
// held card with a "first ... spell you cast each turn" reduction that the
// spell being paid for uses up. Under Artificer Class ("The first artifact
// spell you cast each turn costs {1} less to cast"), paying for an
// artifact read a held {1}{G} artifact at {G}, so a lone Forest kept it
// "payable" and tied with an Island that keeps Opt. The tie went to the
// Forest, and both held cards were stranded: once the first artifact is
// cast, the second costs {1}{G} (CR 601.2f, 601.2i).

const tap41ArtificerClassOracle = "6dccf583-1045-4058-86cc-ebbcc8de080e"

// tap41Board seats Artificer Class, an Island, a Forest and a Mountain in
// seat 0's main phase, with a {3} artifact to cast.
func tap41Board(t *testing.T) (g *game.Game, me *game.Player, island, forest, mountain, relic uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Artificer Class", "Enchantment — Class", tap41ArtificerClassOracle, false)
	island = effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	forest = effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	mountain = effectstest.PushCatalogPermanent(g, me.ID, "Mountain", "Basic Land — Mountain", "", false)
	relic = effectstest.PushHandCardWithManaCost(me, "Test Relic", "Artifact", "{3}")
	return g, me, island, forest, mountain, relic
}

func tap41Cast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, what string) {
	t.Helper()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// The artifact uses up Artificer Class's reduction, so the held {1}{G}
// artifact is out of reach either way, and the Island stays for Opt.
func TestAutoTapHeldCardLosesTheFirstSpellReductionThePaymentUses(t *testing.T) {
	g, me, island, forest, mountain, relic := tap41Board(t)
	effectstest.PushHandCardWithManaCost(me, "Test Green Relic", "Artifact", "{1}{G}")
	opt := effectstest.PushHandCardWithManaCost(me, "Opt", "Instant", "{U}")
	tap41Cast(t, g, me, relic, "the {3} artifact under Artificer Class")
	assertTapped(t, g, island, false, "the Island")
	assertTapped(t, g, forest, true, "the Forest")
	assertTapped(t, g, mountain, true, "the Mountain")
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, opt, "Opt after the artifact")
}

// Guard: the mirror board, where the held card the Forest keeps is the one
// no reduction touches (Giant Growth), keeps the Forest as before.
func TestAutoTapFirstSpellReductionMirrorKeepsTheForest(t *testing.T) {
	g, me, island, forest, _, relic := tap41Board(t)
	effectstest.PushHandCardWithManaCost(me, "Test Blue Relic", "Artifact", "{1}{U}")
	growth := effectstest.PushHandCardWithManaCost(me, "Giant Growth", "Instant", "{G}")
	tap41Cast(t, g, me, relic, "the {3} artifact under Artificer Class")
	assertTapped(t, g, island, true, "the Island")
	assertTapped(t, g, forest, false, "the Forest")
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, growth, "Giant Growth after the artifact")
}

// Guard: a payment for a spell the reduction does not apply to leaves it
// for the held artifact. A {2} instant under Artificer Class keeps the
// Forest, and the held {1}{G} artifact is cast for {G}.
func TestAutoTapFirstSpellReductionStaysForTheHeldCardWhenThePaymentDoesNotUseIt(t *testing.T) {
	g, me, _, forest, _, _ := tap41Board(t)
	shock := effectstest.PushHandCardWithManaCost(me, "Test Insight", "Instant", "{2}")
	green := effectstest.PushHandCardWithManaCost(me, "Test Green Relic", "Artifact", "{1}{G}")
	tap41Cast(t, g, me, shock, "the {2} instant")
	assertTapped(t, g, forest, false, "the Forest")
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, green, "the {1}{G} artifact for {G}")
}
