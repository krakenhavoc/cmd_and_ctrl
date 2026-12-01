package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bitter Ordeal — Sorcery {2}{B} (Secret Lair Drop):
//
//	"Search target player's library for a card and exile it. Then that player
//	 shuffles.
//	 Gravestorm (When you cast this spell, copy it for each permanent put into a
//	 graveyard this turn. You may choose new targets for the copies.)"
//
// Jester's Cap's search of another player's library by the spell's controller
// (SearchLibrary.LibraryOwner), over any card, one, into exile, with the shuffle
// by the library's owner. Gravestorm is CR 702.69a, Follow the Bodies'
// Gravestorm(): the copies are made as this is cast and each searches the library
// of its own target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c02fdb2e-10bb-49fc-bce0-b31b6fad8e38",
		Name:         "Bitter Ordeal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target player"),
		Triggered:    []game.TriggeredAbility{effects.Gravestorm()},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
				return nil
			}
			return effects.SearchLibrary{
				Player:       ctx.Controller(),
				LibraryOwner: item.Targets[0].ID,
				Dest:         game.ZoneExile,
				Limit:        1,
				Shuffle:      true,
				Reason:       "Bitter Ordeal — search target player's library for a card and exile it",
			}.Apply(ctx)
		},
	})
}
