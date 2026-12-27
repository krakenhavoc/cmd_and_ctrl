package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// trigger_drain_team_test.go: the trigger drain at a Two-Headed Giant
// table places the active team's batches first, then the other team's
// (CR 805.7, ADR 0248), whichever way the turn order runs. Each team's
// two triggers are one batch its primary player orders
// (team_trigger_order_test.go); these tests answer it in seat order.

// drainOneTriggerPerSeat queues one trigger for each seat, drains them
// and returns each seat's placed item by seat.
func drainOneTriggerPerSeat(t *testing.T, g *Game, reverse bool) []*StackItem {
	t.Helper()
	ids := make([]uuid.UUID, len(g.Seats))
	g.WithWriteLock(func() {
		if reverse {
			g.ReverseTurnOrderForEffect()
		}
		for s, p := range g.Seats {
			ids[s] = uuid.New()
			g.PendingTriggers = append(g.PendingTriggers, &StackItem{
				ID: ids[s], Kind: StackItemTriggered, Controller: p.ID, Owner: p.ID, Label: p.Name + "'s trigger",
			})
		}
		if g.drainPendingTriggersAPNAPLocked() {
			return
		}
		// CR 805.7: each team orders its players' triggers together.
		// Answer with the order the team's seats were met in: the
		// placement is the prompt's list, so it resolves reversed.
		for _, c := range slices.Clone(g.PendingChoices) {
			if c == nil || c.Kind != PendingChoiceTriggerOrder {
				continue
			}
			order := slices.Clone(c.TriggerOrderIDs)
			slices.Reverse(order)
			idx, _ := g.findChoiceLocked(c.ID)
			g.applyTriggerOrderLocked(idx, order, false)
		}
		if len(g.PendingTriggers) != 0 {
			t.Fatal("the drain held")
		}
	})
	out := make([]*StackItem, len(ids))
	for s, id := range ids {
		if out[s] = g.StackMeta[id]; out[s] == nil {
			t.Fatalf("seat %d's trigger did not reach the stack", s)
		}
	}
	return out
}

func wantPlacement(t *testing.T, placed []*StackItem, order []int) {
	t.Helper()
	for i := 1; i < len(order); i++ {
		if placed[order[i-1]].Seq >= placed[order[i]].Seq {
			t.Errorf("seat %d's trigger was placed after seat %d's; want the order %v", order[i-1], order[i], order)
		}
	}
}

// With the turn order reversed, the walk from the active seat 0 meets
// the other team (seats 3 and 2) before the teammate in seat 1. The
// teammate's trigger still goes on the stack with its team's, before
// either of the other team's: placed 0, 1, 3, 2.
func TestTwoHeadedGiantDrainKeepsTheActiveTeamTogetherWhenReversed(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	if g.Turn.ActiveSeat != 0 && g.Turn.ActiveSeat != 2 {
		t.Fatalf("setup: active seat %d is not a primary seat", g.Turn.ActiveSeat)
	}
	placed := drainOneTriggerPerSeat(t, g, true)
	if g.Turn.ActiveSeat == 0 {
		wantPlacement(t, placed, []int{0, 1, 3, 2})
	} else {
		wantPlacement(t, placed, []int{2, 3, 1, 0})
	}
}

// In the default turn order the walk already keeps teammates together.
func TestTwoHeadedGiantDrainInTheDefaultOrder(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	placed := drainOneTriggerPerSeat(t, g, false)
	if g.Turn.ActiveSeat == 0 {
		wantPlacement(t, placed, []int{0, 1, 2, 3})
	} else {
		wantPlacement(t, placed, []int{2, 3, 0, 1})
	}
}

// A free-for-all table keeps the plain walk, reversed or not.
func TestFreeForAllDrainSeatsAreTheTurnOrderWalk(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	var got []int
	g.WithWriteLock(func() {
		g.ReverseTurnOrderForEffect()
		got = g.triggerDrainSeatsLocked()
	})
	a := g.Turn.ActiveSeat
	for i, s := range got {
		if want := g.SeatInTurnOrderForEffect(a, i); s != want {
			t.Errorf("position %d is seat %d, want %d", i, s, want)
		}
	}
}
