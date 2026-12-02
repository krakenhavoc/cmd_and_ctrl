package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d132_helpers.go — shapes shared by the d132 gap batch (#5465, S82).

// ClauseTargetPlayerDraws is "target player draws N cards" for the player chosen
// in target clause `slot`: nothing happens if that player is no longer a legal
// target as the spell resolves (CR 608.2b).
func ClauseTargetPlayerDraws(ctx *Context, slot, n int) error {
	who, ok := ctx.ClauseTarget(slot)
	if !ok || who.Kind != game.TargetPlayer {
		return nil
	}
	return DrawCards{Player: who.ID, N: n}.Apply(ctx)
}
