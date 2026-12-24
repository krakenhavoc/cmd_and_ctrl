package coverage

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestExileLendsIsDeclaredByEveryCardThatLends holds
// TargetPurpose.ExileLends (#7588) to the engine's borrow: a card whose
// Static lends the activated abilities of cards in exile, and whose own row
// targets a graveyard card, declares what its exile lends.
func TestExileLendsIsDeclaredByEveryCardThatLends(t *testing.T) {
	declared := 0
	for _, s := range effects.All() {
		if !slices.ContainsFunc(s.Static, func(a game.StaticAbility) bool { return a.Borrows != nil && a.DependsOnExile }) {
			continue
		}
		check := func(p game.Purpose, stmt *game.TargetSpec) {
			for slot := range stmt.ClauseCount() {
				if !slices.Contains(stmt.Clause(slot).Zones, game.ZoneGraveyard) {
					continue
				}
				if !slices.ContainsFunc(p.Targets.List(), func(e game.TargetPurpose) bool { return e.Slot == slot && e.ExileLends != nil }) {
					t.Errorf("%s exiles a graveyard card that lends its abilities, and declares no ExileLends on slot %d", s.Name, slot)
					continue
				}
				declared++
			}
		}
		for _, a := range s.Activated {
			check(a.Purpose, a.Targets)
		}
		for _, tr := range s.Triggered {
			check(tr.Purpose, tr.Targets)
		}
	}
	if declared < 6 {
		t.Fatalf("%d cards declare ExileLends, want at least 6: the guard reads too little", declared)
	}
}
