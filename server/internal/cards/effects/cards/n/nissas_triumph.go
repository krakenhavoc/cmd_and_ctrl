package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nissa's Triumph — Sorcery {G}{G} (War of the Spark, #5520):
//
//	"Search your library for up to two basic Forest cards. If you control a
//	 Nissa planeswalker, instead search your library for up to three land
//	 cards. Reveal those cards, put them into your hand, then shuffle."
//
// The Nissa clause picks which search runs, read as the spell resolves
// (CR 608.2): a Nissa planeswalker is a planeswalker with the subtype Nissa
// (CR 205.3j). Either search may find fewer cards than its limit (CR
// 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8d4ef98d-228e-41ff-9133-53f0987e58d8",
		Name:         "Nissa's Triumph",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 2, TutorsLandToHand: 2, Lands: 2},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			search := effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: effects.IsBasicLandWithSubtype("forest"),
				Dest:      game.ZoneHand,
				Limit:     2,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Nissa's Triumph — choose up to two basic Forest cards to put into your hand",
			}
			if effects.B42ControlsPlaneswalkerNamed(ctx.Game, ctx.Controller(), "Nissa") {
				search.Predicate = func(c game.Card) bool { return c.IsLand() }
				search.Limit = 3
				search.Reason = "Nissa's Triumph — choose up to three land cards to put into your hand"
			}
			return search.Apply(ctx)
		},
	})
}
