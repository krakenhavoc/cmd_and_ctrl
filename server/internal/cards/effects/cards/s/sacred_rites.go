package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sacred Rites — Instant {W} (Odyssey, S82 gap batch d020, #5613):
//
//	"Discard any number of cards. Creatures you control get +0/+1 until end of
//	 turn for each card discarded this way."
//
// The creatures are those you control as the spell finishes resolving (CR
// 611.2c), each getting +0/+N.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "860a0e32-135b-4972-a1af-ebac60cae08f",
		Name:         "Sacred Rites",
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldD020DiscardAnyNumber(ctx, "Sacred Rites — discard any number of cards", sacredRitesBoost)
		},
	})
}

var sacredRitesBoost = game.RegisterDiscardThen("choose-cards/old-d020-sacred-rites", func(g *game.Game, r game.DiscardsDone) error {
	n := r.Discarded.Count()
	if n <= 0 {
		return nil
	}
	return effects.BoostUntilEOT{
		Match:     effects.And(effects.Creature(), effects.YouControl()),
		Toughness: n,
		Label:     "Sacred Rites — +0/+1 for each card discarded",
	}.Apply(effects.OldD020DiscardedContext(g, r))
})
