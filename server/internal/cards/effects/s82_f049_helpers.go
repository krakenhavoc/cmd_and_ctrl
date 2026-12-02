package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RolledASixThisTurn is "you've rolled a 6 this turn" (Eelectrocute, S82 gap
// batch f049, #6479): a die the player rolled since the turn began whose
// result, the natural roll plus the instruction's modifier (CR 706.2), is 6.
// A planar die has no number (CR 901.9d) and never counts. A pure read of the
// turn's events; the caller holds the game's lock, as every cast-zone and
// alternative-cost condition is asked.
func RolledASixThisTurn(g *game.Game, player uuid.UUID) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventRollDie && ev.PlanarFace == "" && ev.Actor == player && ev.RollResult() == 6 {
			return true
		}
	}
	return false
}

// TargetPlayerGainsXLife is "Target player gains X life" (Stream of Life, Who):
// the first target, if it is still a player, gains X (CR 608.2b).
func TargetPlayerGainsXLife(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
		return nil
	}
	return GainLife{Player: item.Targets[0].ID, Amount: ctx.X()}.Apply(ctx)
}
