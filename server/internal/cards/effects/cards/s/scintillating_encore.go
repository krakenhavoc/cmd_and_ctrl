package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scintillating Encore — Instant {W/B} (Alchemy: Strixhaven, S82 GAP7 f131,
// #6479):
//
//	"Target creature you control perpetually gets +2/+0. When that creature
//	 dies this turn, return it to the battlefield tapped under its owner's
//	 control."
//
// The target's card perpetually gets +2/+0 (S7-04) and a delayed trigger
// (CR 603.7) watches that object for the rest of the turn: when it dies it
// returns from the graveyard tapped, still carrying the change.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "25e167a4-8388-492a-aebf-9ca4e851b631",
		Name:         "Scintillating Encore",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive | game.AnswerPump},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(2, 0)); err != nil {
				return err
			}
			effects.Gap7ReturnTappedWhenItDiesThisTurn(ctx, t.ID, "Scintillating Encore — return it to the battlefield tapped under its owner's control")
			return nil
		},
	})
}
