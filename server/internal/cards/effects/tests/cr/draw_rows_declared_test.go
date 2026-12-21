package testscr

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// draw_rows_declared_test.go — #3615's third precon sweep: an activated
// row whose whole effect is "Draw a card." declares Draws, so the bot
// prices the card it draws instead of the flat ActivateBase. Arch of
// Orazca's "{5}, {T}: Draw a card." declared only `answers: value` and
// was used in no lcc-ahoy-mateys or lcc-blood-rites game of 102; Ayara,
// First of Locthwain's sacrifice row declared only `sac_outlet` and was
// never used in 7 seat-games.

// drawRow is a row whose effect, after its cost, is "Draw a card." and
// nothing more but activation restrictions.
var drawRow = regexp.MustCompile(`^[^:]+: Draw a card\.( Activate (only|no more)[^.]*\.)*$`)

func TestDrawRowsDeclareTheirDraw(t *testing.T) {
	found := 0
	check := func(where string, row effects.ActivatedAbility) {
		if !drawRow.MatchString(row.Label) || row.AnyPlayer {
			return
		}
		found++
		if row.Purpose.Draws < 1 {
			t.Errorf("%s %q declares no Draws", where, row.Label)
		}
	}
	for _, spec := range effects.All() {
		for i, row := range spec.Activated {
			check(fmt.Sprintf("%s ability %d", spec.Name, i), row)
		}
		for _, g := range spec.Grants {
			for i, row := range g.Activated {
				check(fmt.Sprintf("%s grant %q ability %d", spec.Name, g.Key, i), row)
			}
		}
	}
	if found < 100 {
		t.Errorf("found %d draw rows, want at least 100", found)
	}
}
