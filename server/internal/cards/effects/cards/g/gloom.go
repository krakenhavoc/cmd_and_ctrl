package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gloom — Enchantment {2}{B} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"White spells cost {3} more to cast.
//	 Activated abilities of white enchantments cost {3} more to activate."
//
// Chill's spell tax on white spells, whoever casts them, and an
// activation-scoped increase (Suppression Field's shape) over every ability
// of a white enchantment permanent (CR 601.2f, 602.2b). The ability's source
// is read through the layers: it must be on the battlefield and be both an
// enchantment and white. Mana abilities are activated abilities too, so they
// are taxed as well.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d022f53-b1fb-4071-afcc-0af3214fe604",
		Name:         "Gloom",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsMore(3, "White spells cost {3} more to cast.", effects.ColoredSpell("W")),
			effects.ActivationCostsMore(3, "Activated abilities of white enchantments cost {3} more to activate.",
				func(q game.CostQuery) bool {
					return q.Ability != nil && q.Card.IsEnchantment() && q.Card.HasColor(q.Source.TextColor("W")) &&
						q.Game.Battlefield.Contains(q.Card.InstanceID)
				}),
		},
	})
}
