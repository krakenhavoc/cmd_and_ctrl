package coverage

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestEachDrawStepRowsMatchThePrintedCard: a card declares each_draw_step
// exactly when it prints that every player draws one additional card in
// their draw step (#7717), and while_untapped exactly when it prints
// Howling Mine's condition. A card that prints more than that (Anvil of
// Bogardan's discard, Academy Loremaster's choice) or another number (Font
// of Mythos) declares nothing.
func TestEachDrawStepRowsMatchThePrintedCard(t *testing.T) {
	const (
		plain    = "At the beginning of each player's draw step, that player draws an additional card."
		untapped = "At the beginning of each player's draw step, if this artifact is untapped, that player draws an additional card."
	)
	fx := loadOracleFixture(t)
	found := 0
	for _, spec := range effects.All() {
		var got []game.Purpose
		for _, tr := range spec.Triggered {
			if tr.Purpose.Fires == game.FiresEachDrawStep {
				got = append(got, tr.Purpose)
			}
		}
		var want []game.Purpose
		if card, ok := fx[spec.OracleID]; ok {
			for _, f := range card.AllFaces() {
				for _, line := range strings.Split(f.Text, "\n") {
					switch strings.TrimSpace(line) {
					case plain:
						want = append(want, game.Purpose{Fires: game.FiresEachDrawStep, Draws: 1})
					case untapped:
						want = append(want, game.Purpose{Fires: game.FiresEachDrawStep, Draws: 1, WhileUntapped: true})
					}
				}
			}
		}
		if len(got) != len(want) || (len(want) > 0 && got[0] != want[0]) {
			t.Errorf("%s declares %+v, want %+v", spec.Name, got, want)
		}
		found += len(want)
	}
	if found != 6 {
		t.Errorf("%d cards print the trigger, want 6", found)
	}
}
