package lobby

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
)

// TestASharedWinNamesItsWinners is #9022: both teammates of a Two-Headed
// Giant win are in GET /me/games' winner_seats, read from the table while
// it is live and from the statistics record once it is not.
func TestASharedWinNamesItsWinners(t *testing.T) {
	s := newMyGamesStack(t)
	stats := gamestats.NewSQLStore(s.db)
	s.lobby.SetGameStats(stats)
	meta, err := s.lobby.Create("Giants")
	if err != nil {
		t.Fatal(err)
	}
	var people, seats []uuid.UUID
	for i := range 4 {
		user := uuid.New()
		did := fmt.Sprintf("90000000000000000%d", i)
		name := fmt.Sprintf("Player %d", i)
		if _, err := s.db.Exec(`INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES (?, ?, 1, 1)`, user.String(), name); err != nil {
			t.Fatal(err)
		}
		_, seat, err := s.lobby.JoinAs(meta.ID, meta.InviteToken, name, DiscordIdentity{ID: did, GlobalName: name}, user)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.lobby.SetDeck(meta.ID, seat, "Deck", botDeck(20)); err != nil {
			t.Fatal(err)
		}
		people, seats = append(people, user), append(seats, seat)
	}
	g := s.lobby.RoomOf(meta.ID).Game
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.lobby.Start(meta.ID); err != nil {
		t.Fatal(err)
	}
	room := s.lobby.RoomOf(meta.ID)
	loser := seats[2]
	if _, _, err := room.Apply(loser, func() error { return g.Concede(loser) }); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		_, err := stats.Get(context.Background(), meta.ID)
		return err == nil
	})
	s.lobby.WaitGameStats()

	want := sharedWinnersOf(g)
	if len(want) != 2 {
		t.Fatalf("winners %v, want a team of two", want)
	}
	check := func(when string) {
		t.Helper()
		for _, p := range people {
			games, err := s.lobby.MyGames(p)
			if err != nil || len(games) != 1 {
				t.Fatalf("%s: MyGames = %+v, %v", when, games, err)
			}
			if got := games[0]; got.WinnerSeat != nil || got.Outcome != "win" || !slices.Equal(got.WinnerSeats, want) {
				t.Errorf("%s: winner_seat %v, outcome %q, winner_seats %v; want none, win, %v",
					when, got.WinnerSeat, got.Outcome, got.WinnerSeats, want)
			}
		}
	}
	check("live")
	s.lobby.mu.Lock()
	delete(s.lobby.games, meta.ID)
	s.lobby.mu.Unlock()
	check("from the record")
}
