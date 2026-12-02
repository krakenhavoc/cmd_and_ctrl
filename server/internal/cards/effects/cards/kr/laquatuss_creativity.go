package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Laquatus's Creativity — Sorcery {4}{U} (Odyssey, S82 gap batch d015, #5613):
//
//	"Target player draws cards equal to the number of cards in their hand, then
//	 discards that many cards."
//
// The hand is counted as the spell resolves; the target draws that many, then
// chooses that many cards to discard from the enlarged hand (the draw-then-
// discard shape of Cephalid Looter). An empty hand does nothing. A target that
// has become illegal makes the spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4a73cee-659b-4e1a-8821-a8d0a31c749f",
		Name:         "Laquatus's Creativity",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(player)
			if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
				return nil
			}
			n := p.Hand.Size()
			return effects.DrawThenDiscard(ctx.Game, player, item.SourceCardID, n, n, "")
		},
	})
}
