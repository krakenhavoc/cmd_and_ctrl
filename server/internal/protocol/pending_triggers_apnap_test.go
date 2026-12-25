package protocol

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pending_triggers_apnap_test.go — #7990. The view's pending_triggers
// was the raw queue, in the order things triggered, so "waiting to go
// on the stack" interleaved the seats. It is now in the order the APNAP
// drain places them (CR 603.3b).

func newFourSeatViewGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 10)
		for j := range deck {
			deck[j] = game.NewCard("filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer %d: %v", i, err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// queueFor puts one pending trigger per (seat offset, label) pair on g's
// queue, in the order given, offsets counted from the active seat.
func queueFor(g *game.Game, picks [][2]any) {
	g.WithWriteLock(func() {
		for _, p := range picks {
			seat := g.Seats[(g.Turn.ActiveSeat+p[0].(int))%len(g.Seats)]
			g.PendingTriggers = append(g.PendingTriggers, &game.StackItem{
				ID: uuid.New(), Kind: game.StackItemTriggered, Controller: seat.ID, Owner: seat.ID,
				SourceCardID: uuid.New(), Label: p[1].(string),
			})
		}
	})
}

func pendingLabels(v GameView) []string {
	var out []string
	for _, it := range v.PendingTriggers {
		out = append(out, it.Label)
	}
	return out
}

func TestPendingTriggersAreListedInAPNAPOrder(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		g := newFourSeatViewGame(t)
		g.WithWriteLock(func() {
			g.Turn.ActiveSeat = 2
			if reversed {
				g.ReverseTurnOrderForEffect()
			}
		})
		// Offsets in the default turn order: AP+1 is the seat after
		// the active one. Reversed, the drain walks AP, AP+3, AP+2, AP+1.
		queueFor(g, [][2]any{
			{1, "next-1"}, {0, "ap-1"}, {3, "last-1"}, {1, "next-2"}, {2, "across-1"}, {0, "ap-2"},
		})
		got := pendingLabels(ViewOfGame(g))
		want := []string{"ap-1", "ap-2", "next-1", "next-2", "across-1", "last-1"}
		if reversed {
			want = []string{"ap-1", "ap-2", "last-1", "across-1", "next-1", "next-2"}
		}
		if len(got) != len(want) {
			t.Fatalf("reversed %v: %v, want %v", reversed, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("reversed %v: %v, want %v", reversed, got, want)
			}
		}
		// The queue itself is untouched.
		if g.PendingTriggers[0].Label != "next-1" {
			t.Errorf("the game's queue was reordered: first is %q", g.PendingTriggers[0].Label)
		}
	}
}

// The order the view lists is the order the drain puts the batch on the
// stack: each seat's items go on in the listed order, so the stack's
// bottom-to-top run is the list.
func TestPendingTriggerListMatchesThePlacement(t *testing.T) {
	g := newFourSeatViewGame(t)
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	queueFor(g, [][2]any{{2, "b"}, {0, "a"}, {3, "c"}, {0, "a2"}})
	listed := pendingLabels(ViewOfGame(g))
	g.WithWriteLock(func() {
		for _, it := range g.PendingTriggers {
			it.Ordered = true
			it.Effect = func(*game.Game, *game.StackItem) error { return nil }
		}
	})
	g.RunStateChecksForTest()
	stack := ViewOfGame(g).StackItems
	if len(stack) != len(listed) {
		t.Fatalf("%d items on the stack, %d listed (%v)", len(stack), len(listed), listed)
	}
	for i := range listed {
		if stack[i].Label != listed[i] {
			t.Fatalf("stack bottom..top %v, listed %v", stackLabels(stack), listed)
		}
	}
}

func stackLabels(items []StackItemView) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Label)
	}
	return out
}
