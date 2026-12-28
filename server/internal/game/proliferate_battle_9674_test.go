package game

import (
	"testing"

	"github.com/google/uuid"
)

// proliferate_battle_9674_test.go is #9674: the proliferate suggestion
// leaves out a Siege its proliferating player controls, because its
// defense counters are the ones that player has to attack through, and
// names another player's Siege. A Control Point, which opponents attack,
// keeps its defense as wanted.

func suggestedCard(g *Game, chooser, id uuid.UUID) bool {
	var cards []uuid.UUID
	g.WithWriteLock(func() { cards, _ = g.ProliferateSuggestionForEffect(chooser) })
	for _, c := range cards {
		if c == id {
			return true
		}
	}
	return false
}

func TestProliferateSuggestionSkipsYourOwnSiege(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	mine := enterBattleForTest(t, g, me.ID, "My Siege", 4)
	theirs := enterBattleForTest(t, g, them.ID, "Their Siege", 4)
	if suggestedCard(g, me.ID, mine) {
		t.Error("the suggestion names my own Siege: another defense counter is one more I must attack through")
	}
	if !suggestedCard(g, me.ID, theirs) {
		t.Error("the suggestion leaves out an opponent's Siege, whose defense counters hurt only them")
	}
}

func TestProliferateSuggestionKeepsYourControlPoint(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	mine := enterControlPointForTest(t, g, me, 3)
	theirs := enterControlPointForTest(t, g, them, 3)
	if !suggestedCard(g, me.ID, mine) {
		t.Error("the suggestion leaves out my Control Point, which my opponents attack")
	}
	if suggestedCard(g, me.ID, theirs) {
		t.Error("the suggestion names an opponent's Control Point, which I attack")
	}
}
