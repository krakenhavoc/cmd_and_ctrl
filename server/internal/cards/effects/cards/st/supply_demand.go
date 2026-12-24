package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Supply // Demand — split card {X}{G}{W} // {1}{W}{U} (Dissension, S82 gap batch
// d075, #5598):
//
//	Supply (Sorcery): "Create X 1/1 green Saproling creature tokens."
//	Demand (Sorcery): "Search your library for a multicolored card, reveal it,
//	 put it into your hand, then shuffle."
//
// Supply's X is announced at the cast and read as it resolves; X = 0 makes no
// token. Demand is a tutor over a multicolored card (two or more colours, read
// as the library holds it): a search may find nothing (CR 701.19b) and the
// library is shuffled either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d7158101-f6ac-4d61-9570-a3adc3c8b583",
		Name:         "Supply",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if ctx.X() <= 0 {
				return nil
			}
			return effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: ctx.X()}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "d7158101-f6ac-4d61-9570-a3adc3c8b583#1",
		Name:         "Demand",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return len(c.EffectiveColors()) >= 2 },
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Demand — search for a multicolored card",
				Source:    ctx.Source(),
			}.Apply(ctx)
		},
	})
}
