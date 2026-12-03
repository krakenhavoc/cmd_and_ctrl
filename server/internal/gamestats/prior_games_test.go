package gamestats

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
)

func TestLostToSinceLastWinFold(t *testing.T) {
	g := func(at int64, winner string, users ...string) PriorGame {
		return PriorGame{At: at, Users: users, Winner: winner}
	}
	games := []PriorGame{
		// Out of order on purpose: the fold sorts by when they ended.
		g(5, "bob", "ann", "bob"),
		g(1, "bob", "ann", "bob", "cat"),
		g(2, "ann", "ann", "bob"), // ann wins: her count against bob starts again
		g(3, "bob", "ann", "bob", "cat"),
		g(4, "", "ann", "bob"),           // a draw changes nothing
		g(6, "dan", "ann", "bob", "dan"), // a winner outside the asked users: nobody's
		g(7, "cat", "cat", "eve"),        // eve was not asked about
	}
	got := LostToSinceLastWin(games, []string{"ann", "bob", "cat"})
	want := map[string]map[string]int{
		"ann": {"bob": 2},
		"cat": {"bob": 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fold = %v, want %v", got, want)
	}
	// Bob's win over ann at 5 leaves bob owing ann nothing; a later win
	// by ann starts ann's count against bob again, and bob's grows.
	got = LostToSinceLastWin(append(games, g(8, "ann", "ann", "bob")), []string{"ann", "bob"})
	if want := map[string]map[string]int{"bob": {"ann": 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("after ann's win = %v, want %v", got, want)
	}
}

// seedTable writes one finished table: seats[i] is seat i's user ("" for
// a guest, "bot" for a bot seat) and winner the winning seat (-1 for a
// draw).
func seedTable(t *testing.T, d *db.DB, at int64, seats []string, winner int) string {
	t.Helper()
	id := uuid.NewString()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO games (id, name, state, created_at, ended_at) VALUES (?, 'T', 'ended', 1, ?)`, id, at)
	exec(`INSERT INTO game_stats (game_id, stats_version, source, log_complete, turns, rounds, starting_seat, computed_at) VALUES (?, 1, 'live', 1, 5, 1, 0, ?)`, id, at)
	for seat, u := range seats {
		var uid, bot any
		switch u {
		case "":
		case "bot":
			bot = "random"
		default:
			uid = u
			exec(`INSERT OR IGNORE INTO users (id, display_name, created_at, last_seen_at) VALUES (?, ?, 1, 1)`, u, u)
		}
		exec(`INSERT INTO seats (game_id, seat, player_id, user_id, bot_tier) VALUES (?, ?, ?, ?, ?)`, id, seat, uuid.NewString(), uid, bot)
		result := "loss"
		switch {
		case winner < 0:
			result = "draw"
		case seat == winner:
			result = "win"
		}
		exec(`INSERT INTO seat_stats (game_id, seat, result, place, eliminated_turn, conceded, final_life, life_gained, life_lost, damage_to_players, combat_damage_to_players, commander_damage_dealt, commander_damage_taken, spells_cast, cards_drawn, attacks, tokens_created, mulligans, commanders) VALUES (?, ?, ?, 1, NULL, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, '[]')`, id, seat, result)
	}
	return id
}

func TestPriorGamesReadsOnlyGamesTheAskedPeoplePlayedTogether(t *testing.T) {
	s, d := openStore(t)
	ctx := context.Background()
	seedTable(t, d, 10, []string{"ann", "bob", "bot", ""}, 1) // bob beats ann
	seedTable(t, d, 20, []string{"ann", "cat"}, 1)            // without bob: not read for ann/bob
	seedTable(t, d, 30, []string{"bob", "ann"}, 0)            // bob beats ann again
	seedTable(t, d, 40, []string{"ann", "bob"}, -1)           // a draw
	seedTable(t, d, 50, []string{"ann", "bob"}, 2)            // a bot... seat 2 does not exist: nobody wins
	seedTable(t, d, 60, []string{"bot", "ann", "bob"}, 0)     // the bot wins: nobody's win
	// A best-of-three: ann takes game 1, bob games 2 and 3.
	m := seedTable(t, d, 70, []string{"ann", "bob"}, 1)
	for no, w := range []int{0, 1, 1} {
		if _, err := d.Exec(`INSERT INTO match_games (game_id, game_no, outcome, winner_seat, cause, starting_seat, turns) VALUES (?, ?, 'win', ?, 'life', 0, 5)`, m, no+1, w); err != nil {
			t.Fatalf("match game: %v", err)
		}
	}

	games, err := s.PriorGames(ctx, []string{"ann", "bob", "", "ann"})
	if err != nil {
		t.Fatalf("PriorGames: %v", err)
	}
	// Six tables with both, the match read as its three games.
	if len(games) != 8 {
		t.Errorf("games = %d (%+v), want 8", len(games), games)
	}
	got := LostToSinceLastWin(games, []string{"ann", "bob"})
	// ann: lost at 10 and 30, then won match game 1 (count resets), then lost games 2 and 3.
	if want := map[string]map[string]int{"ann": {"bob": 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("history = %v, want %v", got, want)
	}

	// One person has no one to have lost to.
	if games, err := s.PriorGames(ctx, []string{"ann"}); err != nil || len(games) != 0 {
		t.Errorf("one person: %v, %v", games, err)
	}
}
