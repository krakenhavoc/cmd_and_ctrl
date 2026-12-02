package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unquenchable Fury — Sorcery, no mana cost (Face the Hydra / Battle the Horde
// boss-deck cards, tbth, #6479):
//
//	"Each Minotaur can't be blocked this turn except by two or more creatures."
//
// That is menace's own rule (CR 702.110b): the Minotaurs on the battlefield as
// the spell resolves, whoever controls them, gain menace until end of turn. The
// set is locked at resolution (CR 611.2c), so a Minotaur that arrives later is
// not affected.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8caab5e1-4195-4c2c-97f7-813db3fbe2a3",
		Name:         "Unquenchable Fury",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.Creature(), effects.HasSubtype(ctx.TextSubtype("Minotaur"))),
				Keywords: []string{"menace"},
				Label:    "Unquenchable Fury — can't be blocked except by two or more creatures",
			}.Apply(ctx)
		},
	})
}
