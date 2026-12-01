package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dream Coat — Enchantment — Aura {U} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 {0}: Enchanted creature becomes the color or colors of your choice.
//	 Activate only once each turn."
//
// Prismatic Lace's color-or-colors prompt (#6146) with no end, asked of the
// Aura's controller as the ability resolves, for the creature the Aura
// enchants then (CR 608.2h). The once-a-turn limit is checked as the ability
// is activated (CR 602.5b).
//
// No simplification.
func init() {
	const label = "{0}: Enchanted creature becomes the color or colors of your choice. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "988aaf54-2e46-4afc-ae37-b0a01191a1f1",
		Name:         "Dream Coat",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Purpose:   game.Purpose{Answers: game.AnswerProtect},
			Cost:      effects.ManaCost("{0}"),
			Condition: effects.OncePerTurnActivation(label),
			Effect:    effects.OldB870DreamCoat,
		}},
	})
}
