package game

// games_won_on_test.go: S8-33 (#6479, owner answer Q14 (a)), the games
// a seat's person won on a calendar day, stamped as the table starts
// (Ghazbán Ogress's "won more Magic games that day").

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSetGamesWonOnStampsOnlyBeforeStartAndSurvivesCopies(t *testing.T) {
	g, a, b := agentTestGame(t)
	day := Today()
	if err := g.SetGamesWonOn(a.ID, day, 2); err != nil {
		t.Fatalf("SetGamesWonOn: %v", err)
	}
	// A zero count is no entry, and no entries is no map.
	if err := g.SetGamesWonOn(b.ID, day, 0); err != nil {
		t.Fatalf("SetGamesWonOn: %v", err)
	}
	if got := g.PlayerByID(b.ID).GamesWonOn; got != nil {
		t.Errorf("zero stamped as %v", got)
	}
	if err := g.SetGamesWonOn(uuid.New(), day, 1); !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("unknown seat: %v, want ErrPlayerNotFound", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := g.SetGamesWonOn(a.ID, day, 9); !errors.Is(err, ErrGameNotInLobby) {
		t.Errorf("after Start: %v, want ErrGameNotInLobby", err)
	}
	check := func(label string, gg *Game) {
		t.Helper()
		gg.mu.RLock()
		defer gg.mu.RUnlock()
		if n := gg.GamesWonOnLocked(a.ID, day); n != 2 {
			t.Errorf("%s: a won %d today, want 2", label, n)
		}
		if n := gg.GamesWonOnLocked(a.ID, "2001-01-01"); n != 0 {
			t.Errorf("%s: a won %d on another day, want 0", label, n)
		}
		if n := gg.GamesWonOnLocked(b.ID, day); n != 0 {
			t.Errorf("%s: b won %d today, want 0", label, n)
		}
	}
	check("live", g)
	check("clone", g.Clone())
	restored, err := throughJSON(t, g.CaptureSnapshot()).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	check("restore", restored)
	c := g.Clone()
	c.PlayerByID(a.ID).GamesWonOn[day] = 99
	check("original after the clone was written", g)
	check("restart", restartedGameForTest(g))
}

// TestGamesWonOnFoldsThisMatchByTheDayEachGameEnded: a game of this
// table's match the player won counts on the day it ended, and a draw or
// another player's win does not.
func TestGamesWonOnFoldsThisMatchByTheDayEachGameEnded(t *testing.T) {
	g, a, b := agentTestGame(t)
	today := Today()
	yesterday := DayOf(time.Now().Add(-24 * time.Hour))
	if err := g.SetGamesWonOn(a.ID, today, 1); err != nil {
		t.Fatalf("SetGamesWonOn: %v", err)
	}
	g.Match = &Match{BestOf: 3, Games: []MatchGame{
		{Kind: OutcomeWin, Winner: a.ID, EndedOn: today},
		{Kind: OutcomeWin, Winner: a.ID, EndedOn: yesterday},
		{Kind: OutcomeWin, Winner: b.ID, EndedOn: today},
		{Kind: OutcomeDraw, EndedOn: today},
	}}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if n := g.GamesWonOnLocked(a.ID, today); n != 2 {
		t.Errorf("a today = %d, want 2 (stamped 1 + match game 1)", n)
	}
	if n := g.GamesWonOnLocked(a.ID, yesterday); n != 1 {
		t.Errorf("a yesterday = %d, want 1", n)
	}
	if n := g.GamesWonOnLocked(b.ID, today); n != 1 {
		t.Errorf("b today = %d, want 1", n)
	}
}

// TestMatchGameRecordsTheDayItEnded: the match's record of a finished
// game carries its UTC day.
func TestMatchGameRecordsTheDayItEnded(t *testing.T) {
	g, a, _ := agentTestGame(t)
	g.Match = &Match{BestOf: 3}
	g.mu.Lock()
	g.matchGameEndedLocked(GameOutcome{Kind: OutcomeWin, Winner: a.ID})
	g.mu.Unlock()
	if len(g.Match.Games) != 1 || g.Match.Games[0].EndedOn != Today() {
		t.Errorf("match games = %+v, want one ended %s", g.Match.Games, Today())
	}
}
