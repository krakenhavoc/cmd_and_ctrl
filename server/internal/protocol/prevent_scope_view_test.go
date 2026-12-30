package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #10231: a `prevent` answer's scope is on the wire, so the bot can tell
// Riot Control ("prevent all damage that would be dealt to you this
// turn") from Holy Day (combat damage only). Neither field prices the
// purpose by itself.
func TestPreventScopeIsOnTheWire(t *testing.T) {
	riot := viewOfPurpose(game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true})
	holy := viewOfPurpose(game.Purpose{Answers: game.AnswerPrevent, PreventsCombatDamageOnly: true})
	if riot == nil || !riot.PreventsOnlyDamageToYou || riot.PreventsCombatDamageOnly {
		t.Errorf("Riot Control's view: %+v", riot)
	}
	if holy == nil || holy.PreventsOnlyDamageToYou || !holy.PreventsCombatDamageOnly {
		t.Errorf("Holy Day's view: %+v", holy)
	}
	raw, err := json.Marshal(riot)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"prevents_only_damage_to_you":true`) {
		t.Errorf("Riot Control's purpose JSON: %s", raw)
	}
	if riot.Priced() || holy.Priced() {
		t.Error("a prevent answer's scope alone prices the purpose")
	}
}
