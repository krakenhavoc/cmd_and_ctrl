package lobby

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// priorGamesStub is a statistics store with a fixed history.
type priorGamesStub struct {
	gamestats.NoStore
	games []gamestats.PriorGame
	asked []string
}

func (s *priorGamesStub) PriorGames(_ context.Context, users []string) ([]gamestats.PriorGame, error) {
	s.asked = append([]string(nil), users...)
	return s.games, nil
}

// TestStartStampsTheSeatsGameHistory: S7-30. Starting a table reads the
// signed-in people's history once and stamps each seat with the games
// its person lost to each other seat's person since last beating them. A
// guest is not asked about and has none.
func TestStartStampsTheSeatsGameHistory(t *testing.T) {
	l := NewLobby(ws.NewRoomManager(quietLogger(), ""))
	ann, bob := uuid.New(), uuid.New()
	stub := &priorGamesStub{games: []gamestats.PriorGame{
		{At: 1, Users: []string{ann.String(), bob.String()}, Winner: bob.String()},
		{At: 2, Users: []string{ann.String(), bob.String()}, Winner: bob.String()},
		{At: 3, Users: []string{ann.String(), bob.String()}, Winner: ann.String()},
		{At: 4, Users: []string{ann.String(), bob.String()}, Winner: bob.String()},
	}}
	l.SetGameStats(stub)
	meta, _ := l.Create("FNM")
	_, annSeat, err := l.JoinAs(meta.ID, meta.InviteToken, "", DiscordIdentity{ID: "d-1", Username: "ann"}, ann)
	if err != nil {
		t.Fatalf("JoinAs ann: %v", err)
	}
	_, bobSeat, err := l.JoinAs(meta.ID, meta.InviteToken, "", DiscordIdentity{ID: "d-2", Username: "bob"}, bob)
	if err != nil {
		t.Fatalf("JoinAs bob: %v", err)
	}
	_, guest, err := l.Join(meta.ID, meta.InviteToken, "Guest")
	if err != nil {
		t.Fatalf("Join guest: %v", err)
	}
	for _, p := range []uuid.UUID{annSeat, bobSeat, guest} {
		if _, err := l.SetDeck(meta.ID, p, "Deck", botDeck(20)); err != nil {
			t.Fatalf("SetDeck: %v", err)
		}
	}
	if _, err := l.Start(meta.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(stub.asked) != 2 {
		t.Errorf("asked about %v, want the two signed-in people", stub.asked)
	}
	l.mu.Lock()
	g := l.games[meta.ID].room.Game
	l.mu.Unlock()
	if got := g.PlayerByID(annSeat).LostToSinceLastWin; len(got) != 1 || got[bobSeat] != 1 {
		t.Errorf("ann's history = %v, want 1 game lost to bob", got)
	}
	if got := g.PlayerByID(bobSeat).LostToSinceLastWin; got != nil {
		t.Errorf("bob's history = %v, want none", got)
	}
	if got := g.PlayerByID(guest).LostToSinceLastWin; got != nil {
		t.Errorf("guest's history = %v, want none", got)
	}
}
