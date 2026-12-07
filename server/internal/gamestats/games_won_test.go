package gamestats

import (
	"context"
	"reflect"
	"testing"
)

// TestGamesWonCountsEachPersonsWinsInTheWindow: S8-33. Every table a
// person won that ended in the window counts, with or without the other
// asked people; a best-of-three counts each game the seat won; a bot's
// win, a draw and a table outside the window count for nobody.
func TestGamesWonCountsEachPersonsWinsInTheWindow(t *testing.T) {
	s, d := openStore(t)
	ctx := context.Background()
	seedTable(t, d, 5, []string{"ann", "bob"}, 0)         // before the window
	seedTable(t, d, 10, []string{"ann", "bot"}, 0)        // ann beats a bot
	seedTable(t, d, 20, []string{"ann", "cat"}, 1)        // cat (not asked)
	seedTable(t, d, 30, []string{"bob", "ann"}, 0)        // bob
	seedTable(t, d, 40, []string{"ann", "bob"}, -1)       // a draw
	seedTable(t, d, 50, []string{"bot", "ann", "bob"}, 0) // the bot
	seedTable(t, d, 100, []string{"ann", "bob"}, 0)       // after the window
	m := seedTable(t, d, 60, []string{"ann", "bob"}, 1)   // a best-of-three
	for no, w := range []int{0, 1, 1} {
		if _, err := d.Exec(`INSERT INTO match_games (game_id, game_no, outcome, winner_seat, cause, starting_seat, turns) VALUES (?, ?, 'win', ?, 'life', 0, 5)`, m, no+1, w); err != nil {
			t.Fatalf("match game: %v", err)
		}
	}
	got, err := s.GamesWon(ctx, []string{"ann", "bob", "", "ann"}, 10, 100)
	if err != nil {
		t.Fatalf("GamesWon: %v", err)
	}
	// ann: the bot table at 10 and match game 1. bob: 30 and match games 2 and 3.
	if want := map[string]int{"ann": 2, "bob": 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("games won = %v, want %v", got, want)
	}
	if got, err := s.GamesWon(ctx, []string{"dan"}, 0, 1000); err != nil || got != nil {
		t.Errorf("no games: %v, %v", got, err)
	}
	if got, err := s.GamesWon(ctx, nil, 0, 1000); err != nil || got != nil {
		t.Errorf("nobody asked: %v, %v", got, err)
	}
}
