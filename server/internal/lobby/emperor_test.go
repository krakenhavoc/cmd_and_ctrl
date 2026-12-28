package lobby

// emperor_test.go: #8523 (ADR 0250), the Emperor option's lobby half.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// ADR 0250 §7: until the board draws six seats the option is not offered:
// POST /games refuses it with 400 and makes no table, PATCH settings
// refuses it, and GET /config says so.
func TestEmperorNotOfferedYet(t *testing.T) {
	if emperorOffered {
		t.Skip("offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	before := len(s.l.List())
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "empire", Emperor: true})
	s.wantStatus(t, resp, http.StatusBadRequest)
	if after := len(s.l.List()); after != before {
		t.Fatalf("a refused create left a table: %d → %d", before, after)
	}
	meta, err := s.l.Create("empire")
	if err != nil {
		t.Fatal(err)
	}
	on := true
	if _, err := s.l.UpdateSettings(meta.ID, uuid.Nil, game.SettingsPatch{Emperor: &on}); err != game.ErrEmperorNotOffered {
		t.Fatalf("UpdateSettings(emperor) = %v, want ErrEmperorNotOffered", err)
	}
}

// #8605: once offered, POST /games with the option makes a table with it
// on, six seats wide, and the settings say so.
func TestEmperorOfferedCreatesTheTable(t *testing.T) {
	if !emperorOffered {
		t.Skip("not offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "empire", Emperor: true})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /games with emperor: status %d, want 201", resp.StatusCode)
	}
	var meta GameMeta
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if !meta.Emperor || meta.MaxSeats != game.EmperorSeats {
		t.Fatalf("the create response's meta has emperor %v, max_seats %d", meta.Emperor, meta.MaxSeats)
	}
	ts, err := s.l.Settings(meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !ts.Emperor {
		t.Fatal("the table's settings have emperor off")
	}
}

// ADR 0250 §12: the engine plays CR 809.6's larger teams, but the lobby
// offers only two teams of three until the board draws more than five
// opponents and ADR 0148 weighs a larger table. The default layout named
// outright is still accepted.
func TestEmperorLargerTeamsNotOfferedYet(t *testing.T) {
	if game.EmperorLayoutOffered {
		t.Skip("offered on this server")
	}
	s := newSeatRemoveStack(t)
	meta, err := s.l.Create("empire")
	if err != nil {
		t.Fatal(err)
	}
	on := true
	for _, patch := range []game.SettingsPatch{
		{Emperor: &on, EmperorTeamSize: new(4)},
		{Emperor: &on, EmperorTeams: new(3)},
	} {
		if _, err := s.l.UpdateSettings(meta.ID, uuid.Nil, patch); err != game.ErrEmperorLayoutNotOffered {
			t.Errorf("UpdateSettings(%+v) = %v, want ErrEmperorLayoutNotOffered", patch, err)
		}
	}
	if !emperorOffered {
		return
	}
	if _, err := s.l.UpdateSettings(meta.ID, uuid.Nil, game.SettingsPatch{Emperor: &on, EmperorTeamSize: new(3), EmperorTeams: new(2)}); err != nil {
		t.Errorf("the default layout named outright: %v", err)
	}
}

func TestClientConfigReportsEmperorOffer(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := clientConfig(Config{}, rec, httptest.NewRequest(http.MethodGet, "/config", nil)); err != nil {
		t.Fatal(err)
	}
	var body clientConfigResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Features.Emperor != emperorOffered {
		t.Fatalf("emperor = %v, want %v", body.Features.Emperor, emperorOffered)
	}
}

// ADR 0250: the engine's Emperor refusals reach the client as the status
// its controls expect.
func TestEmperorErrorStatuses(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{game.ErrEmperorNotOffered, http.StatusBadRequest},
		{game.ErrEmperorFormat, http.StatusBadRequest},
		{game.ErrEmperorLayout, http.StatusBadRequest},
		{game.ErrEmperorLayoutNotOffered, http.StatusBadRequest},
		{game.ErrEmperorLocked, http.StatusUnprocessableEntity},
		{game.ErrEmperorSeats, http.StatusConflict},
		{game.ErrEmperorVariant, http.StatusConflict},
	} {
		rec := httptest.NewRecorder()
		writeLobbyError(rec, tc.err)
		if rec.Code != tc.want {
			t.Errorf("%v: status %d, want %d", tc.err, rec.Code, tc.want)
		}
	}
}

// The lobby's GameMeta caches the engine's Emperor setting and its six
// seats, so the list pairs the seats into teams of three and the join
// page counts six chairs. The option is turned on in the engine directly
// while the lobby refuses it (ADR 0250 §7).
func TestGameMetaCachesEmperor(t *testing.T) {
	l := NewLobby(ws.NewRoomManager(quietLogger(), ""))
	meta, err := l.Create("empire")
	if err != nil {
		t.Fatal(err)
	}
	on := true
	l.mu.Lock()
	g := l.games[meta.ID].room.Game
	l.mu.Unlock()
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatal(err)
	}
	away := 5
	if _, err := l.UpdateSettings(meta.ID, uuid.Nil, game.SettingsPatch{AwayAfter: &away}); err != nil {
		t.Fatal(err)
	}
	got := mustGet(t, l, meta.ID)
	if !got.Emperor || got.MaxSeats != game.EmperorSeats {
		t.Fatalf("GameMeta emperor=%v max_seats=%d, want true and %d", got.Emperor, got.MaxSeats, game.EmperorSeats)
	}
	if n := g.SeatCap(); n != game.EmperorSeats {
		t.Fatalf("the table seats %d, want %d", n, game.EmperorSeats)
	}
}

// #9491 (ADR 0250 §12): the larger layouts are offered, on a Casual table
// only (the owner's decision of 2026-12-27). POST /games with Casual and a
// layout makes the table at its full size; without Casual it is refused
// with 400 and leaves no table. GET /config reports the offer.
func TestEmperorLargerTeamsOfferedOnCasual(t *testing.T) {
	if !emperorOffered || !game.EmperorLayoutOffered {
		t.Skip("not offered on this server")
	}
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	for _, tc := range []struct {
		size, teams, seats int
	}{
		{4, 2, 8},
		{3, 3, 9},
		{5, 2, 10},
	} {
		resp := postJSON(t, s.srv, "/games", tok, createGameRequest{
			Name: "empire", Emperor: true, Casual: true, EmperorTeamSize: tc.size, EmperorTeams: tc.teams,
		})
		if resp.StatusCode != http.StatusCreated {
			resp.Body.Close()
			t.Fatalf("POST /games with %d teams of %d on Casual: status %d, want 201", tc.teams, tc.size, resp.StatusCode)
		}
		var meta GameMeta
		if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if !meta.Emperor || meta.MaxSeats != tc.seats {
			t.Errorf("%d teams of %d: emperor %v, max_seats %d, want %d", tc.teams, tc.size, meta.Emperor, meta.MaxSeats, tc.seats)
		}
		ts, err := s.l.Settings(meta.ID)
		if err != nil {
			t.Fatal(err)
		}
		if ts.EffectiveEmperorTeamSize() != tc.size || ts.EffectiveEmperorTeams() != tc.teams || !ts.Casual {
			t.Errorf("%d teams of %d: the table's settings are %+v", tc.teams, tc.size, ts)
		}
	}

	before := len(s.l.List())
	resp := postJSON(t, s.srv, "/games", tok, createGameRequest{Name: "empire", Emperor: true, EmperorTeamSize: 4})
	s.wantStatus(t, resp, http.StatusBadRequest)
	if after := len(s.l.List()); after != before {
		t.Fatalf("a refused create left a table: %d → %d", before, after)
	}

	rec := httptest.NewRecorder()
	if err := clientConfig(Config{}, rec, httptest.NewRequest(http.MethodGet, "/config", nil)); err != nil {
		t.Fatal(err)
	}
	var body clientConfigResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Features.EmperorLayout {
		t.Fatal("GET /config: emperor_layout is false")
	}
}
