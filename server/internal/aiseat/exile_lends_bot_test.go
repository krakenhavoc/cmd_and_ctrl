package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7588, whole-engine: the real Hazel's Brewmaster, Kopala and Walking
// Ballista through the real enumerator, view and policy for one turn. The
// bot casts the Brewmaster, whose enters trigger exiles up to one card and
// lends its activated abilities to every Food. The bot takes the Ballista
// from an opponent's graveyard, not its own Kopala (static abilities only)
// nor the opponent's Kopala.
func TestHeuristicExilesTheCardThatLendsItsFoodsAbilities(t *testing.T) {
	g := newSettledTable(t, 7588)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	everyone := map[uuid.UUID]bool{}
	for _, s := range g.Seats {
		everyone[s.ID] = true
	}
	kopala := func(owner uuid.UUID) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: "Kopala, Warden of Waves", OracleID: "0237cccc-3161-4d91-8e69-e3d315dcb246",
			TypeLine: "Legendary Creature — Merfolk Wizard", ManaCost: "{1}{U}{U}", Power: 2, Toughness: 2,
			Owner: owner, Controller: owner, KnownBy: everyone}
	}
	ballista := game.Card{InstanceID: uuid.New(), Name: "Walking Ballista", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40",
		TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}", Owner: opp.ID, Controller: opp.ID, KnownBy: everyone}
	brewmaster := game.Card{InstanceID: uuid.New(), Name: "Hazel's Brewmaster", OracleID: "e8180024-1979-4677-9a0d-e08d4b7c825a",
		TypeLine: "Creature — Squirrel Warlock", ManaCost: "{3}{B}", Colors: []string{"B"}, Power: 3, Toughness: 4,
		Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		for range 4 {
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp",
				Owner: me.ID, Controller: me.ID, KnownBy: everyone})
		}
		me.Hand.Cards = []game.Card{brewmaster}
		me.Graveyard.Cards = []game.Card{kopala(me.ID)}
		opp.Graveyard.Cards = []game.Card{kopala(opp.ID), ballista}
	})
	g.BumpLayerVersionForTest()
	bot := heuristic.New()
	playHeliodTurn(t, g, me, bot) // to the trigger's target prompt
	driveChoices(t, g, bot, me.ID, 5)
	playHeliodTurn(t, g, me, bot)
	var exiled []string
	for _, c := range g.Exile.Cards {
		exiled = append(exiled, c.Name)
	}
	if len(exiled) != 1 || exiled[0] != "Walking Ballista" {
		t.Fatalf("exiled %v, want the opponent's Walking Ballista", exiled)
	}
}
