package legal

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #10331: with no row whose cost unattaches or blights, the expanders
// hand back the rows they were given, so the common case copies no
// ActivatedAbilityShape, and a row without an either/or cost points at
// its ability rather than copying it. Neither reads the game on that path.
func TestExpandPicksReturnTheirInputWhenNothingExpands(t *testing.T) {
	abilities := []game.ActivatedAbilityShape{
		{Label: "a", Cost: game.AbilityCost{Tap: true}},
		{Label: "b"},
		{Label: "c", Cost: game.AbilityCost{Mana: "{1}"}},
	}
	rows := expandCostBranches(abilities)
	var e enumerator
	got := e.expandBlightPicks(e.expandUnattachPicks(uuid.New(), rows))
	if len(got) != len(rows) || &got[0] != &rows[0] {
		t.Fatalf("got %d rows at %p, want the input's %d at %p", len(got), &got[0], len(rows), &rows[0])
	}
	for i := range rows {
		if rows[i].ab != &abilities[i] {
			t.Errorf("row %d copies its ability; want a pointer into the caller's slice", i)
		}
		if got[i].row != i || got[i].ab.Label != rows[i].ab.Label || got[i].unattach != nil || got[i].blight != nil {
			t.Errorf("row %d changed: %+v", i, got[i])
		}
	}
}
