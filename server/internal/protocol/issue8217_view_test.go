package protocol

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8217: a damage doubler's purpose and the chosen player reach the wire
// under their documented names; the purpose is no priced amount.
func TestIssue8217DamageDoublerOnTheWire(t *testing.T) {
	v := viewOfPurpose(game.Purpose{DoublesDamageToChosen: true})
	if raw, err := json.Marshal(v); err != nil || string(raw) != `{"doubles_damage_to_chosen":true}` {
		t.Errorf("the doubler is %s (%v)", raw, err)
	}
	if v.Priced() {
		t.Error("doubles_damage_to_chosen reads as a priced amount")
	}
	if got := chosenPlayerID(uuid.Nil); got != "" {
		t.Errorf("no chosen player reads %q", got)
	}
	id := uuid.New()
	if got := chosenPlayerID(id); got != id.String() {
		t.Errorf("the chosen player reads %q, want %q", got, id)
	}
	raw, _ := json.Marshal(CardView{ChosenPlayerID: id.String()})
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if m["chosen_player_id"] != id.String() {
		t.Errorf("CardView carries %v, want chosen_player_id %s", m["chosen_player_id"], id)
	}
}
