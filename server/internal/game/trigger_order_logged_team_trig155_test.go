package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_order_logged_team_trig155_test.go — #10041: at a Two-Headed
// Giant table a team orders its players' triggers together (CR 805.7),
// so a batch the game orders itself can hold both teammates' triggers.
// Its triggers_ordered line names both players, not only the one asked.

func TestATeamBatchTheGameOrdersNamesBothTeammates(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a := g.Turn.ActiveSeat
	me, mate := g.Seats[a], g.Seats[a+1]
	queueProwessForTest(g, me)
	queueProwessForTest(g, mate)
	if !drainForTest(g) {
		t.Fatal("held behind a prompt")
	}
	evs := triggersOrderedEvents(g)
	if len(evs) != 1 {
		t.Fatalf("%d triggers_ordered events, want 1", len(evs))
	}
	if evs[0].Actor != me.ID || evs[0].Target != mate.ID || evs[0].Amount != 2 {
		t.Errorf("event actor %v target %v amount %d, want actor %v, target the teammate %v, amount 2", evs[0].Actor, evs[0].Target, evs[0].Amount, me.ID, mate.ID)
	}
}

// One teammate's batch names only that player.
func TestOneTeammatesBatchNamesOnlyThatPlayer(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[g.Turn.ActiveSeat+1]
	queueProwessForTest(g, mate)
	queueProwessForTest(g, mate)
	if !drainForTest(g) {
		t.Fatal("held behind a prompt")
	}
	evs := triggersOrderedEvents(g)
	if len(evs) != 1 || evs[0].Actor != mate.ID || evs[0].Target != uuid.Nil {
		t.Fatalf("events %+v, want one of the teammate's with no second player", evs)
	}
}
