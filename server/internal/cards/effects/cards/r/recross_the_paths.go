package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Recross the Paths — Sorcery {2}{G} (Morningtide, #5592):
//
//	"Reveal cards from the top of your library until you reveal a land card. Put that
//	 card onto the battlefield and the rest on the bottom of your library in any order.
//	 Clash with an opponent. If you win, return Recross the Paths to its owner's hand.
//	 (Each clashing player reveals the top card of their library, then puts that card
//	 on their choice of the top or bottom. A player wins if their card had a greater
//	 mana value.)"
//
// The Regalia's reveal-until (RevealUntil, a token is never the land, a library with
// no land reveals itself whole), the land entering untapped, then the rest placed on
// the bottom in the order its controller chooses (PutInLibraryInAnyOrder, ADR 0088),
// and only then the clash of Release the Ants, whose win marks the resolving spell
// so that its card goes to its owner's hand. Each step waits on the prompt before it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c132e6f-2e9e-4b39-81a8-f88c32173cd5",
		Name:         "Recross the Paths",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, LandsUntapped: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			run, hit := effects.RevealUntil(ctx, player, game.Card.IsLand, "Recross the Paths — revealed until a land card")
			return effects.PutFromLibraryOntoBattlefield{
				Player:   player,
				Cards:    run,
				Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
				All:      true,
				ThenTail: recrossThePathsEntered,
				ThenItem: true,
			}.Apply(ctx)
		},
	})
}

// recrossThePathsEntered is "the rest on the bottom of your library in any order":
// the chooser orders the rest, then the clash follows. An on-disk key.
var recrossThePathsEntered = effects.PutFromLibraryTail("put-from-library/old-d060-recross-the-paths-rest", func(ctx *effects.Context, res effects.PutFromLibraryResult) error {
	if len(res.Rest) == 0 {
		return effects.OldD060ClashThenReturnSpell(ctx)
	}
	return effects.PutInLibraryInAnyOrder{
		Cards:     res.Rest,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceBottom,
		Label:     "Recross the Paths — put the rest on the bottom of your library in any order",
		ThenTail:  ctx.ItemTail(recrossThePathsOrdered),
	}.Apply(ctx)
})

// recrossThePathsOrdered is "Clash with an opponent" once the rest is placed. An
// on-disk key.
var recrossThePathsOrdered = effects.CardTail("then/old-d060-recross-the-paths-ordered", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.OldD060ClashThenReturnSpell(ctx)
})
