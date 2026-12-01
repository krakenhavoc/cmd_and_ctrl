package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghastly Demise — Instant {B} (Commander Legends, S82 older-set gap c006, #5507):
//
//	"Destroy target nonblack creature if its toughness is less than or equal to
//	 the number of cards in your graveyard."
//
// The target is a nonblack creature when it is chosen and again as the spell
// resolves. The "if" is read on resolution (CR 608.2c): the creature's toughness
// through the layers against the cards in your graveyard then, which does not yet
// include this spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e02e7239-304b-4755-b913-bb65bc693e86",
		Name:         "Ghastly Demise",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target nonblack creature", effects.NonBlack()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 {
				return nil
			}
			ctx.Game.RecomputeLayersIfStaleLocked()
			c, ok := ctx.Game.LookupCardForEffect(legal[0].ID)
			p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
			if !ok || p == nil || c.CurrentToughness() > p.Graveyard.Size() {
				return nil
			}
			return effects.DestroyTarget{Target: legal[0].ID}.Apply(ctx)
		},
	})
}
