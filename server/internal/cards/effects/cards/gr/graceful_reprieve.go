package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Graceful Reprieve — Instant {1}{W} (Morningtide, #5592):
//
//	"When target creature dies this turn, return that card to the battlefield
//	 under its owner's control."
//
// Fatal Fissure's delayed trigger about the chosen creature as the object it is
// now (CR 603.7a, 603.7c), controlled by the caster (CR 603.7d). The body
// returns the card from its owner's graveyard if it is still there, so a card
// that went somewhere else, or came back already, is left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "76cef1af-ff7e-4eab-9be6-81ba6049d222",
		Name:         "Graceful Reprieve",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			creature, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.WhenThatCreatureDiesThisTurn(ctx, creature,
				"Graceful Reprieve — return that card to the battlefield under its owner's control",
				gracefulReprieveDiesBody)
		},
	})
}

// gracefulReprieveDiesBody is the fired trigger's body: the dead creature's card
// goes from its owner's graveyard to the battlefield. An on-disk key.
var gracefulReprieveDiesBody = game.DelayedBody("old-d057/graceful-reprieve-return",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := effects.NewContext(g, item)
		obj, ok := effects.PayloadObject(ctx)
		if !ok {
			return nil
		}
		return effects.ReturnFromGraveyard{Target: obj.ID, Dest: game.ZoneBattlefield}.Apply(ctx)
	})
