package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Deathmark Prelate — Creature — Human Cleric {3}{B}, 2/3 (Legions, S82 gap
// batch d032, #5609):
//
//	"{2}{B}, {T}, Sacrifice a Zombie: Destroy target non-Zombie creature. It
//	 can't be regenerated. Activate only as a sorcery."
//
// The cost is mana, the {T} and the sacrifice of one Zombie (CR 118.3, 701.21a),
// the Prelate itself not being one; it can be activated only with an empty stack
// in its controller's main phase (CR 307.5). The destruction ignores
// regeneration (CR 701.19c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3162e0b4-1348-4c86-8da7-ae23ff968c57",
		Name:         "Deathmark Prelate",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{2}{B}, {T}, Sacrifice a Zombie: Destroy target non-Zombie creature. It can't be regenerated. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{2}{B}"), effects.TapCost(), effects.SacrificeN(1, "a Zombie", effects.HasSubtype("Zombie"))),
			SorcerySpeed: true,
			Targets:      effects.TargetCreature("target non-Zombie creature", effects.Not(effects.HasSubtype("Zombie"))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanentNoRegen(item, effects.NewContext(g, item))
			},
		}},
	})
}
