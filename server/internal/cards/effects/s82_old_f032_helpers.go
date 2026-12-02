package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_f032_helpers.go — helpers for gap7 batch f032 (#6479).

// TwoOrMoreTappedCreatures is the intervening "if you control two or more
// tapped creatures" (Current Curriculum, Thendar, the Overminer), read as the
// ability triggers and again as it resolves (CR 603.4).
func TwoOrMoreTappedCreatures(ctx *Context) bool {
	return CountControlled(ctx.Game, ctx.Controller(), func(c game.Card) bool { return c.IsCreature() && c.Tapped }) >= 2
}
