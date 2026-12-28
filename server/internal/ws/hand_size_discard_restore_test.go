package ws

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A table saved with a hand-size discard nobody could answer (the hand
// had shrunk below the number it was asked for) comes back answerable:
// the number follows the hand, and nothing owed ends the turn.
func TestRestoreOfAStuckHandSizeDiscard(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hand, owed int
	}{
		{"fewer still owed", 9, 2},
		{"none still owed", 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			g := newPersistGame(t)
			p := g.Seats[0]
			for g.Turn.Step != game.StepEnd {
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}
			for p.Hand.Size() < 12 {
				p.Hand.PushTop(game.NewCard("Filler", p.ID))
			}
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatal(err)
			}
			if g.DiscardPending[p.ID] != 5 {
				t.Fatalf("setup: owed %v, want 5", g.DiscardPending)
			}
			// What an older server wrote after cards were moved by hand.
			p.Hand.Cards = p.Hand.Cards[:tc.hand]
			setLife(t, rateLimitedManager(t, dir, 0).Create(g), p.ID, 31)

			next := restoreTestManager(t, dir)
			if out := next.RestoreRooms(); len(out) != 1 || !out[0].Restored() {
				t.Fatalf("restore: %+v", out)
			}
			r := next.Get(g.ID).Game
			if got := r.DiscardPending[p.ID]; got != tc.owed {
				t.Fatalf("owed %d, want %d", got, tc.owed)
			}
			if tc.owed > 0 {
				ids := []uuid.UUID{r.Seats[0].Hand.Cards[0].InstanceID, r.Seats[0].Hand.Cards[1].InstanceID}
				if err := r.DiscardSelection(p.ID, ids); err != nil {
					t.Fatalf("DiscardSelection: %v", err)
				}
			}
			if r.Turn.ActiveSeat != 1 {
				t.Errorf("seat %d's %s, want the next turn", r.Turn.ActiveSeat, r.Turn.Step)
			}
		})
	}
}
