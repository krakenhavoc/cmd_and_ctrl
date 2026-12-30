package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// target_player_mills_step_8726.go — "target player mills N cards" as a
// declared step (#8726), so a row built from it is one the trigger-order
// check can read.

// TargetPlayerMillsStep is TargetPlayerMills as a step of an effects.Do: the
// first still-legal player target mills N cards, and a target that left the
// game in response leaves nothing to do.
type TargetPlayerMillsStep struct{ N int }

func (s TargetPlayerMillsStep) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return MillCards{Player: t.ID, N: s.N}.Apply(ctx)
		}
	}
	return nil
}

// Its footprint is game.FootprintTargetPlayerMills: the chosen player's
// library and graveyard, fixed by the target as the item went on the stack.
func (s TargetPlayerMillsStep) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTargetPlayerMills, N: s.N}, s.N > 0
}
