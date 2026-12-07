package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g062_cards_test.go — S82 GAP8 batch g062 (#6479), seam S8-34.

const (
	g062UndercityPlunder = "6c41f596-dde3-43d3-aca9-2ad0543d60cc"
)

func TestG062CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g062UndercityPlunder: "Undercity Plunder",
	})
}

// --- Undercity Plunder -----------------------------------------------------

func g062CastPlunder(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	spell := g06xHand(me, game.Card{Name: "Undercity Plunder", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: g062UndercityPlunder})
	g06xCast(t, g, me, spell, "{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	effectstest.AnswerDiscard(t, g, opp.ID, opp.Hand.Cards[0].InstanceID)
}

// They decline the additional discard: I get a prismatic duplicate of a
// card of their library.
func TestG062UndercityPlunderDeclinedConjures(t *testing.T) {
	g, me, opp := g06xTable(t)
	g062CastPlunder(t, g, me, opp)
	hand := opp.Hand.Size()
	effectstest.AnswerDiscard(t, g, opp.ID)
	g06xSettle(t, g)
	if opp.Hand.Size() != hand {
		t.Errorf("the opponent discarded on a declined second discard")
	}
	g06xOnePrismatic(t, me.Hand, "Opt")
}

// They discard the additional card: nothing is conjured.
func TestG062UndercityPlunderSecondDiscardStopsTheConjure(t *testing.T) {
	g, me, opp := g06xTable(t)
	g062CastPlunder(t, g, me, opp)
	effectstest.AnswerDiscard(t, g, opp.ID, opp.Hand.Cards[0].InstanceID)
	g06xSettle(t, g)
	if n := len(g06xConjured(me.Hand, "Opt")); n != 0 {
		t.Errorf("%d duplicates after a second discard, want 0", n)
	}
}
