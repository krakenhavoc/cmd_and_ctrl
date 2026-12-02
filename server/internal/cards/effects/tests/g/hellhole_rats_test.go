package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hellholeRatsOracle = "7491e0bf-8335-44e4-8e05-b9a737a0f2e7"

func TestHellholeRatsDiscardsAndDealsDamageEqualToManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	opp.Hand.Cards = nil
	big := effectstest.HandCardOf(g, opp, "Big Spell", "Sorcery", "{3}{R}", "")
	effectstest.HandCardOf(g, opp, "Cheap Spell", "Instant", "{U}", "")
	life := opp.Life
	effectstest.DftABCast(t, g, me, game.Card{Name: "Hellhole Rats", TypeLine: "Creature — Rat", ManaCost: "{2}{B}{R}",
		OracleID: hellholeRatsOracle, Power: 2, Toughness: 2})
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(big) {
		t.Fatal("the chosen card was not discarded")
	}
	if opp.Life != life-4 {
		t.Errorf("life %d, want %d: damage equal to the discarded card's mana value", opp.Life, life-4)
	}
}

func TestHellholeRatsDiscardingALandDealsNoDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	opp.Hand.Cards = nil
	land := effectstest.HandCardOf(g, opp, "Forest", "Basic Land — Forest", "", "")
	life := opp.Life
	effectstest.DftABCast(t, g, me, game.Card{Name: "Hellhole Rats", TypeLine: "Creature — Rat", ManaCost: "{2}{B}{R}",
		OracleID: hellholeRatsOracle, Power: 2, Toughness: 2})
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("life %d, want %d", opp.Life, life)
	}
}

func TestHellholeRatsHasHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	rats := effectstest.B12Push(g, g.Seats[0].ID, "Hellhole Rats", "Creature — Rat", hellholeRatsOracle, 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, rats, "haste") {
		t.Error("no haste")
	}
}
