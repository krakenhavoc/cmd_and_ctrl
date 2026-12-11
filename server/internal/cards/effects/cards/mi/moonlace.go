package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moonlace — Instant {U} (Time Spiral, #5596):
//
//	"Target spell or permanent becomes colorless."
//
// Blind Seer's target, with Ersatz Gnomes' colourless result and no duration
// (CR 611.2a): TargetSpellOrPermanentBecomesColorless pins an indefinite record
// to the spell on the stack (carried to the permanent it becomes, CR 400.7a) or
// to the permanent. Illegal by resolution, it does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52d4dc8a-2799-4b4e-9c20-f14bb75c2279",
		Name:         "Moonlace",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetSpellOrPermanent("target spell or permanent", nil, nil),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.TargetSpellOrPermanentBecomesColorless(ctx.Game, item)
		},
	})
}
