package lobby

// two_headed_setup_test.go: #9355, setting up a Two-Headed Giant table.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/tablesetups"
)

// POST /games with a format that seats two, or with two team options,
// answers why and leaves no table, as for Emperor.
func TestCreateRefusesATwoHeadedGiantTableThatCannotStart(t *testing.T) {
	s := newSeatRemoveStack(t)
	tok := adminToken(t, s.srv)
	for _, tc := range []struct {
		req    createGameRequest
		status int
		says   string
	}{
		{createGameRequest{Name: "x", Format: "standard", TwoHeadedGiant: true}, http.StatusBadRequest, "two-headed giant needs a multiplayer format"},
		{createGameRequest{Name: "x", Emperor: true, TwoHeadedGiant: true}, http.StatusConflict, "emperor can't be played with"},
		{createGameRequest{Name: "x", Star: true, TwoHeadedGiant: true}, http.StatusConflict, "star can't be played with"},
	} {
		before := len(s.l.List())
		resp := postJSON(t, s.srv, "/games", tok, tc.req)
		var body struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if resp.StatusCode != tc.status || !strings.Contains(body.Error, tc.says) {
			t.Errorf("%+v: %d %q, want %d %q", tc.req, resp.StatusCode, body.Error, tc.status, tc.says)
		}
		if after := len(s.l.List()); after != before {
			t.Errorf("%+v: a refused create left a table", tc.req)
		}
	}
	rec := httptest.NewRecorder()
	writeLobbyError(rec, game.ErrTwoHeadedGiantFormat)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("ErrTwoHeadedGiantFormat is %d, want 400", rec.Code)
	}
}

// The settings answer says what the teams start at.
func TestTwoHeadedGiantSettingsSayTheTeamsLife(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, _ := s.table(t)
	path := "/games/" + meta.ID.String() + "/settings"
	life := func(patch map[string]any) any {
		t.Helper()
		resp := patchJSON(t, s.srv, path, alice.Token, patch)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("PATCH %v: %d", patch, resp.StatusCode)
		}
		var body struct {
			Settings map[string]any `json:"settings"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body.Settings["starting_life"]
	}
	if got := life(map[string]any{"two_headed_giant": true}); got != float64(30) {
		t.Errorf("starting_life %v, want 30", got)
	}
	if got := life(map[string]any{"starting_life": 40}); got != float64(40) {
		t.Errorf("a chosen 40 reads %v", got)
	}
}

// A setup remembers whether 40 was chosen; one saved before that was
// recorded starts its teams at 30, as its table did; and a setup saved at
// a free-for-all table is no choice at a ticked Two-Headed Giant one.
func TestASetupKeepsTheTeamsStartingLife(t *testing.T) {
	two := game.DefaultTableSettings()
	two.TwoHeadedGiant = true
	chosen := two
	chosen.StartingLifeChosen = true
	old := `{"undo_limit":1,"starting_life":40,"two_headed_giant":true,"format":"commander"}`
	oldFFA := `{"undo_limit":1,"starting_life":40,"two_headed_giant":false,"format":"commander"}`
	for name, tc := range map[string]struct {
		setup json.RawMessage
		tick  bool
		want  int
	}{
		"not chosen":                     {settingsJSON(t, completeSettingsPatch(two)), false, 30},
		"40 chosen":                      {settingsJSON(t, completeSettingsPatch(chosen)), false, 40},
		"saved before the choice was":    {json.RawMessage(old), false, 30},
		"old free-for-all, box ticked":   {json.RawMessage(oldFFA), true, 30},
		"free-for-all setup, box ticked": {settingsJSON(t, completeSettingsPatch(game.DefaultTableSettings())), true, 30},
	} {
		s := newTableStack(t)
		alice, aliceID := s.signIn(t, "discord-99", "Alice")
		s.putSetup(t, aliceID, tablesetups.Setup{Settings: tc.setup})
		code, out, _, raw := s.create(t, alice, createGameRequest{Name: "again", Setup: "last", TwoHeadedGiant: tc.tick})
		if code != http.StatusCreated || out.Setup == nil || !out.Setup.Settings || !out.TwoHeadedGiant {
			t.Fatalf("%s: create %d %s", name, code, raw)
		}
		g, err := s.lobby.LookupGame(out.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.TableSettingsSnapshot().EffectiveStartingLife(); got != tc.want {
			t.Errorf("%s: starts at %d, want %d", name, got, tc.want)
		}
	}
}

// The box ticked in the form wins over the last setup's team option; the
// rest of the setup still applies.
func TestTheTickedTeamOptionWinsOverTheLastSetups(t *testing.T) {
	saved := game.DefaultTableSettings()
	saved.TwoHeadedGiant, saved.UndoLimit = true, 4
	s := newTableStack(t)
	alice, aliceID := s.signIn(t, "discord-99", "Alice")
	s.putSetup(t, aliceID, tablesetups.Setup{Settings: settingsJSON(t, completeSettingsPatch(saved))})
	code, out, _, raw := s.create(t, alice, createGameRequest{Name: "again", Setup: "last", Emperor: true})
	if code != http.StatusCreated || out.Setup == nil || !out.Setup.Settings {
		t.Fatalf("create: %d %s", code, raw)
	}
	g, _ := s.lobby.LookupGame(out.ID)
	if ts := g.TableSettingsSnapshot(); !ts.Emperor || ts.TwoHeadedGiant || ts.UndoLimit != 4 || ts.EffectiveStartingLife() != 40 {
		t.Errorf("settings %+v", ts)
	}
}

// A rematch of a table whose host chose 40 starts at 40.
func TestARematchPatchKeepsAChosenFortyLife(t *testing.T) {
	on, forty := true, 40
	from, to := game.NewGame(), game.NewGame()
	for _, p := range []game.SettingsPatch{{TwoHeadedGiant: &on}, {StartingLife: &forty}} {
		if err := from.UpdateSettings(uuid.Nil, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := to.UpdateSettings(uuid.Nil, completeSettingsPatch(from.TableSettingsSnapshot())); err != nil {
		t.Fatal(err)
	}
	if got := to.TableSettingsSnapshot().EffectiveStartingLife(); got != 40 {
		t.Errorf("the rematch starts at %d, want 40", got)
	}
}

// The board post names the teams' life when it isn't the format's.
func TestLFGPostShowsTheTeamsStartingLife(t *testing.T) {
	ts := game.DefaultTableSettings()
	if got := lfgSettings(ts); len(got) != 0 {
		t.Errorf("a default table posts %v", got)
	}
	ts.TwoHeadedGiant = true
	got := lfgSettings(ts)
	if len(got) != 1 || got[0].Name != "Starting life" || got[0].Value != "30" {
		t.Errorf("a Two-Headed Giant table posts %v", got)
	}
}
