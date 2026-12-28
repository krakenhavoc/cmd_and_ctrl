package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// draw_order_cards_test.go plays the answers to a draw's replacement
// prompts with an empty library behind the answer.

const (
	doAbundance    = "eccc9a54-2b56-4a02-9926-258d5b2e25fb"
	doThiefTypes   = "Creature — Human Rogue"
	doThiefLabel   = "Notion Thief"
	doReflectLabel = "Thought Reflection"
)

func doThief(g *game.Game, p *game.Player) uuid.UUID {
	return effectstest.BfCardWithOracle(g, p, doThiefLabel, doThiefTypes, effectstest.B10NotionThiefOracle)
}

// "No" to Abundance with an empty library is a draw from it: the answer is
// taken, and the player loses at once (CR 704.5b).
func TestDecliningAbundanceOnAnEmptyLibraryLosesTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.BfCardWithOracle(g, me, "Abundance", "Enchantment", doAbundance)
	trimLibrary(t, me, 0)
	effectstest.DrawN(g, me, 1)
	effectstest.AnswerOptional(t, g, me, false)
	if !me.Eliminated {
		t.Error("the player drew from an empty library and is still in the game")
	}
}

// The ordering prompt is the same answer: the doubled draw Notion Thief
// takes empties its controller's library, and the order is accepted.
func TestOrderingADrawThatEmptiesALibraryLosesTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	thief, drawer := g.Seats[0], g.Seats[1]
	doThief(g, thief)
	effectstest.BfCardWithOracle(g, drawer, doReflectLabel, "Enchantment", effectstest.ThoughtReflectionOracle)
	trimLibrary(t, thief, 1)
	effectstest.DrawN(g, drawer, 1)
	effectstest.OrderFirst(t, g, drawer, doReflectLabel)
	if !thief.Eliminated {
		t.Error("Notion Thief's controller drew twice from a one-card library and is still in the game")
	}
	if drawer.Eliminated {
		t.Error("the player whose draw was taken lost")
	}
}
