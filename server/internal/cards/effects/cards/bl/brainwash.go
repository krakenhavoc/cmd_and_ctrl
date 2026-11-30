package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brainwash — Enchantment — Aura {W} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant creature
//	 Enchanted creature can't attack unless its controller pays {3}."
//
// Oppressive Rays' attack tax on its own: a cost the enchanted creature's controller pays as they declare it
// as an attacker (CR 508.1h), once for each attacker; a pool that can't pay means it can't attack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a81755f-bc44-47ac-8039-8847a5e37922",
		Name:         "Brainwash",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		AttackTaxes: []game.AttackTax{{
			Label:      "Enchanted creature can't attack unless its controller pays {3}.",
			OnAttacker: true,
			AppliesTo:  func(q game.AttackTaxQuery) bool { return q.Source.IsAttachedTo(q.Attacker.InstanceID) },
			ManaCost:   func(game.AttackTaxQuery) string { return "{3}" },
		}},
	})
}
