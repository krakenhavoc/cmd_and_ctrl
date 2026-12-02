package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brighthearth Banneret — Creature — Elemental Warrior {1}{R}, 1/1 (Morningtide,
// #5592):
//
//	"Elemental spells and Warrior spells you cast cost {1} less to cast.
//	 Reinforce 1—{1}{R} ({1}{R}, Discard this card: Put a +1/+1 counter on
//	 target creature.)"
//
// Ballyrush Banneret's discount with Elemental and Warrior, and Bannerhide
// Krushok's reinforce (a hand ability) at one counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04120095-74a5-4284-bfba-aeb0b509dc84",
		Name:         "Brighthearth Banneret",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Elemental spells and Warrior spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SpellOfEitherCreatureType("Elemental", "Warrior")),
		},
		Activated: []effects.ActivatedAbility{
			effects.MorReinforce(1, "{1}{R}", "Reinforce 1—{1}{R} ({1}{R}, Discard this card: Put a +1/+1 counter on target creature.)"),
		},
	})
}
