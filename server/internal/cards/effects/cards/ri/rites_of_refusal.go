package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rites of Refusal — Instant {1}{U} (Odyssey, S82 gap batch d020, #5613):
//
//	"Discard any number of cards. Counter target spell unless its controller
//	 pays {3} for each card discarded this way."
//
// The discard is the first instruction (CR 608.2c), made as it resolves; the
// counter then asks the spell's controller for {3} per card discarded.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f88e7647-49dc-4d55-99f6-2f153854e5c0",
		Name:         "Rites of Refusal",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldD020DiscardAnyNumber(ctx, "Rites of Refusal — discard any number of cards", ritesOfRefusalCounter)
		},
	})
}

var ritesOfRefusalCounter = game.RegisterDiscardThen("choose-cards/old-d020-rites-of-refusal", func(g *game.Game, r game.DiscardsDone) error {
	return effects.OldD020CounterUnlessThreePerCard(effects.OldD020DiscardedContext(g, r), r.Discarded.Count())
})
