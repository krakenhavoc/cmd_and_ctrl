package game

// prior_games_test.go: S7-30 (#6479, owner answer Q14 (a)), C2's own
// game history stamped on a seat as the table starts.

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

func TestSetPriorGamesStampsOnlyRealOpponentsAndOnlyBeforeStart(t *testing.T) {
	g, a, b := agentTestGame(t)
	stranger := uuid.New()
	if err := g.SetPriorGames(a.ID, map[uuid.UUID]int{b.ID: 2, a.ID: 5, stranger: 4}); err != nil {
		t.Fatalf("SetPriorGames: %v", err)
	}
	if got := g.PlayerByID(a.ID).LostToSinceLastWin; len(got) != 1 || got[b.ID] != 2 {
		t.Errorf("stamped = %v, want only the opponent's 2", got)
	}
	// A zero count is no entry, and an all-zero history is no map, so a
	// seat without history writes nothing to the snapshot.
	if err := g.SetPriorGames(b.ID, map[uuid.UUID]int{a.ID: 0}); err != nil {
		t.Fatalf("SetPriorGames: %v", err)
	}
	if got := g.PlayerByID(b.ID).LostToSinceLastWin; got != nil {
		t.Errorf("zero history stamped as %v", got)
	}
	if err := g.SetPriorGames(uuid.New(), nil); !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("unknown seat: %v, want ErrPlayerNotFound", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// The history is what it was when the table started.
	if err := g.SetPriorGames(a.ID, map[uuid.UUID]int{b.ID: 9}); !errors.Is(err, ErrGameNotInLobby) {
		t.Errorf("after Start: %v, want ErrGameNotInLobby", err)
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if n := g.GamesLostToSinceLastWinLocked(a.ID, b.ID); n != 2 {
		t.Errorf("a lost to b = %d, want 2", n)
	}
	if n := g.GamesLostToSinceLastWinLocked(b.ID, a.ID); n != 0 {
		t.Errorf("b lost to a = %d, want 0", n)
	}
	if n := g.GamesLostToSinceLastWinLocked(a.ID, a.ID); n != 0 {
		t.Errorf("a lost to a = %d, want 0", n)
	}
}

func TestPriorGamesSurviveCloneRestoreAndRestart(t *testing.T) {
	g, a, b := agentTestGame(t)
	if err := g.SetPriorGames(a.ID, map[uuid.UUID]int{b.ID: 3}); err != nil {
		t.Fatalf("SetPriorGames: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	check := func(label string, gg *Game) {
		t.Helper()
		if got := gg.PlayerByID(a.ID).LostToSinceLastWin[b.ID]; got != 3 {
			t.Errorf("%s: a lost to b = %d, want 3", label, got)
		}
		if got := gg.PlayerByID(b.ID).LostToSinceLastWin; got != nil {
			t.Errorf("%s: b has history %v", label, got)
		}
	}
	check("clone", g.Clone())
	snap := g.CaptureSnapshot()
	restored, err := throughJSON(t, snap).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	check("restore", restored)
	// A copy, not a share: the clone's map is its own.
	c := g.Clone()
	c.PlayerByID(a.ID).LostToSinceLastWin[b.ID] = 99
	check("original after the clone was written", g)
	// A restarted game (CR 727, and the next game of a match) keeps the
	// history from before the table started.
	check("restart", restartedGameForTest(g))
}

// restartedGameForTest is the seat list a restart builds, on a game of
// its own.
func restartedGameForTest(g *Game) *Game {
	out := NewGame()
	for _, p := range g.Seats {
		out.Seats = append(out.Seats, restartedPlayer(p))
	}
	return out
}

// TestGamesLostToSinceLastWinFoldsThisMatch: a finished game of this
// table's match is history by the time the next begins. A game the
// opponent won adds one, a game the player won starts again, and a draw
// or another player's win changes nothing.
func TestGamesLostToSinceLastWinFoldsThisMatch(t *testing.T) {
	g, a, b := agentTestGame(t)
	if err := g.SetPriorGames(a.ID, map[uuid.UUID]int{b.ID: 1}); err != nil {
		t.Fatalf("SetPriorGames: %v", err)
	}
	third := uuid.New()
	read := func() int {
		g.mu.RLock()
		defer g.mu.RUnlock()
		return g.GamesLostToSinceLastWinLocked(a.ID, b.ID)
	}
	g.Match = &Match{BestOf: 3}
	steps := []struct {
		game MatchGame
		want int
	}{
		{MatchGame{Kind: OutcomeWin, Winner: b.ID}, 2},
		{MatchGame{Kind: OutcomeDraw}, 2},
		{MatchGame{Kind: OutcomeWin, Winner: third}, 2},
		{MatchGame{Kind: OutcomeWin, Winner: a.ID}, 0},
		{MatchGame{Kind: OutcomeWin, Winner: b.ID}, 1},
	}
	if got := read(); got != 1 {
		t.Fatalf("before the match = %d, want 1", got)
	}
	for i, s := range steps {
		g.Match.Games = append(g.Match.Games, s.game)
		if got := read(); got != s.want {
			t.Errorf("after game %d (%+v) = %d, want %d", i+1, s.game, got, s.want)
		}
	}
}
