package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Midlife Upgrade — Sorcery {3}{W} (Unstable, S82 GAP7 f148, #6479):
//
//	"As an additional cost to cast this spell, sacrifice X Contraptions.
//	 Assemble X plus one Contraptions. (To assemble a Contraption, put the
//	 top card of your Contraption deck face up onto one of your
//	 sprockets.)"
//
// X is the one announced with the cast (CR 107.3a), the number of
// Contraptions sacrificed as an additional cost (ADR 0100 §3); the spell
// then assembles X + 1, so X = 0 sacrifices nothing and assembles one.
// The sacrificed Contraptions go to the scrapheap before the assembles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "85670a50-91ba-428f-bd18-3240a93da040",
		Name:           "Midlife Upgrade",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.SacrificeXCost("X Contraptions", effects.Contraption()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Assemble{X: true, Plus: 1}.Apply(ctx)
		},
	})
}
