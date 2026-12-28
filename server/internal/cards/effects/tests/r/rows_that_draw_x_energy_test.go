package testsr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// rows_that_draw_x_energy_test.go — #8946: an activated row that pays X
// energy to "Draw X cards." declares DrawsIsX, so the bot prices the X it
// announces as cards (Sphinx of the Revelation drew 19 into an empty hand
// at a flat price and discarded 10).
func TestEnergyXDrawRowsDeclareDrawsIsX(t *testing.T) {
	n := 0
	for _, s := range effects.All() {
		for _, a := range s.Activated {
			if !a.Cost.EnergyX || !strings.Contains(a.Label, ": Draw X cards.") {
				continue
			}
			n++
			if !a.Purpose.DrawsIsX || a.Purpose.Draws != 0 {
				t.Errorf("%s: %q declares DrawsIsX %v, Draws %d; want DrawsIsX and no printed number", s.Name, a.Label, a.Purpose.DrawsIsX, a.Purpose.Draws)
			}
		}
	}
	if n == 0 {
		t.Fatal("no Pay X {E} draw row in the catalog; Sphinx of the Revelation should be one")
	}
}
