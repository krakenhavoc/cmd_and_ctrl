package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sylvan Smite — Instant {1}{G} (Alchemy: Aetherdrift, S82 GAP7 f093,
// #6479):
//
//	"Put a +1/+1 counter on target creature you control if you weren't the
//	 starting player. Then that creature deals damage equal to its power to
//	 target creature you don't control."
//
// Bite Down's two clauses read positionally; the counter lands first when
// you weren't the starting player, so the bite counts it (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ebcd03ea-04b2-415f-a2d1-afe442e4d014",
		Name:         "Sylvan Smite",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature you don't control", effects.OpponentControls()),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if mine, ok := ctx.ClauseTarget(0); ok && mine.Kind == game.TargetCard {
				if err := effects.OldF093IfNotStartingPlayer(ctx, func() error {
					return effects.NothingIfGone(effects.AddCounter{Target: mine.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx))
				}); err != nil {
					return err
				}
			}
			return effects.OneSidedBite(item, ctx)
		},
	})
}
