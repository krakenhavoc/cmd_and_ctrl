package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// draw_order_cards_test.go plays the answers to a draw's replacement
// prompts: an empty library behind the answer, and a draw that changes
// hands part-way through the order.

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

// The ruling on several Notion Thieves: the drawing player picks one, "then
// the player whose Notion Thief's effect was chosen repeats this process
// among the remaining Notion Thief effects".
func TestThePlayerWhoTakesADrawChoosesTheNextReplacement(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	a, b, drawer, d := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	thiefA, thiefB, thiefD := doThief(g, a), doThief(g, b), doThief(g, d)
	hands := func() [4]int {
		return [4]int{a.Hand.Size(), b.Hand.Size(), drawer.Hand.Size(), d.Hand.Size()}
	}
	before := hands()

	effectstest.DrawN(g, drawer, 1)
	effectstest.AnswerOrderBySource(t, g, thiefA, thiefB, thiefD)

	next := effectstest.B06ReplacementOrderFor(g, a.ID)
	if next == nil || len(next.ReplacementEffectIDs) != 2 {
		t.Fatalf("the first Thief's controller was not asked which Thief applies next: %+v", g.PendingChoices)
	}
	// They choose the fourth seat's Thief; that player then has only the
	// second seat's left, which takes the draw.
	effectstest.AnswerOrderBySource(t, g, thiefD, thiefB)
	want := before
	want[1]++
	if got := hands(); got != want || len(g.PendingChoices) != 0 {
		t.Errorf("hands = %v, want %v (the second seat draws); prompts %d", got, want, len(g.PendingChoices))
	}
}
