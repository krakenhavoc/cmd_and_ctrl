package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Selfie Preservation — Sorcery {1}{G} (Unstable; S82 seam S9-08, GAP9
// batch h016, #6479):
//
//	"Search your library for a basic land card and reveal it. If there's a
//	 tree in its art, put it onto the battlefield tapped. Otherwise, put it
//	 into your hand. Then shuffle."
//
// "A tree in its art" is read from Scryfall Tagger's tree list (owner
// answer Q15 (b)). Every basic land artwork is in the checked-in file
// (S9-08, from the lead's list of every basic land illustration), so the
// "otherwise" always has its answer: a basic land artwork the tree list
// does not hold shows no tree. The found card stays in the library,
// revealed, until it is put onto the battlefield or into the hand
// (Verdant Mastery's HoldFound search); the shuffle comes after.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "905fead2-3f6b-48e7-89f4-db157569079d",
		Name:         "Selfie Preservation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.SearchLibraryThenForEffect(game.SearchLibrarySpec{
				Player:    ctx.Controller(),
				Source:    ctx.Source(),
				Pred:      effects.IsBasicLand,
				Dest:      game.ZoneLibrary,
				HoldFound: true,
				Limit:     1,
				Reveal:    true,
				Reason:    "Selfie Preservation — search your library for a basic land card",
				ThenTail:  ctx.ItemTail(selfiePreservationFound),
			})
		},
	})
}

// selfiePreservationFound puts the revealed land where its art sends it,
// then shuffles. An on-disk key: never renamed, never reused.
var selfiePreservationFound = effects.CardTail("selfie-preservation/found", func(ctx *effects.Context, o game.TailOutcome) error {
	g, you := ctx.Game, ctx.Controller()
	if len(o.IDs) == 0 {
		return g.ShuffleLibraryForEffect(you)
	}
	id := o.IDs[0]
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return g.ShuffleLibraryForEffect(you)
	}
	if tree, _ := c.PrintedArtShows("tree"); tree {
		return g.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{id},
			game.LibraryEntryOptions{Controller: you, Tapped: true}, ctx.Tail(effects.ThenShuffle))
	}
	return g.TakeFromLibraryToHandKeyedForEffect(you, []uuid.UUID{id}, ctx.Tail(effects.ThenShuffle))
})
