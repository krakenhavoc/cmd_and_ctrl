package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6611: a row that triggers when its own object dies says so on the wire.
func TestAbilityRowDiesOnTheWire(t *testing.T) {
	rows := viewOfAbilityRowList([]game.AbilityRow{
		{Kind: game.AbilityRowTriggered, Label: "Create a 1/1 Spirit", Dies: true},
		{Kind: game.AbilityRowTriggered, Label: "Search for a Plains"},
	})
	if len(rows) != 2 || !rows[0].Dies || rows[1].Dies {
		t.Fatalf("rows = %+v; want dies on the first only", rows)
	}
}
