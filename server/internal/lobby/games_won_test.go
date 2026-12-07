package lobby

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// gamesWonStub is a statistics store that knows today's wins.
type gamesWonStub struct {
	gamestats.NoStore
	won      map[string]int
	asked    []string
	from, to int64
}

func (s *gamesWonStub) GamesWon(_ context.Context, users []string, from, to int64) (map[string]int, error) {
	s.asked = append([]string(nil), users...)
	s.from, s.to = from, to
	return s.won, nil
}

// TestStartStampsTheGamesEachPersonWonToday: S8-33. Starting a table
// asks about the signed-in people (one is enough) for today's UTC day and
// stamps each seat; a guest is not asked about and has none.
func TestStartStampsTheGamesEachPersonWonToday(t *testing.T) {
	l := NewLobby(ws.NewRoomManager(quietLogger(), ""))
	ann := uuid.New()
	stub := &gamesWonStub{won: map[string]int{ann.String(): 3}}
	l.SetGameStats(stub)
	meta, _ := l.Create("FNM")
	_, annSeat, err := l.JoinAs(meta.ID, meta.InviteToken, "", DiscordIdentity{ID: "d-1", Username: "ann"}, ann)
	if err != nil {
		t.Fatalf("JoinAs ann: %v", err)
	}
	_, guest, err := l.Join(meta.ID, meta.InviteToken, "Guest")
	if err != nil {
		t.Fatalf("Join guest: %v", err)
	}
	for _, p := range []uuid.UUID{annSeat, guest} {
		if _, err := l.SetDeck(meta.ID, p, "Deck", botDeck(20)); err != nil {
			t.Fatalf("SetDeck: %v", err)
		}
	}
	if _, err := l.Start(meta.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(stub.asked) != 1 || stub.asked[0] != ann.String() {
		t.Errorf("asked about %v, want only ann", stub.asked)
	}
	if stub.to-stub.from != 24*60*60*1000 {
		t.Errorf("window = [%d, %d), want one day", stub.from, stub.to)
	}
	l.mu.Lock()
	g := l.games[meta.ID].room.Game
	l.mu.Unlock()
	if got := g.PlayerByID(annSeat).GamesWonOn; len(got) != 1 || got[game.Today()] != 3 {
		t.Errorf("ann's wins = %v, want 3 today", got)
	}
	if got := g.PlayerByID(guest).GamesWonOn; got != nil {
		t.Errorf("guest's wins = %v, want none", got)
	}
}
