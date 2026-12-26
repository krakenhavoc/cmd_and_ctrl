package lobby

// seat_swap_test.go: #8521 (ADR 0248), POST /games/{id}/seats/swap
// and the Two-Headed Giant option's lobby half.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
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
