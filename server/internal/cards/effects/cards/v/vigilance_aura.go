package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vigilance — Enchantment — Aura {W} (Champions of Kamigawa, #5603):
// "Enchant creature. Enchanted creature has vigilance."
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70570170-be76-4c56-9151-c4b6e253f462",
		Name:         "Vigilance",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("vigilance")},
	})
}
