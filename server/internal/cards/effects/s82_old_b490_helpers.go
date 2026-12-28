package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b490_helpers.go — Worldwake batch 490 (S82 older sets, #5582).

// S82OldB490DamageToTargetThenReturnGrantor is "It deals N damage to any
// target. Return <the Equipment> to its owner's hand" (Razor Boomerang,
// Toralf's Hammer): "it" is the Equipment that grants the ability, so the
// Equipment deals the damage, as it last existed if it has left (CR 608.2h),
// and not the equipped creature, whatever its lifelink or colour (both cards'
// rulings). The Equipment, unattached as a cost, is returned only if it is
// still on the battlefield as the ability resolves.
func S82OldB490DamageToTargetThenReturnGrantor(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		equipment := ctx.Grantor()
		if targets := ctx.LegalTargets(); len(targets) > 0 {
			if err := (DealDamage{Source: equipment, Target: targets[0].ID, Amount: n}).Apply(ctx); err != nil {
				return err
			}
		}
		if equipment == uuid.Nil || !OnBattlefield(g, equipment) {
			return nil
		}
		return BounceToHand{Target: equipment}.Apply(ctx)
	}
}
