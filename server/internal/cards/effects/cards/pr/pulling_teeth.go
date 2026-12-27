package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pulling Teeth — Sorcery {1}{B} (Morningtide, #5592):
//
//	"Clash with an opponent. If you win, target player discards two cards.
//	 Otherwise, that player discards a card. (Each clashing player reveals the top
//	 card of their library, then puts that card on their choice of the top or
//	 bottom. A player wins if their card had a greater mana value.)"
//
// The target is chosen as the spell is cast; the clash is Broken Ambitions' and its
// tail makes the target player discard two cards on a win, one otherwise, each
// chosen by that player (CR 701.9b). With the one target illegal as this resolves
// the whole spell does nothing (CR 608.2b), clash included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9c966ba3-3408-4bdd-a4cf-97c9183e1115",
		Name:         "Pulling Teeth",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			who := effects.TargetedPlayer(ctx)
			if who == uuid.Nil {
				return nil
			}
			then := ctx.ItemTail(pullingTeethClashed)
			then.Carry = []uuid.UUID{who}
			return effects.ClashWithAnOpponent{Then: then}.Apply(ctx)
		},
	})
}

// pullingTeethClashed is "If you win, target player discards two cards.
// Otherwise, that player discards a card". An on-disk key.
var pullingTeethClashed = effects.CardTail("then/pulling-teeth-clashed", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || ctx.Game.PlayerByIDForEffect(o.Tail.Carry[0]) == nil {
		return nil
	}
	n := 1
	if effects.WonTheClash(o) {
		n = 2
	}
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: o.Tail.Carry[0], Source: ctx.Source(), N: n})
	return nil
})
