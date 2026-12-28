package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// #9350: a card's win at a Two-Headed Giant table names both teammates in
// the outcome and the log, for every viewer.
func TestTeamCardWinOnTheWire(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	g.WithWriteLock(func() {
		if _, err := g.WinTheGameForEffect(g.Seats[3].ID, uuid.New()); err != nil {
			t.Fatal(err)
		}
	})
	for _, viewer := range append(ids, "") {
		v := ViewOfGameFor(g, viewer)
		if o := v.Outcome; o == nil || !slices.Equal(o.WinnerSeats, []int{2, 3}) || !slices.Equal(o.Winners, ids[2:]) || o.Winner != "" {
			t.Fatalf("viewer %q: outcome %+v", viewer, v.Outcome)
		}
		if got := v.Log[len(v.Log)-1].Text; got != "P3 and P4 won the game" {
			t.Errorf("viewer %q: log line %q", viewer, got)
		}
	}
}
