package lobby

// star_test.go: #8524 (ADR 0252), the Star option's lobby half.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ADR 0252 §1: POST /games with the option makes a table with it on,
// five seats wide, and the settings and the meta say so.
func TestStarCreatesAFiveSeatTable(t *testing.T) {
	if !starOffered {
		t.Skip("not offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "star", Star: true})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /games with star: status %d, want 201", resp.StatusCode)
	}
	var meta GameMeta
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if !meta.Star || meta.MaxSeats != game.StarSeats {
		t.Fatalf("the create response's meta has star %v, max_seats %d", meta.Star, meta.MaxSeats)
	}
	ts, err := s.l.Settings(meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !ts.Star || ts.SeatCap() != game.StarSeats {
		t.Fatalf("the table's settings: star %v, seat cap %d", ts.Star, ts.SeatCap())
	}
	got := mustGet(t, s.l, meta.ID)
	if !got.Star || got.MaxSeats != game.StarSeats {
		t.Fatalf("GameMeta star=%v max_seats=%d", got.Star, got.MaxSeats)
	}
}

// ADR 0252 §1: Star beside Emperor is refused and leaves no table.
func TestStarWithEmperorIsRefused(t *testing.T) {
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	before := len(s.l.List())
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "both", Emperor: true, Star: true})
	defer resp.Body.Close()
	if resp.StatusCode < 400 {
		t.Fatalf("status %d, want a refusal", resp.StatusCode)
	}
	if after := len(s.l.List()); after != before {
		t.Fatalf("a refused create left a table: %d → %d", before, after)
	}
}

func TestClientConfigReportsStarOffer(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := clientConfig(Config{}, rec, httptest.NewRequest(http.MethodGet, "/config", nil)); err != nil {
		t.Fatal(err)
	}
	var body clientConfigResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Features.Star != starOffered {
		t.Fatalf("star = %v, want %v", body.Features.Star, starOffered)
	}
}

// ADR 0252: the engine's Star refusals reach the client as the status
// its controls expect.
func TestStarErrorStatuses(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{game.ErrStarNotOffered, http.StatusBadRequest},
		{game.ErrStarFormat, http.StatusBadRequest},
		{game.ErrStarLocked, http.StatusUnprocessableEntity},
		{game.ErrStarSeats, http.StatusConflict},
		{game.ErrStarVariant, http.StatusConflict},
	} {
		rec := httptest.NewRecorder()
		writeLobbyError(rec, tc.err)
		if rec.Code != tc.want {
			t.Errorf("%v: status %d, want %d", tc.err, rec.Code, tc.want)
		}
	}
}
