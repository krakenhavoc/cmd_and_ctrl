package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alora, Cheerful Swashbuckler — Legendary Creature — Halfling Rogue {3}{U}{R}, 4/4
// (Alchemy: Baldur's Gate, S82 gap7 f084, #6479):
//
//	"Whenever you attack, up to one target attacking creature can't be
//	 blocked this turn. At the beginning of the next end step, return that
//	 creature to its owner's hand. If you do, create a Treasure token."
//
// Alora, Cheerful Scout's attack trigger and delayed return (Gap7AttackingCreatureTrigger,
// Gap7ReturnThen): the can't-be-blocked is applied as the trigger resolves,
// and the rider runs only for a creature that really reached a hand
// (CR 400.7), through the keyed tail so a restore point holds it.
//
// No simplification.
func init() {
	const label = "Alora, Cheerful Swashbuckler — up to one target attacking creature can't be blocked this turn; return it to its owner's hand at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "3953cf2b-f6b6-482f-b730-05185b40eab4",
		Name:         "Alora, Cheerful Swashbuckler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Gap7AttackingCreatureTrigger("Alora, Cheerful Swashbuckler", label,
				effects.Gap7ReturnThen("delayed/gap7-f084-swashbuckler-return", func(g *game.Game, o game.TailOutcome) error {
					if len(o.IDs) == 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(effects.TailContext(g, o.Tail))
				})),
		},
	})
}
