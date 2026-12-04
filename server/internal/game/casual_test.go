package game

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// casual_test.go covers seam S7-32: the "Casual: any card" table option
// (casual.go). The engine holds it, logs it, locks it at Start and keeps
// it across a snapshot; the deck check that reads it is deck.ValidateAt.

func TestCasualIsOffByDefaultAndAbsentFromTheSnapshot(t *testing.T) {
	g := NewGame()
	if g.Settings.Casual {
		t.Fatal("a new table is Casual; the option is off by default")
	}
	raw, err := json.Marshal(g.Settings)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "casual") {
		t.Errorf("a table without the option writes it: %s", raw)
	}
}

func TestCasualChangesInTheLobbyAndIsLoggedOnce(t *testing.T) {
	g := newLobbyGame(t, 2)
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("turning Casual on in the lobby: %v", err)
	}
	if !g.Settings.Casual {
		t.Fatal("Casual not set")
	}
	evs := settingsEvents(g)
	if len(evs) != 1 || evs[0].Label != SettingCasual || evs[0].SettingOld != "false" || evs[0].SettingNew != "true" {
		t.Fatalf("settings events = %+v, want one casual false→true", evs)
	}
	// The same value again is no change and logs nothing.
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("re-sending Casual: %v", err)
	}
	if n := len(settingsEvents(g)); n != 1 {
		t.Errorf("a no-op patch logged: %d events", n)
	}
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &off}); err != nil {
		t.Fatalf("turning Casual off in the lobby: %v", err)
	}
	if g.Settings.Casual {
		t.Error("Casual still on")
	}
}

func TestCasualIsLockedOnceTheGameStarts(t *testing.T) {
	g := newLobbyGame(t, 2)
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	startLobbyGame(t, g)
	off := false
	err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &off, UndoLimit: intPtr(4)})
	if !errors.Is(err, ErrCasualLocked) {
		t.Fatalf("Casual change after Start = %v, want ErrCasualLocked", err)
	}
	if !g.Settings.Casual || g.Settings.UndoLimit == 4 {
		t.Errorf("a refused patch applied something: %+v", g.Settings)
	}
	// Re-sending the current value is not a change, so a client can
	// post back the whole settings object mid-game.
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on}); err != nil {
		t.Errorf("unchanged Casual after Start = %v, want nil", err)
	}
	// And a table that started without it cannot gain it.
	g2 := newLobbyGame(t, 2)
	startLobbyGame(t, g2)
	if err := g2.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on}); !errors.Is(err, ErrCasualLocked) {
		t.Errorf("turning Casual on after Start = %v, want ErrCasualLocked", err)
	}
}

func TestCasualSurvivesSnapshotRoundTrip(t *testing.T) {
	g := newRestorableGame(t)
	g.Settings.Casual = true
	_, restored := roundTrip(t, g)
	if !restored.Settings.Casual {
		t.Fatal("Casual lost on restore")
	}
	if restored.Settings != g.Settings {
		t.Errorf("restored settings = %+v, want %+v", restored.Settings, g.Settings)
	}
}

func TestCasualPatchReadsItsWireName(t *testing.T) {
	var p SettingsPatch
	if err := json.Unmarshal([]byte(`{"casual":true}`), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if p.Casual == nil || !*p.Casual {
		t.Fatalf("casual not read: %+v", p)
	}
}
