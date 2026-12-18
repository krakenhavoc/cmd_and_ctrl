package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Runaway Growth — Enchantment — Aura {3}{G} (Alchemy: Kamigawa; S82 GAP7
// batch f189, #6479):
//
//	"Starting intensity 1
//	 Enchant land
//	 Whenever enchanted land is tapped for mana, its controller adds an
//	 additional amount of {G} equal to this enchantment's intensity. Then
//	 this enchantment intensifies by 1."
//
// Intensity is seam S7-14 (game/intensity.go). The trigger is Wild
// Growth's triggered mana ability (CR 605.1b), adding {G} once per point
// of intensity; its "Then" is the mana trigger's SourceIntensifies rider,
// run as it resolves, after the mana is added.
//
// No simplification.
func init() {
	trigger := effects.WheneverAttachedTapsForManaFunc("Runaway Growth — add {G} equal to its intensity, then it intensifies by 1",
		effects.IntensityGreenMana)
	trigger.SourceIntensifies = 1
	effects.Register(effects.Spec{
		OracleID:          "89036ad4-0b21-470c-8dd5-49e0351cf2f3",
		Name:              "Runaway Growth",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(1),
		Targets:           effects.EnchantLand(),
		Purpose:           game.Purpose{Aura: game.AuraBenefit},
		ManaTriggers:      []game.ManaTrigger{trigger},
	})
}
