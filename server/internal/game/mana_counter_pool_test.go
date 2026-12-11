package game

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// mana_counter_pool_test.go — S82 GAP12 (#6479): The Snapstone Wielder's
// start-of-game rule through the real deal: a commander whose deck has no
// land card starts with four cards, and from then on its owner's upkeep
// gives a mana counter, which fills the pool that turn.

const gap12Wielder = "test-gap12-wielder"

func gap12Game(t *testing.T, withLand bool) *Game {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		gap12Wielder: {Pregame: &ConspiracyPregame{CommanderNoLandCards: true, StartingHandSize: 4, ManaCounterUpkeep: true}},
	})
	g := NewGame()
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			deck[0].OracleID = gap12Wielder
			if withLand {
				deck[1].TypeLine = "Basic Land — Forest"
			}
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func TestManaCounterPoolThroughTheDeal(t *testing.T) {
	g := gap12Game(t, false)
	me, opp := g.Seats[0], g.Seats[1]
	if me.Hand.Size() != 4 || opp.Hand.Size() != OpeningHandSize {
		t.Fatalf("opening hands %d and %d, want 4 and %d", me.Hand.Size(), opp.Hand.Size(), OpeningHandSize)
	}
	keepAllFromStart(t, g)
	advanceToStepOfSeat(t, g, me.Seat, StepUpkeep)
	settleStack(t, g)
	if got := me.Counters[manaCounterKind]; got != 1 {
		t.Fatalf("after the first upkeep: %d mana counters, want 1", got)
	}
	advanceToStepOfSeat(t, g, me.Seat, StepPrecombatMain)
	g.ReadSnapshot(func() {
		if left := g.manaCounterPoolLeftLocked(me); left != 1 {
			t.Errorf("pool %d on the turn of the first counter, want 1", left)
		}
		if left := g.manaCounterPoolLeftLocked(opp); left != 0 {
			t.Errorf("the opponent has a pool of %d", left)
		}
	})
	advanceToStepOfSeat(t, g, opp.Seat, StepUpkeep)
	settleStack(t, g)
	advanceToStepOfSeat(t, g, me.Seat, StepUpkeep)
	settleStack(t, g)
	if got, theirs := me.Counters[manaCounterKind], opp.Counters[manaCounterKind]; got != 2 || theirs != 0 {
		t.Errorf("after two of my upkeeps and one of theirs: %d and %d mana counters, want 2 and 0", got, theirs)
	}
}

// A land card in the deck: seven cards, no pool, no upkeep trigger.
func TestManaCounterPoolNeedsALandlessDeck(t *testing.T) {
	g := gap12Game(t, true)
	me := g.Seats[0]
	if me.Hand.Size() != OpeningHandSize {
		t.Errorf("opening hand %d with a land in the deck, want %d", me.Hand.Size(), OpeningHandSize)
	}
	g.ReadSnapshot(func() {
		if _, ok := g.manaCounterPoolSourceLocked(me); ok {
			t.Error("a deck with a land card got the pool")
		}
	})
	if len(g.DelayedTriggers) != 0 {
		t.Errorf("%d delayed triggers queued, want none", len(g.DelayedTriggers))
	}
}
