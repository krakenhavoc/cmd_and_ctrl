package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7530: Wheel of Potential's "exile your hand and draw N cards?" says a
// yes exiles the hand and how many cards it draws, so a bot can weigh
// the hand against the draw. The answer itself is unchanged.
func TestWheelOfPotentialPromptSaysItExilesTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	s82g59FillLibrary(me, 10)
	s82g59Card(me.Hand, me, "My Spell", "Sorcery", "")
	effectstest.CastCatalogSpell(t, g, "Wheel of Potential", "Sorcery", s82g59Wheel, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 3)
	var ask *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c.Chooser == me.ID && c.Kind == game.PendingChoiceConfirm {
			ask = c
		}
	}
	if ask == nil {
		t.Fatalf("no exile-your-hand question for the caster: %+v", g.PendingChoices)
	}
	if !ask.AcceptExilesHand || ask.AcceptDraws != 3 {
		t.Errorf("AcceptExilesHand %v, AcceptDraws %d; want true and 3", ask.AcceptExilesHand, ask.AcceptDraws)
	}
	v := protocol.ViewOfGameFor(g, me.ID.String())
	found := false
	for _, c := range v.PendingChoices {
		if c.ID == ask.ID.String() {
			found = true
			if !c.AcceptExilesHand || c.AcceptDraws != 3 {
				t.Errorf("the wire says accept_exiles_hand %v, accept_draws %d; want true and 3", c.AcceptExilesHand, c.AcceptDraws)
			}
		}
	}
	if !found {
		t.Errorf("the caster's view has no question %s", ask.ID)
	}
}
