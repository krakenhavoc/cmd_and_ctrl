package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ragged Veins — Enchantment — Aura {1}{B} (Champions of Kamigawa, S82 OLD gap
// batch d116, #5603):
//
//	"Flash
//	 Enchant creature
//	 Whenever enchanted creature is dealt damage, its controller loses that much
//	 life."
//
// Flash is printed. The trigger is Binding Agony's with life loss for the effect
// (EnchantedCreatureDamagedLosesLife): it is not damage, so it can't be prevented,
// and the creature's controller at the time of the damage loses the life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c111703f-e37a-4eaf-b6e1-708a448e61aa",
		Name:            "Ragged Veins",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraHarm, Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.EnchantedCreatureDamagedLosesLife("Ragged Veins — that creature's controller loses that much life"),
		},
	})
}
