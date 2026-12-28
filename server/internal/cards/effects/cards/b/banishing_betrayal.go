package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Banishing Betrayal — Instant {1}{U} (Secrets of Strixhaven):
//
//	"Return target nonland permanent to its owner's hand. Surveil 1."
//
// The surveil is a separate step so it waits for a prompt the bounce asks
// (a commander returned to its owner's hand stops to ask about the command
// zone, CR 903.9). With the target illegal at resolution the whole spell
// is countered by the rules (CR 608.2b) and neither half runs.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b633e58-ea1b-4ed0-addb-6dfd93645ae4",
		Name:         "Banishing Betrayal",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.OldB145BounceTheTargetPermanent),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.Surveil{Player: ctx.Controller(), N: 1}.Apply(ctx)
			}),
		),
	})
}
