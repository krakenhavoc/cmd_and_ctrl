package protocol

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7654: a token doubling, an enters steal and a first-main trigger reach
// the wire under their documented names, and the first two are no amount.
func TestIssue7654PurposesOnTheWire(t *testing.T) {
	for _, c := range []struct {
		p    game.Purpose
		want string
	}{
		{game.Purpose{DoublesTokens: true}, `{"doubles_tokens":true}`},
		{game.Purpose{EntersSteals: "artifact", EntersStealsUpToX: true}, `{"enters_steals":"artifact","enters_steals_up_to_x":true}`},
	} {
		v := viewOfPurpose(c.p)
		if raw, err := json.Marshal(v); err != nil || string(raw) != c.want {
			t.Errorf("%+v is %s (%v), want %s", c.p, raw, err, c.want)
		}
		if v.Priced() {
			t.Errorf("%s reads as a priced amount", c.want)
		}
	}
	v := viewOfPurpose(game.Purpose{Fires: game.FiresYourFirstMain, Draws: 1, ControllerLosesLife: 2})
	if raw, _ := json.Marshal(v); string(raw) != `{"draws":1,"controller_loses_life":2,"fires":"your_first_main"}` {
		t.Errorf("a first-main row is %s", raw)
	}
}
