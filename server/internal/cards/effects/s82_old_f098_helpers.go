package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DamageThenBoonNotingExcess is the resolution of "This sorcery deals N damage
// to target creature or planeswalker. If excess damage was dealt this way, note
// that excess damage, then you get a one-time boon" (Mephit's Enthusiasm,
// Molten Impact; S82 GAP7): the damage, then the boon carrying the excess (CR
// 120.10) as its noted number, and no boon when there was none. A target that
// is illegal on resolution does nothing (CR 608.2b).
func DamageThenBoonNotingExcess(amount int) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		t, ok := ctx.ClauseTarget(0)
		if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
			return nil
		}
		excess, err := S82MomB12DealDamageWithExcess(ctx, t.ID, amount)
		if err != nil || excess <= 0 {
			return err
		}
		return ctx.Game.CreateEmblemWithNumberForEffect(ctx.Controller(), item.SourceCardID, excess)
	}
}
