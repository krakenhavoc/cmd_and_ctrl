package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Can't Quite Recall — Instant {U} (Mystery Booster 2, S82 gap batch d132,
// #5465):
//
//	"Forbidden (This card can't be in your starting deck. Yes, you read that
//	 right. You need to figure out a way to get it into the game without it being
//	 in your deck.)
//	 Target player draws three cards."
//
// Forbidden is deck construction text, not an ability: declared as nothing, the
// way "remove this card from your deck before playing" is for the ante cards
// (docs/adding-cards.md, "Ante cards", #5724) — whether a card may be in a deck is
// deck legality, not the catalog's business. The spell is Mind Spiral's draw:
// the targeted player draws three, and a player who is no longer a legal target
// as it resolves draws nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6d0e62e-2262-4071-95b3-4ad39a3997f5",
		Name:         "Can't Quite Recall",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(game.TargetPurpose{Slot: 0, Draws: 3}), game.AnswerValue),
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ClauseTargetPlayerDraws(ctx, 0, 3)
		},
	})
}
