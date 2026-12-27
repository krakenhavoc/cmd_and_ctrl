package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8842: a vote somebody called at the table leaves its question and
// count in the log, for every reader.
func TestAnEndedTableVoteIsLoggedWithItsCount(t *testing.T) {
	g := newTwoSeatGame(t)
	ana, bo := g.Seats[0], g.Seats[1]
	if _, err := g.StartVote(ana.ID, "Draw?", []string{"yes", "no", "later"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []*game.Player{ana, bo} {
		if err := g.CastVote(p.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.EndVote(); err != nil {
		t.Fatal(err)
	}
	want := ana.Name + "'s vote ended. Draw? yes: 0, no: 2, later: 0"
	for _, viewer := range []string{ana.ID.String(), bo.ID.String(), SpectatorViewerID} {
		var got []string
		for _, e := range ViewOfGameFor(g, viewer).Log {
			if e.Kind == LogTableVote {
				got = append(got, e.Text)
			}
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("viewer %q: %q, want %q", viewer, got, want)
		}
	}
}
