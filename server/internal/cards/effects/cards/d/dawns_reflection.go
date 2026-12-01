package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dawn's Reflection — Enchantment — Aura {3}{G} (Commander 2018, S82 older-set gap c008, #5526):
//
//	"Enchant land
//	 Whenever enchanted land is tapped for mana, its controller adds an
//	 additional two mana in any combination of colors."
//
// Wild Growth's attached-land mana trigger with two mana in any combination of
// colours as its output (AuraAddsAnyCombinationWhenLandTapped). It is a triggered
// mana ability (CR 605.1b) and so uses no stack; the attachment is re-read on every
// production, so moving or destroying the Aura moves or stops the trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "362b7838-3b70-4a00-8c26-1c8b8a3b6acf",
		Name:         "Dawn's Reflection",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		ManaTriggers: []game.ManaTrigger{effects.AuraAddsAnyCombinationWhenLandTapped("Dawn's Reflection", 2)},
	})
}
