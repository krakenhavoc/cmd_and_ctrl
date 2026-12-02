package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Mask — Enchantment — Aura {1}{U} (Onslaught, S82 gap batch d047, #5610):
//
//	"Enchant creature
//	 {1}: Enchanted creature becomes the creature type of your choice until end of
//	 turn."
//
// The shared Mistform type change, as the Aura's own ability (its controller pays,
// whoever controls the creature): as it resolves the creature the Aura is attached to
// is the one that changes, if the Aura is still on it (CR 400.7).
//
// No simplification.
func init() {
	const name = "Mistform Mask"
	effects.Register(effects.Spec{
		OracleID:     "bbb2ac2e-de5c-441a-9707-5ced64df43a6",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: Enchanted creature becomes the creature type of your choice until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}"),
			Effect:  effects.MistformBecomesAType(name, effects.EnchantedCreatureOf),
		}},
	})
}
