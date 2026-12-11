package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mise — Instant {U} (Unhinged, S82 gap8 g024, seam S8-12, #6479):
//
//	"Choose a nonland card name, then reveal the top card of your library.
//	 If that card has the chosen name, you draw three cards."
//
// Diviner's Lockbox's name-then-reveal, as the spell resolves, with the
// prompt that refuses a land card's name (S8-12's NonlandCardName, checked
// against the card database, CR 201.4b-d). The revealed card stays on top.
// An empty library reveals nothing and draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee8de564-9c46-437e-92e6-829f002e181d",
		Name:         "Mise",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.QueueCardNameChoiceKeyedNonlandForEffect(ctx.Controller(), ctx.Source(),
				"Mise — choose a nonland card name", ctx.ItemTail(effects.MiseNamed))
			return nil
		},
	})
}
