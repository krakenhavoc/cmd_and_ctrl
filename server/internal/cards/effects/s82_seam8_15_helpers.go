package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_15_helpers.go — shared shapes of the S8-15 cards (#6479).

// AnyNumberOfOtherCreaturesYouControl is ChoosePermanents.Candidates for
// "you may sacrifice any number of other creatures": every creature the
// chooser controls but `self`, zero or more of them (Kylox, Visionary
// Inventor; Groaaaaag, Hungry Monster).
func AnyNumberOfOtherCreaturesYouControl(self uuid.UUID) func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	return func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
		var out []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == of && c.InstanceID != self && c.IsCreature() {
				out = append(out, c.InstanceID)
			}
		}
		return out, 0, 0
	}
}
