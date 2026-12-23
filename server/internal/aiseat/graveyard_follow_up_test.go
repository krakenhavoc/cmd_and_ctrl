package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_follow_up_test.go — #7643, whole-engine: the real catalog
// cards, the real enumerator and the real heuristic. Config.ExilePutsByBoard
// reads the words of a card's ability row, which the heuristic cannot look
// up in the catalog; the test fails if the wording drifts.

const botFanaticOracle = "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee"

// followUpCard makes a public card of me's.
func followUpCard(g *game.Game, me *game.Player, name, typeLine, cost string, p, tough int, oracle string) game.Card {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost,
		Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID, OracleID: oracle}
	c.AddKnowersAll(seatIDs(g))
	return c
}

// Winter exiles Metamorphosis Fanatic and leaves the 7/7 in the graveyard,
// so the Fanatic's own trigger can return it.
func TestHeuristicWinterLeavesTheFanaticItsReturn(t *testing.T) {
	g := newSettledTable(t, 7643)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	wurm := followUpCard(g, me, "Test Wurm", "Creature — Wurm", "{5}{G}{G}", 7, 7, "")
	yard := []game.Card{
		followUpCard(g, me, "Forest", "Basic Land — Forest", "", 0, 0, ""),
		followUpCard(g, me, "Test Sorcery", "Sorcery", "{1}{B}", 0, 0, ""),
		followUpCard(g, me, "Test Instant", "Instant", "{B}", 0, 0, ""),
		followUpCard(g, me, "Metamorphosis Fanatic", "Creature — Human Cleric", "{4}{B}{B}", 4, 4, botFanaticOracle),
		wurm,
	}
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(followUpCard(g, me, "Winter, Cynical Opportunist", "Legendary Creature — Human Warlock", "{2}{B}{G}", 2, 5, botWinterOracle))
		for _, c := range yard {
			me.Graveyard.PushTop(c)
		}
	})
	advanceToStep(t, g, game.StepEnd)
	pol := heuristic.New()
	playHeliodUntil(t, g, me, pol, func() bool { return g.Turn.Step != game.StepEnd })
	took := driveChoices(t, g, pol, me.ID, 6)
	playHeliodUntil(t, g, me, pol, func() bool { return g.Turn.Step != game.StepEnd })
	in := map[string]bool{}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			in[c.Name] = true
		}
	})
	if !in["Metamorphosis Fanatic"] || !in[wurm.Name] {
		t.Fatalf("took %v: want both the Fanatic and the Wurm on the battlefield", took)
	}
}
