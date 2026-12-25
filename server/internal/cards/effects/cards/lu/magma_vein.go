package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magma Vein — Enchantment {2}{R} (Odyssey, S82 gap batch d016, #5613):
//
//	"{R}, Sacrifice a land: This enchantment deals 1 damage to each creature
//	 without flying."
//
// The land is a cost, sacrificed as the ability is activated (CR 602.2b). The
// damage is one instance (CR 120.2) to every creature without flying as it
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ae2bf71-c443-4814-b7c3-b3b82d595983",
		Name:         "Magma Vein",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, Sacrifice a land: This enchantment deals 1 damage to each creature without flying.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true, SparesKeyword: "flying"}},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.B08SacrificeALand()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 1)
			},
		}},
	})
}
