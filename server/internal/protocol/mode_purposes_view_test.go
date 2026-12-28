package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A modal trigger on the stack says what each chosen mode does (#9690), in
// the order a target's mode counts in. A spell's card lists its own modes.
func TestTriggeredItemCarriesModePurposes(t *testing.T) {
	spec := &game.ModeSpec{Options: []game.ModeOption{
		{Label: "Return target spell to its owner's hand."},
		{Label: "Return target nonland permanent to its owner's hand.", Purpose: game.Purpose{RemovesByBounce: true}},
	}}
	view := func(kind game.StackItemKind, modes ...int) StackItemView {
		it := &game.StackItem{ID: uuid.New(), Kind: kind, Controller: uuid.New(), Owner: uuid.New(), SourceCardID: uuid.New(), Modes: modes}
		it.SetModeSpecForTest(spec)
		return viewOfStackItem(it)
	}
	v := view(game.StackItemTriggered, 1, 0)
	if len(v.ModePurposes) != 2 || v.ModePurposes[0] == nil || !v.ModePurposes[0].RemovesByBounce || v.ModePurposes[1] != nil {
		t.Errorf("modes 1, 0: %+v, want the bounce, then nothing", v.ModePurposes)
	}
	b, err := json.Marshal(v)
	if err != nil || !strings.Contains(string(b), `"mode_purposes":[{"removes_by_bounce":true},null]`) {
		t.Errorf("on the wire: %s, error %v", b, err)
	}
	if v := view(game.StackItemTriggered, 0); v.ModePurposes != nil {
		t.Errorf("a mode that declares nothing: %+v, want none", v.ModePurposes)
	}
	if v := view(game.StackItemSpell, 1); v.ModePurposes != nil {
		t.Errorf("a spell: %+v, want none", v.ModePurposes)
	}
}
