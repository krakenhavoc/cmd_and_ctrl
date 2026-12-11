package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Serpent Skin — Enchantment — Aura {2}{G} (Champions of Kamigawa, #5603):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature gets +1/+1.
//	 {G}: Regenerate enchanted creature."
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bc606d13-6c01-4f22-a514-1d0a16ec4cf6",
		Name:            "Serpent Skin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerSurvive | game.AnswerPump},
		Static:          []game.StaticAbility{effects.PumpAttached(1, 1)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}: Regenerate enchanted creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.ManaCost("{G}"),
			Effect:  effects.RegenerateAttachedHost,
		}},
	})
}
