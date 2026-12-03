package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alora, Cheerful Assassin — Legendary Creature — Halfling Rogue {3}{U}{B}, 4/4
// (Alchemy: Baldur's Gate, S82 gap7 f084, #6479):
//
//	"Whenever you attack, up to one target attacking creature can't be
//	 blocked this turn. At the beginning of the next end step, return that
//	 creature to its owner's hand. If you do, each opponent loses 2 life."
//
// Alora, Cheerful Scout's attack trigger and delayed return (Gap7AttackingCreatureTrigger,
// Gap7ReturnThen): the can't-be-blocked is applied as the trigger resolves,
// and the rider runs only for a creature that really reached a hand
// (CR 400.7), through the keyed tail so a restore point holds it.
//
// No simplification.
func init() {
	const label = "Alora, Cheerful Assassin — up to one target attacking creature can't be blocked this turn; return it to its owner's hand at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "7a13bf71-8b48-4e29-993e-5c117782d3f1",
		Name:         "Alora, Cheerful Assassin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Gap7AttackingCreatureTrigger("Alora, Cheerful Assassin", label,
				effects.Gap7ReturnThen("delayed/gap7-f084-assassin-return", func(g *game.Game, o game.TailOutcome) error {
					if len(o.IDs) == 0 {
						return nil
					}
					ctx := effects.TailContext(g, o.Tail)
					for _, opp := range ctx.Opponents() {
						if err := g.ChangePlayerLifeForEffect(ctx.Source(), opp, -2); err != nil {
							return err
						}
					}
					return nil
				})),
		},
	})
}
