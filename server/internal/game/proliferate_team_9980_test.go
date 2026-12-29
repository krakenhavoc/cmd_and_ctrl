package game

import (
	"testing"

	"github.com/google/uuid"
)

// proliferate_team_9980_test.go is #9980: at a team table the proliferate
// suggestion reads a teammate as the chooser's side (CR 102.3), so it
// never pre-selects a teammate's -1/-1 or poison counters and does take
// their +1/+1 counters. An opponent is read as before.

func suggestedPlayer(g *Game, chooser, id uuid.UUID) bool {
	var players []uuid.UUID
	g.WithWriteLock(func() { _, players = g.ProliferateSuggestionForEffect(chooser) })
	for _, p := range players {
		if p == id {
			return true
		}
	}
	return false
}

func counteredBear(g *Game, controller uuid.UUID, kind string) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(Card{
		InstanceID: id, Name: "Bear " + kind, TypeLine: "Creature — Bear",
		Owner: controller, Controller: controller, Counters: map[string]int{kind: 1},
	})
	return id
}

// checkTeamProliferate puts a +1/+1 and a -1/-1 creature and poison under
// both `mate` and `foe`, and checks what `me`'s suggestion takes.
func checkTeamProliferate(t *testing.T, g *Game, me, mate, foe *Player) {
	t.Helper()
	if !g.AreTeammates(me.ID, mate.ID) || g.AreTeammates(me.ID, foe.ID) {
		t.Fatalf("seats %s, %s, %s are not a teammate and an opponent", me.Name, mate.Name, foe.Name)
	}
	matePlus, mateMinus := counteredBear(g, mate.ID, CounterPlusOne), counteredBear(g, mate.ID, CounterMinusOne)
	foePlus, foeMinus := counteredBear(g, foe.ID, CounterPlusOne), counteredBear(g, foe.ID, CounterMinusOne)
	mate.Counters = map[string]int{CounterPoison: 3}
	foe.Counters = map[string]int{CounterPoison: 3}
	if !suggestedCard(g, me.ID, matePlus) {
		t.Error("the suggestion leaves out a teammate's +1/+1 counter")
	}
	if suggestedCard(g, me.ID, mateMinus) {
		t.Error("the suggestion pre-selects a teammate's -1/-1 counter")
	}
	if suggestedPlayer(g, me.ID, mate.ID) {
		t.Error("the suggestion pre-selects a teammate's poison counters")
	}
	if suggestedCard(g, me.ID, foePlus) {
		t.Error("the suggestion pre-selects an opponent's +1/+1 counter")
	}
	if !suggestedCard(g, me.ID, foeMinus) || !suggestedPlayer(g, me.ID, foe.ID) {
		t.Error("the suggestion leaves out an opponent's -1/-1 or poison counters")
	}
}

func TestProliferateSuggestionKeepsATwoHeadedGiantTeammatesSide(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	checkTeamProliferate(t, g, g.Seats[0], g.Seats[1], g.Seats[2])
}

func TestProliferateSuggestionKeepsAnEmperorTeammatesSide(t *testing.T) {
	g := newEmperorGame(t)
	// A general and their emperor; the opposing general beside them.
	checkTeamProliferate(t, g, g.Seats[0], g.Seats[1], g.Seats[5])
}

// A four-seat table has no teammates: every other seat is read as an
// opponent, as before.
func TestProliferateSuggestionAtAFreeForAllTableReadsEveryOtherSeatAsAnOpponent(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, other := g.Seats[0], g.Seats[1]
	plus := counteredBear(g, other.ID, CounterPlusOne)
	minus := counteredBear(g, other.ID, CounterMinusOne)
	other.Counters = map[string]int{CounterPoison: 1}
	if suggestedCard(g, me.ID, plus) || !suggestedCard(g, me.ID, minus) || !suggestedPlayer(g, me.ID, other.ID) {
		t.Error("at a free-for-all table another seat's counters are not read as an opponent's")
	}
}
