package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hypochondria — Enchantment {1}{W} (Torment, S82 gap d004, #5612):
//
//	"{W}, Discard a card: Prevent the next 3 damage that would be dealt to any
//	 target this turn.
//	 {W}, Sacrifice this enchantment: Prevent the next 3 damage that would be dealt
//	 to any target this turn."
//
// Orim, Samite Healer's charged shield behind two costs.
//
// No simplification.
func init() {
	row := func(label string, cost game.AbilityCost) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   label,
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    cost,
			Targets: effects.TargetAny(),
			Effect:  effects.PreventNextDamageToTheTarget("Hypochondria", 3),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "74c90ddc-4c6e-479d-ad68-b444d3109258",
		Name:         "Hypochondria",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			row("{W}, Discard a card: Prevent the next 3 damage that would be dealt to any target this turn.",
				effects.Plus(effects.ManaCost("{W}"), effects.DiscardACard())),
			row("{W}, Sacrifice this enchantment: Prevent the next 3 damage that would be dealt to any target this turn.",
				effects.Plus(effects.ManaCost("{W}"), effects.SacrificeThis())),
		},
	})
}
