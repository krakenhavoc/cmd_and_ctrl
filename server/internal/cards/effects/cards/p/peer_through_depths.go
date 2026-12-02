package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Peer Through Depths — Instant — Arcane {1}{U} (Champions of Kamigawa, S82 OLD
// gap batch d116, #5603):
//
//	"Look at the top five cards of your library. You may reveal an instant or
//	 sorcery card from among them and put it into your hand. Put the rest on the
//	 bottom of your library in any order."
//
// Adventurous Impulse's look-and-take with the card type changed: a look, so only
// you see the five; the card taken is revealed; the rest go on the bottom in the
// order you choose.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a61f5100-aa38-4996-b23c-3ce4ed25ed09",
		Name:         "Peer Through Depths",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			return effects.TakeFromLibraryToHand{
				Player:   player,
				Cards:    ctx.Game.LookAtTopOfLibraryForEffect(player, 5),
				Match:    effects.Or(effects.Instant(), effects.Sorcery()),
				Max:      1,
				Optional: true,
				Label:    "Peer Through Depths — reveal an instant or sorcery card and put it into your hand",
				Key:      effects.TakeRevealRestBottomAny,
			}.Apply(ctx)
		},
	})
}
