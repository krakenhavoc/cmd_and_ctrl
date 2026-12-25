package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap46_keep_blind_test.go — tap46. With Plateau, an Island,
// Volcanic Island and Mind Stone, a {1}{R} instant was paid with Plateau
// and the Island, which leaves Volcanic Island and Mind Stone: a held
// {1}{U} is payable and a held {1}{W} is not. Volcanic Island and Mind
// Stone pay the same {1}{R} and leave Plateau and the Island, from which
// each held card is payable. The planner leaves the utility rock for last
// (#6690), and that plan is two swaps away, so the held-cards climb never
// reached it; with a Wastes in Mind Stone's place it was the first plan.

const (
	tap46PlateauOracle  = "c7a15ca4-085f-4d92-8387-c3711c04c8fa"
	tap46VolcanicOracle = "c718911c-c955-4eb9-9e16-be4bd49a4e4e"
)

type tap46StoneBoard struct {
	plateau, island, volcanic, stone, bolt uuid.UUID
}

func tap46NewStoneBoard(t *testing.T) (*game.Game, *game.Player, tap46StoneBoard) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var b tap46StoneBoard
	b.plateau = effectstest.PushCatalogPermanent(g, me.ID, "Plateau", "Land — Mountain Plains", tap46PlateauOracle, false)
	b.island = effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	b.volcanic = effectstest.PushCatalogPermanent(g, me.ID, "Volcanic Island", "Land — Island Mountain", tap46VolcanicOracle, false)
	b.stone = effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", effectstest.MindStoneOracle, false)
	b.bolt = effectstest.PushHandCardWithManaCost(me, "Test Red Instant", "Instant", "{1}{R}")
	return g, me, b
}

// The filed board: Volcanic Island and Mind Stone pay, and each held card
// stays castable.
func TestAutoTapTapsMindStoneWhenThatKeepsBothHeldCardsPayable(t *testing.T) {
	for _, castWhite := range []bool{true, false} {
		g, me, b := tap46NewStoneBoard(t)
		white := effectstest.PushHandCardWithManaCost(me, "Test White Instant", "Instant", "{1}{W}")
		blue := effectstest.PushHandCardWithManaCost(me, "Test Blue Instant", "Instant", "{1}{U}")
		tap41Cast(t, g, me, b.bolt, "the {1}{R} instant")
		assertTapped(t, g, b.volcanic, true, "Volcanic Island")
		assertTapped(t, g, b.stone, true, "Mind Stone")
		assertTapped(t, g, b.plateau, false, "Plateau")
		assertTapped(t, g, b.island, false, "the Island")
		effectstest.ResolveTopOfStack(t, g)
		if castWhite {
			tap41Cast(t, g, me, white, "the held {1}{W}")
		} else {
			tap41Cast(t, g, me, blue, "the held {1}{U}")
		}
	}
}

// Guard (#6690): with only the {1}{W} held, two lands pay and Mind Stone
// stays untapped.
func TestAutoTapStillSparesMindStoneWhenTheLandsKeepTheHeldCard(t *testing.T) {
	g, me, b := tap46NewStoneBoard(t)
	white := effectstest.PushHandCardWithManaCost(me, "Test White Instant", "Instant", "{1}{W}")
	tap41Cast(t, g, me, b.bolt, "the {1}{R} instant")
	assertTapped(t, g, b.stone, false, "Mind Stone")
	effectstest.ResolveTopOfStack(t, g)
	tap41Cast(t, g, me, white, "the held {1}{W}")
}
