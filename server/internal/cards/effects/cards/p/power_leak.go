package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Power Leak — Enchantment — Aura {1}{U} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant enchantment
//	 At the beginning of the upkeep of enchanted enchantment's controller,
//	 that player may pay any amount of mana. This Aura deals 2 damage to that
//	 player. Prevent X of that damage, where X is the amount of mana that
//	 player paid this way."
//
// Errant Minion's upkeep payment, at the controller of the enchanted
// enchantment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc2f0000-870b-487f-9623-618fc8eb9765",
		Name:         "Power Leak",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Enchantment()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				"Power Leak — that player may pay any amount of mana; this Aura deals 2 damage to them, X prevented",
				effects.PowerLeakPayment),
		},
	})
}
