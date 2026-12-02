package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const drekavacOracle = "f7971f22-2689-4c6f-9fea-1afc4f5afed3"

func TestDrekavacStaysIfYouDiscardANoncreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	bear := effectstest.HandCardForTest(me, "Bear", "Creature — Bear", "")
	bolt := effectstest.HandCardForTest(me, "Bolt", "Instant", "")
	d := effectstest.DftABCast(t, g, me, game.Card{Name: "Drekavac", TypeLine: "Creature — Beast", OracleID: drekavacOracle, Power: 3, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, bolt)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(d) {
		t.Error("Drekavac was sacrificed although a noncreature card was discarded")
	}
	if me.Hand.Contains(bolt) || !me.Hand.Contains(bear) {
		t.Error("the wrong card was discarded")
	}
}

func TestDrekavacIsSacrificedWithOnlyCreatureCardsInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	bear := effectstest.HandCardForTest(me, "Bear", "Creature — Bear", "")
	d := effectstest.DftABCast(t, g, me, game.Card{Name: "Drekavac", TypeLine: "Creature — Beast", OracleID: drekavacOracle, Power: 3, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(d) {
		t.Error("Drekavac stayed with no noncreature card to discard")
	}
	if !me.Hand.Contains(bear) {
		t.Error("a creature card was discarded")
	}
}

func TestDrekavacIsSacrificedWhenTheDiscardIsDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	bolt := effectstest.HandCardForTest(me, "Bolt", "Instant", "")
	d := effectstest.DftABCast(t, g, me, game.Card{Name: "Drekavac", TypeLine: "Creature — Beast", OracleID: drekavacOracle, Power: 3, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(d) {
		t.Error("Drekavac stayed although nothing was discarded")
	}
	if !me.Hand.Contains(bolt) {
		t.Error("the Bolt was discarded")
	}
}
