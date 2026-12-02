package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kamahl's Summons — Sorcery {3}{G} (Onslaught, S82 gap batch d046, #5610):
//
//	"Each player may reveal any number of creature cards from their hand. Then each
//	 player creates a 2/2 green Bear creature token for each card they revealed this
//	 way."
//
// Stronghold Gambit's all-players run: each player picks, in APNAP order, any
// number of the creature cards in their hand without seeing another's pick; the
// picks are revealed together (CR 701.20a) and each player then creates a Bear
// for each card they revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b6ef0a2-cd90-44c8-8f11-e1983f2b1dfd",
		Name:         "Kamahl's Summons",
		Completeness: effects.CompletenessFull,
		OnResolve:    func(_ *game.StackItem, ctx *effects.Context) error { return effects.OldD046KamahlsSummons(ctx) },
	})
}
