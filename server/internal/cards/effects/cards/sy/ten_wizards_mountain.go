package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ten Wizards Mountain — Plane — Shenmeng (March of the Machine Commander,
// S82 gap7 f003, #6479):
//
//	"Whenever you roll the planar die, put a +1/+1 counter on up to one
//	 target creature.
//	 Whenever chaos ensues, creatures you control gain flying until end of
//	 turn."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6). The
// first triggers on every roll of the planar die by the planar controller,
// whatever face it shows (CR 901.9); a chaos roll triggers both abilities.
// The chaos ability (CR 311.7) locks in the planar controller's creatures
// as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a0cb118e-6af1-41d2-847f-d685ced2165d",
		Name:         "Ten Wizards Mountain",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.F003WheneverYouRollThePlanarDie("Ten Wizards Mountain — put a +1/+1 counter on up to one target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: t, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				}), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
			effects.WheneverChaosEnsues("Ten Wizards Mountain — creatures you control gain flying until end of turn",
				effects.Do(effects.GrantKeywordUntilEOT{
					Match:    effects.And(effects.Creature(), effects.YouControl()),
					Keywords: []string{"flying"},
					Label:    "Ten Wizards Mountain — flying until end of turn",
				})),
		},
	})
}
