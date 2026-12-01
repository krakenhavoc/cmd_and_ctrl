package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Shrine — Enchantment — Aura {1}{R}{R} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant land
//	 As long as enchanted land is a basic Mountain, Goblin creatures get +1/+0.
//	 When this Aura leaves the battlefield, it deals 1 damage to each Goblin creature."
//
// The bonus is Goblin Caves' with +1/+0. The leaves-the-battlefield trigger is any exit, and the Aura
// is the damage source as it last existed (CR 608.2h); the damage goes to every Goblin creature on the
// battlefield, whoever controls it, as one event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5e35df8a-2404-4b3b-888a-25d663bd4383",
		Name:         "Goblin Shrine",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.OldB860GoblinsGetWhileEnchantingABasicMountain(1, 0, "As long as enchanted land is a basic Mountain, Goblin creatures get +1/+0."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisLeaves("Goblin Shrine — it deals 1 damage to each Goblin creature", func(g *game.Game, item *game.StackItem) error {
				return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.Subtype("Goblin")), 1)
			}),
		},
	})
}
