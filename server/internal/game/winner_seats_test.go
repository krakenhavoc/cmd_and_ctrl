package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// #9610: at a table of ten, the winners on seats 8 and 9 are recorded too,
// for a last team standing and for a win by a card, and a save keeps them.
func TestWinnersPastTheEighthSeatAreRecorded(t *testing.T) {
	want := []int{5, 6, 7, 8, 9}
	ends := map[string]func(*testing.T, *Game){
		"last team standing": func(t *testing.T, g *Game) {
			// Two teams of five: seat 2 is the first team's emperor.
			if err := g.Concede(g.Seats[2].ID); err != nil {
				t.Fatal(err)
			}
		},
		"a card's win": func(t *testing.T, g *Game) {
			g.WithWriteLock(func() { g.endGameWithWinnersLocked([]*Player{g.Seats[7]}, uuid.Nil) })
		},
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			g := newEmperorLayoutGame(t, 5, 2)
			end(t, g)
			if g.State != StateEnded || g.Outcome == nil {
				t.Fatalf("state %s, outcome %+v", g.State, g.Outcome)
			}
			if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, want) {
				t.Errorf("winners %v, want %v", got, want)
			}
			for seat := -1; seat <= 16; seat++ {
				if got := g.Outcome.HasWinnerSeat(seat); got != slices.Contains(want, seat) {
					t.Errorf("HasWinnerSeat(%d) = %v", seat, got)
				}
			}
		})
	}
}

// A save from before #9610 has the first mask alone and reads the same.
func TestWinnerSeatsFromAnOlderSave(t *testing.T) {
	o := GameOutcome{Kind: OutcomeWin, WinnerSeats: 0b101}
	if got := o.WinnerSeatList(); !slices.Equal(got, []int{0, 2}) {
		t.Errorf("winners %v, want [0 2]", got)
	}
}
