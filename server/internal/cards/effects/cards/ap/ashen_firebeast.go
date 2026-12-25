package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashen Firebeast — Creature — Elemental Beast {6}{R}{R}, 6/6 (Odyssey, S82 gap
// batch d009, #5613):
//
//	"{1}{R}: This creature deals 1 damage to each creature without flying."
//
// All the damage is dealt at once (CR 120.3), Ashen Firebeast's own included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7246e3a0-f8b7-4c1b-ae75-a1eb8990a728",
		Name:         "Ashen Firebeast",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}: This creature deals 1 damage to each creature without flying.",
			Cost:    effects.ManaCost("{1}{R}"),
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true, SparesKeyword: "flying"}},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 1)
			},
		}},
	})
}
