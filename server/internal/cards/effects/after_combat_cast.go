package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CastOnlyAfterCombat is the CastCondition of "Cast this spell only after
// combat" (Jabari's Influence, Glyph of Reincarnation): the postcombat main
// phase and the end step.
func CastOnlyAfterCombat(g *game.Game, _ uuid.UUID, _ game.Card) bool {
	switch g.Turn.Step {
	case game.StepPostcombatMain, game.StepEnd:
		return true
	}
	return false
}
