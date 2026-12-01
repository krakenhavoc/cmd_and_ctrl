package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Execute — Instant {2}{B} (Eighth Edition, #5607):
//
//	"Destroy target white creature. It can't be regenerated.
//	 Draw a card."
//
// The destruction ignores regeneration shields (CR 701.19c). The draw is a
// separate instruction after it and happens whenever the spell resolves, not
// only when the creature was destroyed (an indestructible target, say); a
// spell whose only target is illegal on resolution does not resolve at all
// (CR 608.2b), so it does not draw.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24d2cbf6-6268-4da3-8413-6c76679576fe",
		Name:         "Execute",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Draws: 1},
		Targets:      effects.TargetCreature("target white creature", effects.OfColor("W")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
				if err := (effects.DestroyTarget{Target: id, CantBeRegenerated: true}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
