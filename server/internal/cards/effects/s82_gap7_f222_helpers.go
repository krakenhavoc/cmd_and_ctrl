package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f222_helpers.go — shared shapes of the GAP7 Archenemy scheme
// batch f222 (ADR 0231, seam S7-19, #6479).

// F222RevealedRestToHand is "…and the rest into your hand" after a reveal whose
// lands went onto the battlefield (Your Fate Is Thrice Sealed): every card of
// the reveal still in the library goes to the hand of the player who revealed
// it. An on-disk key: never renamed, never reused.
var F222RevealedRestToHand = PutFromLibraryTail("scheme/f222-revealed-rest-to-hand",
	func(ctx *Context, res PutFromLibraryResult) error {
		ctx.Game.TakeFromLibraryToHandForEffect(res.Player, res.Rest)
		return nil
	})

// F222WhichOfYouBurnsBrightestVictims is the permanents and players "target
// opponent or planeswalker and each creature that player or that planeswalker's
// controller controls" names, as the ability resolves: the target itself, then
// every creature controlled by the player (or by the planeswalker's controller).
func F222WhichOfYouBurnsBrightestVictims(g *game.Game, target uuid.UUID) []uuid.UUID {
	owner := target
	if c, ok := g.LookupCardForEffect(target); ok {
		owner = c.Controller
	}
	out := []uuid.UUID{target}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.Controller == owner && c.InstanceID != target {
			out = append(out, c.InstanceID)
		}
	}
	return out
}
