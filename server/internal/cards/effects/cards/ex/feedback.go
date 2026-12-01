package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feedback — Enchantment — Aura {2}{U} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant enchantment
//	 At the beginning of the upkeep of enchanted enchantment's controller, this Aura deals 1 damage
//	 to that player."
//
// Cursed Land's trigger on an enchantment: the upkeep is that of whoever controls the enchanted
// permanent now.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2ff92886-5c17-47a4-a02b-a97432d9203e",
		Name:         "Feedback",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Enchantment()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered:    []game.TriggeredAbility{effects.S82OldB895EnchantedControllerUpkeepDamage("Feedback", 1)},
	})
}
