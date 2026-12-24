package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rites of Spring — Sorcery {1}{G} (Odyssey, S82 gap batch d020, #5613):
//
//	"Discard any number of cards. Search your library for up to that many basic
//	 land cards, reveal them, put them into your hand, then shuffle."
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7f682ce-3d1f-425c-b65a-11a15791aa9e",
		Name:         "Rites of Spring",
		Purpose:      game.Purpose{SearchesLibrary: true},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldD020DiscardAnyNumber(ctx, "Rites of Spring — discard any number of cards", ritesOfSpringSearch)
		},
	})
}

var ritesOfSpringSearch = game.RegisterDiscardThen("choose-cards/old-d020-rites-of-spring", func(g *game.Game, r game.DiscardsDone) error {
	n := r.Discarded.Count()
	if n <= 0 {
		return nil
	}
	return effects.SearchLibrary{
		Player:    r.Player,
		Predicate: effects.IsBasicLand,
		Dest:      game.ZoneHand,
		Limit:     n,
		UpTo:      true,
		Reveal:    true,
		Shuffle:   true,
		Reason:    "Rites of Spring — up to that many basic land cards",
	}.Apply(effects.OldD020DiscardedContext(g, r))
})
