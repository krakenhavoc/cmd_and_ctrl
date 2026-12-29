package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// final_life_view_test.go — #10167: a player taken below zero life keeps
// the negative total they ended on, on the seat and on the log line that
// says they left, for every viewer.

func finalLifeOf(t *testing.T, v GameView, seat int) *int {
	t.Helper()
	for _, e := range v.Log {
		if e.Kind == LogEliminated && e.Seat == seat {
			return e.FinalLife
		}
	}
	t.Fatalf("no eliminated line for seat %d", seat)
	return nil
}

func TestEliminatedSeatKeepsItsNegativeLife(t *testing.T) {
	g := newThreeSeatGame(t)
	a, b := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		b.Life = 3
		if err := g.DealDamageToPlayerForEffect(uuid.Nil, b.ID, 10); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if !b.Eliminated {
		t.Fatal("B at -7 life is still in the game")
	}
	for _, viewer := range []string{a.ID.String(), b.ID.String(), ""} {
		v := FilterViewFor(ViewOfGame(g), viewer)
		if got := v.Seats[b.Seat].Life; got != -7 {
			t.Errorf("viewer %q: B's life %d, want -7 (not clamped)", viewer, got)
		}
		if fl := finalLifeOf(t, v, b.Seat); fl == nil || *fl != -7 {
			t.Errorf("viewer %q: final_life %v, want -7", viewer, fl)
		}
		if got, want := endLines(v), []string{"B lost the game at \u22127 life"}; !slices.Equal(got, want) {
			t.Errorf("viewer %q: %q, want %q", viewer, got, want)
		}
	}
}

// A total of exactly zero is a real total, so it is recorded and said.
func TestEliminatedAtZeroLifeSaysZero(t *testing.T) {
	g := newThreeSeatGame(t)
	b := g.Seats[1]
	g.WithWriteLock(func() { b.Life = 0 })
	g.RunStateChecksForTest()
	v := ViewOfGame(g)
	if fl := finalLifeOf(t, v, b.Seat); fl == nil || *fl != 0 {
		t.Fatalf("final_life %v, want 0", fl)
	}
	if got, want := endLines(v), []string{"B lost the game at 0 life"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// Every way to leave records the life: a concession at 25 keeps 25.
func TestConcessionRecordsTheLifeLeftOn(t *testing.T) {
	g := newThreeSeatGame(t)
	b := g.Seats[1]
	g.WithWriteLock(func() { b.Life = 25 })
	if err := g.Concede(b.ID); err != nil {
		t.Fatal(err)
	}
	v := ViewOfGame(g)
	if fl := finalLifeOf(t, v, b.Seat); fl == nil || *fl != 25 {
		t.Fatalf("final_life %v, want 25", fl)
	}
	if got := v.Seats[b.Seat].Life; got != 25 {
		t.Errorf("seat life %d, want 25", got)
	}
}

// CR 810.4: at a Two-Headed Giant table the life is the team's, so both
// members leave on the team's negative total.
func TestTwoHeadedGiantTeamLeavesOnItsSharedNegativeLife(t *testing.T) {
	g, _ := twoHeadedGiantForView(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	p1 := g.Seats[0]
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(uuid.Nil, p1.ID, p1.Life+4); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	v := ViewOfGame(g)
	for _, seat := range []int{0, 1} {
		if !v.Seats[seat].Eliminated {
			t.Fatalf("seat %d still in", seat)
		}
		if fl := finalLifeOf(t, v, seat); fl == nil || *fl != -4 {
			t.Errorf("seat %d final_life %v, want -4", seat, fl)
		}
		if got := v.Seats[seat].Life; got != -4 {
			t.Errorf("seat %d life %d, want -4", seat, got)
		}
	}
	for _, tv := range v.Teams {
		if tv.Team == 1 && tv.Life != -4 {
			t.Errorf("team 1 life %d, want -4", tv.Life)
		}
	}
}

// An entry written before the field keeps the old words.
func TestLifeLossLineWithoutFinalLife(t *testing.T) {
	old := LogEvent{Cause: string(game.LossLife)}
	if got := renderEliminatedText(old, "A", ""); got != "A lost the game (0 or less life)" {
		t.Errorf("%q", got)
	}
	if got := signedLife(-12); got != "\u221212" {
		t.Errorf("signedLife(-12) = %q", got)
	}
}
