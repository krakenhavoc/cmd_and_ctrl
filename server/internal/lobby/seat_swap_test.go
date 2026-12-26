package lobby

// seat_swap_test.go: #8521 (ADR 0248), POST /games/{id}/seats/swap
// and the Two-Headed Giant option's lobby half.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

func (s *seatRemoveStack) swap(t *testing.T, gameID, a, b uuid.UUID, token string) *http.Response {
	t.Helper()
	return postJSON(t, s.srv, "/games/"+gameID.String()+"/seats/swap", token,
		swapSeatsRequest{A: a.String(), B: b.String()})
}

// seatOrder is the table's seats as the lobby lists them and as the
// engine holds them; a swap must move both.
func (s *seatRemoveStack) seatOrder(t *testing.T, id uuid.UUID) (lobbySeats, engineSeats []uuid.UUID) {
	t.Helper()
	for i, seat := range mustGet(t, s.l, id).Players {
		if seat.Seat != i {
			t.Fatalf("lobby seat %d numbered %d", i, seat.Seat)
		}
		lobbySeats = append(lobbySeats, seat.PlayerID)
	}
	s.l.mu.Lock()
	g := s.l.games[id].room.Game
	s.l.mu.Unlock()
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			if p.Seat != i {
				t.Errorf("engine seat %d numbered %d", i, p.Seat)
			}
			engineSeats = append(engineSeats, p.ID)
		}
	})
	return lobbySeats, engineSeats
}

func TestSwapSeatsMovesTheLobbyAndTheEngine(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, bob := s.table(t)
	carol := joinAs(t, s.srv, meta, "Carol")

	// The host puts Carol beside Alice: seats 0 and 1 are one team.
	s.wantStatus(t, s.swap(t, meta.ID, bob.PlayerID, carol.PlayerID, alice.Token), http.StatusOK)
	lobbySeats, engineSeats := s.seatOrder(t, meta.ID)
	want := []uuid.UUID{alice.PlayerID, carol.PlayerID, bob.PlayerID}
	for i := range want {
		if lobbySeats[i] != want[i] || engineSeats[i] != want[i] {
			t.Fatalf("seat %d: lobby %v engine %v, want %v", i, lobbySeats[i], engineSeats[i], want[i])
		}
	}
}

func TestSwapSeatsAuthAndRefusals(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, bob := s.table(t)
	carol := joinAs(t, s.srv, meta, "Carol")

	// Anonymous: 401. A player who is not the host: 403.
	s.wantStatus(t, s.swap(t, meta.ID, alice.PlayerID, bob.PlayerID, ""), http.StatusUnauthorized)
	s.wantStatus(t, s.swap(t, meta.ID, alice.PlayerID, bob.PlayerID, carol.Token), http.StatusForbidden)
	// A player with no seat here: 422, and nothing moved.
	s.wantStatus(t, s.swap(t, meta.ID, alice.PlayerID, uuid.New(), alice.Token), http.StatusUnprocessableEntity)
	// A body that is not two player ids: 400.
	resp := postJSON(t, s.srv, "/games/"+meta.ID.String()+"/seats/swap", alice.Token, map[string]string{"a": "x"})
	s.wantStatus(t, resp, http.StatusBadRequest)
	// The admin may.
	s.wantStatus(t, s.swap(t, meta.ID, alice.PlayerID, bob.PlayerID, adminToken(t, s.srv)), http.StatusOK)
	lobbySeats, _ := s.seatOrder(t, meta.ID)
	if lobbySeats[0] != bob.PlayerID || lobbySeats[1] != alice.PlayerID || lobbySeats[2] != carol.PlayerID {
		t.Fatalf("seats after the admin's swap: %v", lobbySeats)
	}
}

// ADR 0248: until the shared team turns land the option is not
// offered: POST /games refuses it with 400 and makes no table, and
// GET /config says so.
func TestTwoHeadedGiantNotOfferedYet(t *testing.T) {
	if twoHeadedGiantOffered {
		t.Skip("offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	before := len(s.l.List())
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "giants", TwoHeadedGiant: true})
	s.wantStatus(t, resp, http.StatusBadRequest)
	if after := len(s.l.List()); after != before {
		t.Fatalf("a refused create left a table: %d → %d", before, after)
	}
}

// ADR 0248: once offered, POST /games with the option makes a table
// with it on, and the settings say so.
func TestTwoHeadedGiantOfferedCreatesTheTable(t *testing.T) {
	if !twoHeadedGiantOffered {
		t.Skip("not offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "giants", TwoHeadedGiant: true})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /games with two_headed_giant: status %d, want 201", resp.StatusCode)
	}
	var meta GameMeta
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if !meta.TwoHeadedGiant {
		t.Fatal("the create response's meta has two_headed_giant off")
	}
	ts, err := s.l.Settings(meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !ts.TwoHeadedGiant {
		t.Fatal("the table's settings have two_headed_giant off")
	}
}

func TestClientConfigReportsTwoHeadedGiantOffer(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := clientConfig(Config{}, rec, httptest.NewRequest(http.MethodGet, "/config", nil)); err != nil {
		t.Fatal(err)
	}
	var body clientConfigResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Features.TwoHeadedGiant != twoHeadedGiantOffered {
		t.Fatalf("two_headed_giant = %v, want %v", body.Features.TwoHeadedGiant, twoHeadedGiantOffered)
	}
}

// ADR 0248: the engine's Two-Headed Giant refusals reach the client as
// the status its controls expect.
func TestTwoHeadedGiantErrorStatuses(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{game.ErrTwoHeadedGiantNotOffered, http.StatusBadRequest},
		{game.ErrTwoHeadedGiantLocked, http.StatusUnprocessableEntity},
		{game.ErrTwoHeadedGiantSeats, http.StatusConflict},
		{game.ErrTwoHeadedGiantArchenemy, http.StatusConflict},
		{ErrSwapNotSeated, http.StatusUnprocessableEntity},
		{ErrNotSeatArranger, http.StatusForbidden},
	} {
		rec := httptest.NewRecorder()
		writeLobbyError(rec, tc.err)
		if rec.Code != tc.want {
			t.Errorf("%v: status %d, want %d", tc.err, rec.Code, tc.want)
		}
	}
}

// The lobby's GameMeta caches the engine's Two-Headed Giant setting, so
// the list can pair a table's seats into teams. The option is turned on
// in the engine directly while the lobby refuses it (ADR 0248 §7).
func TestGameMetaCachesTwoHeadedGiant(t *testing.T) {
	l := NewLobby(ws.NewRoomManager(quietLogger(), ""))
	meta, err := l.Create("giants")
	if err != nil {
		t.Fatal(err)
	}
	on := true
	l.mu.Lock()
	g := l.games[meta.ID].room.Game
	l.mu.Unlock()
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	away := 5
	if _, err := l.UpdateSettings(meta.ID, uuid.Nil, game.SettingsPatch{AwayAfter: &away}); err != nil {
		t.Fatal(err)
	}
	if !mustGet(t, l, meta.ID).TwoHeadedGiant {
		t.Fatal("GameMeta.TwoHeadedGiant is false after the engine turned the option on")
	}
}
