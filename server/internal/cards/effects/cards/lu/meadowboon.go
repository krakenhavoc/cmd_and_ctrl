package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Meadowboon — Creature — Elemental {2}{W}{W}, 3/3 (Morningtide, #5592):
//
//	"When this creature leaves the battlefield, put a +1/+1 counter on each
//	 creature target player controls.
//	 Evoke {3}{W} (You may cast this spell for its evoke cost. If you do, it's
//	 sacrificed when it enters.)"
//
// Mulldrifter's evoke shape (CR 702.74a): the sacrifice is real, so an evoked
// Meadowboon still leaves and its trigger still counts. The trigger is an
// any-exit leaves-the-battlefield watch (Firemaw Kavu's), targeted at a player; the
// counters go on each creature that player controls as it resolves (CR 608.2),
// through the counter pipeline (Doubling Season, Hardened Scales).
//
// No simplification.
func init() {
	const label = "Meadowboon — put a +1/+1 counter on each creature target player controls"
	effects.Register(effects.Spec{
		OracleID:         "708bf989-dd8d-4066-a463-96cc5eadbb06",
		Name:             "Meadowboon",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Evoke("{3}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisLeaves(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				who := effects.TargetedPlayer(ctx)
				if who == uuid.Nil {
					return nil
				}
				return effects.SocB32PutCounterOnEachCreaturePlayerControls(ctx, who)
			}), effects.TargetPlayer("target player")),
		},
	})
}
