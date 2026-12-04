package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Behold the Power of Destruction — Scheme (Duskmourn Commander, GAP7
// batch f214, seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, destroy all nonland permanents
//	 target opponent controls."
//
// Ruinous Ultimatum's sweep (one DestroyAllMatching event) narrowed to the
// targeted opponent; with the target gone the ability does nothing (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "990cea79-6413-46fc-acfb-1a77638253c0",
		Name:         "Behold the Power of Destruction",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy, OpponentsOnly: true}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Behold the Power of Destruction — destroy all nonland permanents target opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.DestroyAllMatching{Match: effects.And(effects.Nonland(), effects.ControlledByPlayer(opp))}.Apply(ctx)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
