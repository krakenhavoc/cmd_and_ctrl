package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Psychic Venom — Enchantment — Aura {1}{U} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant land
//	 Whenever enchanted land becomes tapped, this Aura deals 2 damage to that
//	 land's controller."
//
// Spreading Algae's tap trigger (a tap, or an attack that taps it) with
// damage to the land's controller as it is now.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a60422e8-f2f4-4c37-a0f4-eedad27eb08c",
		Name:         "Psychic Venom",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, effects.EnchantedPermanentBecameTapped,
				"Psychic Venom — 2 damage to that land's controller", effects.EnchantedPermanentsControllerTakesDamage(2)),
		},
	})
}
