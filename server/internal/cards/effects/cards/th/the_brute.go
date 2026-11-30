package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Brute — Enchantment — Aura {1}{R} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+0.
//	 {R}{R}{R}: Regenerate enchanted creature."
//
// A layer 7c pump and Blessing of Leeches' regeneration of the host (CR 701.19a),
// each activation one shield, with the {R}{R}{R} cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "99587b7a-cbd0-4ade-b517-50aaf0635fb1",
		Name:         "The Brute",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}{R}{R}: Regenerate enchanted creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.ManaCost("{R}{R}{R}"),
			Effect:  effects.RegenerateAttachedHost,
		}},
	})
}
