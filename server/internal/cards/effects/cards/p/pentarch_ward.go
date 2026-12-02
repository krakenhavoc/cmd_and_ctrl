package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pentarch Ward — Enchantment — Aura {2}{W} (Time Spiral, #5596):
//
//	"Enchant creature
//	 As this Aura enters, choose a color.
//	 When this Aura enters, draw a card.
//	 Enchanted creature has protection from the chosen color. This effect
//	 doesn't remove this Aura."
//
// Flickering Ward's as-enters choice and protection (CR 702.16n: a white Aura
// that chose white is not removed by its own protection, though a second
// instance of protection from white would remove it), with Azorius Herald's
// enters trigger drawing a card.
//
// No simplification.
func init() {
	const name = "Pentarch Ward"
	effects.Register(effects.Spec{
		OracleID:     "70d39ca3-1bbd-47ec-8723-2abe35b6dc51",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForProtection, name),
		Static:       []game.StaticAbility{effects.ProtectionFromChosenColorSparingThisAura()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Pentarch Ward — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
