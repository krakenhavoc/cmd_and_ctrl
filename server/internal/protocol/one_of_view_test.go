package protocol

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7554: "gains your choice of" keywords ride a row's own pump and a target
// entry's as `one_of`.
func TestOneOfRidesThePump(t *testing.T) {
	pump := &game.Pump{OneOf: []string{"reach", "haste"}}
	raw, err := json.Marshal(viewOfPurpose(game.Purpose{Pump: pump, Targets: game.ForTargets(
		game.TargetPurpose{UntilEndOfTurn: game.TargetBenefit, Pump: pump})}))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"pump":{"one_of":["reach","haste"]},"targets":[{"slot":0,"until_end_of_turn":"benefit","pump":{"one_of":["reach","haste"]}}]}`
	if string(raw) != want {
		t.Errorf("wire = %s, want %s", raw, want)
	}
}
