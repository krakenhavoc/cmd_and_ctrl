package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Extract — Sorcery {U} (Odyssey, S82 gap batch d014, #5613):
//
//	"Search target player's library for a card and exile it. Then that player
//	 shuffles."
//
// Bitter Ordeal's search of another player's library by the spell's controller
// (SearchLibrary.LibraryOwner), over any card, one, into exile, with the
// shuffle by the library's owner. A target that has become illegal makes the
// spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36e937a9-e15e-4404-bcdd-c2b0943a34ad",
		Name:         "Extract",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return effects.SearchLibrary{
				Player:       ctx.Controller(),
				LibraryOwner: player,
				Dest:         game.ZoneExile,
				Limit:        1,
				Shuffle:      true,
				Reason:       "Extract — search target player's library for a card and exile it",
			}.Apply(ctx)
		},
	})
}
