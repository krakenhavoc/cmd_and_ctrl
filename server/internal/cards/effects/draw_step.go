package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// draw_step.go — the shared shape of "you draw a card during each
// opponent's draw step" (Teferi, Who Slows the Sunset's emblem,
// #1315). See game/draw_step.go for why this is a permission on a
// turn-based action rather than a triggered ability, and Spec.DrawStep
// / EmblemSpec.DrawStep for what the difference buys.

// DrawDuringEachOpponentsDrawStep builds the permission for "you draw a card
// during each opponent's draw step": the source's controller draws n cards.
// A teammate is not an opponent (CR 102.3), and the active player already
// draws their own card by CR 504.1.
func DrawDuringEachOpponentsDrawStep(label string, n int) game.DrawStepPermission {
	return game.DrawStepPermission{
		Label:     label,
		AppliesTo: duringAnOpponentsStep,
		Drawer: func(_ *game.Game, source *game.Card) uuid.UUID {
			return source.Controller
		},
		N: n,
	}
}
