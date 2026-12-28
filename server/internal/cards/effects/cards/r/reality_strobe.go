package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reality Strobe — Sorcery {4}{U}{U} (Future Sight, #5594):
//
//	"Return target permanent to its owner's hand. Exile Reality Strobe with
//	 three time counters on it.
//	 Suspend 3—{2}{U} (Rather than cast this card from your hand, you may pay
//	 {2}{U} and exile it with three time counters on it. At the beginning of
//	 your upkeep, remove a time counter. When the last is removed, you may cast
//	 it without paying its mana cost.)"
//
// Boomerang's bounce, then the spell exiles itself with three time counters
// (Inspiring Refrain's step), so it suspends and comes back for free at the
// last counter. A spell whose target is gone is not resolved, and goes to the
// graveyard (CR 608.2b). Suspend is the engine's special action (CR 702.62).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "2097ac9e-0f9b-4cd0-8537-2518195e4549",
		Name:           "Reality Strobe",
		Completeness:   effects.CompletenessFull,
		Targets:        effects.TargetPermanent("target permanent"),
		Purpose:        game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{2}{U}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.BounceTheTarget(item, ctx); err != nil {
				return err
			}
			return effects.Cmdr2S40ExileWithTimeCounters(ctx, 3)
		},
	})
}
