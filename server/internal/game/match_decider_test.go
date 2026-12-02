package game

import "testing"

// match_decider_test.go — Match.WinnerTakesMatch (Snap Judgment, #5465):
// "The player who wins this game also wins the match."

func markWinnerTakesMatch(g *Game) {
	g.WithWriteLock(func() { g.WinnerOfThisGameWinsTheMatchForEffect() })
}

// Game 1 to Alice; game 2 marked and won by Bob: Bob wins the match 1-1,
// with no third game.
func TestWinnerTakesMatchEndsTheMatchOnTheMarkedGame(t *testing.T) {
	g, alice, bob := matchTable(t, 3)
	lose(t, g, bob.ID)
	readyUp(t, g, alice.ID, bob.ID)
	assertFreshGame(t, g, 2)
	if g.WinnerTakesMatch() {
		t.Fatal("a new game starts marked")
	}
	markWinnerTakesMatch(g)
	if !g.WinnerTakesMatch() {
		t.Fatal("the effect did not mark the game")
	}
	lose(t, g, alice.ID)
	if g.State != StateEnded || !g.Match.Over || g.Match.Winner != bob.ID {
		t.Fatalf("state %q, match over %v, winner %v; want Bob to have won the match", g.State, g.Match.Over, g.Match.Winner)
	}
	if got := score(g, alice.ID, bob.ID); got != "1-1" {
		t.Errorf("score %s, want 1-1", got)
	}
	if last := g.Match.Games[len(g.Match.Games)-1]; !last.DecidedMatch {
		t.Error("the deciding game is not recorded as having decided the match")
	}
	if kind, winner, ok := g.matchResultLocked(); !ok || kind != OutcomeWin || winner != bob.ID {
		t.Errorf("match result %q %v %v, want a win for Bob", kind, winner, ok)
	}
}

// The mark belongs to one game: a first game marked and won ends the
// match at once, and an unmarked game counts as it always did.
func TestWinnerTakesMatchOnTheFirstGame(t *testing.T) {
	g, alice, bob := matchTable(t, 3)
	markWinnerTakesMatch(g)
	lose(t, g, bob.ID)
	if !g.Match.Over || g.Match.Winner != alice.ID || len(g.Match.Games) != 1 {
		t.Fatalf("match %+v; want Alice to have won it with one game", g.Match)
	}
}

// An unmarked game leaves the match going, and the next game does not
// inherit a mark made in an earlier one.
func TestWinnerTakesMatchDoesNotCarryIntoTheNextGame(t *testing.T) {
	g, alice, bob := matchTable(t, 3)
	lose(t, g, bob.ID)
	if g.Match.Over {
		t.Fatal("an unmarked game ended a best-of-three at 1-0")
	}
	// A mark made while the window is open (nothing can make one then,
	// but the next game must not read it either).
	g.WithWriteLock(func() { g.Match.WinnerTakesMatch = true })
	readyUp(t, g, alice.ID, bob.ID)
	if g.WinnerTakesMatch() {
		t.Fatal("the next game began with the last game's mark")
	}
}

// The mark survives a snapshot round trip.
func TestWinnerTakesMatchSurvivesARestore(t *testing.T) {
	g, _, _ := matchTable(t, 3)
	markWinnerTakesMatch(g)
	back := matchRoundTrip(t, g)
	if !back.WinnerTakesMatch() {
		t.Fatal("the restored table lost the mark")
	}
	lose(t, back, back.Seats[1].ID)
	if !back.Match.Over || back.Match.Winner != back.Seats[0].ID {
		t.Fatalf("restored match %+v; want seat 0 to have won it", back.Match)
	}
}

// A table with no match (Commander) has nothing to mark.
func TestWinnerTakesMatchWithoutAMatch(t *testing.T) {
	g := newActiveGame(t)
	if g.Match != nil {
		t.Skip("this table has a match")
	}
	markWinnerTakesMatch(g)
	if g.WinnerTakesMatch() {
		t.Fatal("a table with no match reports a mark")
	}
}
