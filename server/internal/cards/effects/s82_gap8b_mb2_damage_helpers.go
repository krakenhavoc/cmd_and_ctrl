package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DealOneDamageToTheTarget is a spell's "<this> deals 1 damage to any
// target" as it resolves (Flame Jab, Pyromancy 101): the damage goes to the
// spell's first target, and nothing happens when it has none left.
func DealOneDamageToTheTarget(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 {
		return nil
	}
	return DealDamage{
		Source: ctx.Source(),
		Target: item.Targets[0].ID,
		Amount: 1,
	}.Apply(ctx)
}
