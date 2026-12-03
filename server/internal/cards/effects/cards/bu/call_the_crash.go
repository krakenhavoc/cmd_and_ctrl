package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Call the Crash — Sorcery {3}{W}{B}{G} (Alchemy):
//
//	"Suspend 2—{1}{W}{B}{G}
//	 Conjure two cards named Siege Rhino onto the battlefield."
//
// Suspend is CR 702.62. Both Rhinos are real conjured cards (ADR 0099
// amendment 2026-11-24), entering together.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "a20b7e63-4699-49d4-9589-777c28b94e67",
		Name:           "Call the Crash",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(2, "{1}{W}{B}{G}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CheckConjure("Call the Crash", effects.Conjure{
				Names: []string{"Siege Rhino", "Siege Rhino"}, Zone: game.ZoneBattlefield,
			}).Apply(ctx)
		},
	})
}
