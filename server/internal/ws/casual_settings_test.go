package ws

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The WebSocket settings action never turns the Casual option off in
// the lobby (seam S7-32): it has no seat list to ask whether a seated
// deck needs it. Turning it on, and echoing the value it has, are fine.
func TestSettingsActionNeverTurnsCasualOff(t *testing.T) {
	plain := game.DefaultTableSettings()
	casual := plain
	casual.Casual = true

	action := func(params string) actions.Action {
		return actions.Action{Type: actions.TypeSetTableSettings, Params: json.RawMessage(params)}
	}
	cases := []struct {
		name    string
		current game.TableSettings
		params  string
		want    bool
	}{
		{"not named", casual, `{"undo_limit":3}`, false},
		{"on at a plain table", plain, `{"casual":true}`, false},
		{"off at a plain table", plain, `{"casual":false}`, false},
		{"on at a casual table", casual, `{"casual":true,"undo_limit":2}`, false},
		{"off at a casual table", casual, `{"casual":false}`, true},
		{"unparseable is left to Dispatch", casual, `{"casual":7}`, false},
	}
	for _, tc := range cases {
		if got := turnsOffCasual(tc.current, action(tc.params)); got != tc.want {
			t.Errorf("%s: turnsOffCasual = %v, want %v", tc.name, got, tc.want)
		}
	}
	other := actions.Action{Type: actions.TypeSetUndoLimit, Params: json.RawMessage(`{"casual":false}`)}
	if turnsOffCasual(casual, other) {
		t.Error("an action that is not set_table_settings was read as turning Casual off")
	}
}
