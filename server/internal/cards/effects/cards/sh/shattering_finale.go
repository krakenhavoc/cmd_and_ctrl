package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shattering Finale — Sorcery {1}{B} (Alchemy: Streets of New Capenna, S82
// GAP7 f130, #6479):
//
//	"Casualty 1 (As you cast this spell, you may sacrifice a creature with
//	 power 1 or greater. When you do, copy this spell and you may choose a new
//	 target for the copy.)
//	 Target creature an opponent controls perpetually gets -0/-3."
//
// Casualty is the shared optional cost (casualty.go): the copy is the
// engine's. The change is a perpetual -0/-3 on the creature's card (S7-04),
// so the card keeps it in every zone; with the target gone the spell does
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "08509a74-a356-4fe0-95c7-2b0d8884bc0d",
		Name:          "Shattering Finale",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerRemove},
		OptionalCosts: []game.AdditionalCost{effects.Casualty(1)},
		Targets:       effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(0, -3))
		},
	})
}
