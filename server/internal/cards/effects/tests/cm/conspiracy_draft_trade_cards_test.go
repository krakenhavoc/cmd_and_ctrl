package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const cdDealBrokerOracle = "1269f7dc-a5d6-48e9-8887-b581ce38c204"

func TestDealBrokerIsFull(t *testing.T) {
	spec, ok := effects.Lookup(cdDealBrokerOracle)
	if !ok || spec.Name != "Deal Broker" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v %v", spec.Name, ok)
	}
}

// "{T}: Draw a card, then discard a card."
func TestDealBrokerLoots(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	broker := effectstest.B12Push(g, me.ID, "Deal Broker", "Artifact Creature — Construct", cdDealBrokerOracle, 2, 3)
	hand, grave := me.Hand.Size(), me.Graveyard.Size()
	if err := effectstest.RavB2Activate(t, g, me.ID, broker, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrDiscard(t, g, me)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand || me.Graveyard.Size() != grave+1 {
		t.Fatalf("hand %d→%d, graveyard %d→%d; want the same hand and one more in the graveyard", hand, me.Hand.Size(), grave, me.Graveyard.Size())
	}
	if !effectstest.IsTapped(g, broker) {
		t.Error("the Broker did not tap")
	}
}
