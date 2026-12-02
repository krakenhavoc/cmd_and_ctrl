package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pulse of the Tangle — Sorcery {1}{G}{G} (Darksteel, S82 OLD gap batch d066,
// #5605):
//
//	"Create a 3/3 green Beast creature token. Then if an opponent controls more
//	 creatures than you, return Pulse of the Tangle to its owner's hand."
//
// The token first (it counts), then the comparison with every opponent's
// creature count through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26f034b1-9a96-4371-a28e-be00b02d9d60",
		Name:         "Pulse of the Tangle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("3/3 green Beast"), N: 1}).Apply(ctx); err != nil {
				return err
			}
			if effects.OldD066AnOpponentControlsMoreCreatures(ctx.Game, ctx.Controller()) {
				effects.OldD066ReturnSpellToHand(ctx.Game, ctx.Source())
			}
			return nil
		},
	})
}
