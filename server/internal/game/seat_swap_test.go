package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func seatSwapTable(t *testing.T, names ...string) (*Game, []*Player) {
	t.Helper()
	g := NewGame()
	var ps []*Player
	for _, n := range names {
		p, err := g.AddPlayer(n, []Card{NewCard(n, uuid.Nil)})
		if err != nil {
			t.Fatal(err)
		}
		ps = append(ps, p)
	}
	return g, ps
}

// #8521: a swap exchanges the two seats and renumbers both, and each
// deck's source ordinals follow its seat.
func TestSwapSeatsExchangesSeatsAndOrdinals(t *testing.T) {
	g, ps := seatSwapTable(t, "a", "b", "c")
	if err := g.SwapSeats(ps[0].ID, ps[2].ID); err != nil {
		t.Fatal(err)
	}
	want := []*Player{ps[2], ps[1], ps[0]}
	for i, p := range g.Seats {
		if p != want[i] || p.Seat != i {
			t.Fatalf("seat %d holds %s (Seat %d), want %s", i, p.Name, p.Seat, want[i].Name)
		}
		if got := g.sourceOrdinals[p.Library.Cards[0].InstanceID]; got != uint64(i)<<16 {
			t.Fatalf("seat %d deck ordinal %d, want %d", i, got, uint64(i)<<16)
		}
	}
}

func TestSwapSeatsWithSelfIsANoOp(t *testing.T) {
	g, ps := seatSwapTable(t, "a", "b")
	if err := g.SwapSeats(ps[1].ID, ps[1].ID); err != nil {
		t.Fatal(err)
	}
	if g.Seats[0] != ps[0] || g.Seats[1] != ps[1] {
		t.Fatal("a self-swap moved a seat")
	}
}

func TestSwapSeatsRefusesAStrangerAndAStartedGame(t *testing.T) {
	g, ps := seatSwapTable(t, "a", "b")
	if err := g.SwapSeats(ps[0].ID, uuid.New()); !errors.Is(err, ErrPlayerNotFound) {
		t.Fatalf("stranger: %v, want ErrPlayerNotFound", err)
	}
	active := newActiveGame(t)
	if err := active.SwapSeats(active.Seats[0].ID, active.Seats[1].ID); !errors.Is(err, ErrGameNotInLobby) {
		t.Fatalf("started: %v, want ErrGameNotInLobby", err)
	}
}
