package protocol

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func endLines(v GameView) []string {
	var out []string
	for _, e := range v.Log {
		if e.Kind == LogEliminated || e.Kind == LogGameOver {
			out = append(out, e.Text)
		}
	}
	return out
}

// #9351: the log of a team game says who won and what happened to each
// player, and the seat carries the same cause.
func TestTeamGameEndLines(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	want := []string{"P2 conceded", "P1 lost the game with their team", "P3 and P4 won the game: last team standing"}
	for _, viewer := range append(ids, "") {
		v := ViewOfGameFor(g, viewer)
		if got := endLines(v); !slices.Equal(got, want) {
			t.Errorf("viewer %q: %q, want %q", viewer, got, want)
		}
		if got := v.Seats[0].LossCause; got != "team" {
			t.Errorf("seat 0's loss_cause %q, want team", got)
		}
	}
}

// The poison line gives the count that applied, and an entry that records
// none (ten, and every line written before #9351) still says ten.
func TestPoisonLossLine(t *testing.T) {
	g, _ := twoHeadedGiantForView(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	g.WithWriteLock(func() {
		if err := g.AddPlayerCounterForEffect(g.Seats[0].ID, game.CounterPoison, 15); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	want := []string{"P1 lost the game (15 poison counters)", "P2 lost the game (15 poison counters)",
		"P3 and P4 won the game: last team standing"}
	if got := endLines(ViewOfGame(g)); !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	old := LogEvent{Cause: string(game.LossPoison)}
	if got := renderEliminatedText(old, "A", ""); got != "A lost the game (10 poison counters)" {
		t.Errorf("an old entry: %q", got)
	}
}
