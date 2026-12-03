package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Duh — Instant {B} (Unsanctioned, #6479 f158):
//
//	"Destroy target creature with reminder text. (Reminder text is any
//	 italicized text in parentheses that explains rules you already know.)"
//
// Reminder text is a fact of the creature's printing
// (game.PrintedFacts.ReminderText): a token, a copy and a card the importer
// gave no printing have none, so are not legal targets. The clause is part of
// the target restriction, so it is checked as the spell is cast and again as
// it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "609db174-fdd9-40ee-af72-d75c10b23fc6",
		Name:         "Duh",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature with reminder text", effects.WithReminderText()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyChosenPermanent(ctx.Game, item)
		},
	})
}
