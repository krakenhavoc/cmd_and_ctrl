package testso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// titaniaNaturesForceOracle is Titania, Nature's Force.
const titaniaNaturesForceOracle = "46c3a69a-4984-40b0-905f-4b0762c7ad72"

// #10147: an optional trigger's "you may mill" says how many cards a yes
// mills (PendingChoice.AcceptMills, #7175), as a "you may mill" confirm
// does. In seed 16801006 dsc-death-toll said yes to Titania's mill at
// libraries of 18, 15 and 8 and decked at 55 life, because the prompt
// carried no count for the library floor to read.
func TestTitaniasOptionalMillCarriesItsCountOnThePrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.E7Main(t, g)
	effectstest.B12Push(g, me.ID, "Titania, Nature's Force", "Legendary Creature — Elemental", titaniaNaturesForceOracle, 6, 6)
	elemental := effectstest.B12Creature(g, me.ID, "Elemental", "Token Creature — Elemental", 5, 3)

	effectstest.DestroyNow(t, g, elemental)
	effectstest.PassPriorityAroundTable(t, g)

	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerPrompt)
	if ask == nil {
		t.Fatal("no 'mill three cards?' prompt after an Elemental died")
	}
	if ask.AcceptMills != 3 {
		t.Errorf("AcceptMills = %d, want 3", ask.AcceptMills)
	}
	var wire *protocol.PendingChoiceView
	for _, c := range protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices {
		if c.ID == ask.ID.String() {
			wire = &c
		}
	}
	if wire == nil || wire.AcceptMills != 3 {
		t.Errorf("the view's prompt = %+v, want accept_mills 3", wire)
	}
}
