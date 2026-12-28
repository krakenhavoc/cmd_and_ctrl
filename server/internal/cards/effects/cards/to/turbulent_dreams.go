package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Turbulent Dreams — Sorcery {U}{U} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Return X target nonland permanents to their owners' hands."
//
// DiscardXCost (the X announced with the cast is the number of cards
// discarded, CR 601.2f) with X target nonland permanents. Each target still
// legal as the spell resolves returns to its owner's hand (CR 608.2b); at
// X = 0 the spell is castable with no targets and does nothing.
//
// No simplification.
func init() {
	targets := effects.TargetPermanent("X target nonland permanents", effects.Nonland())
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:       "83134570-debe-4bc0-9656-2a16801a3592",
		Name:           "Turbulent Dreams",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardXCost(),
		Targets:        targets,
		Purpose:        game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.NeoB20BounceTargetedPermanents(ctx)
		},
	})
}
