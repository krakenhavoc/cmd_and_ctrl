package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vampiric Tutor — Instant {B}:
//
//	"Search your library for a card, then shuffle and put that card
//	 on top of your library. You lose 2 life."
//
// S22: the put-on-top is real. This shipped in S14 sending the
// tutored card straight to HAND with a note saying the difference
// "matters when racing or dodging discard" and would be revisited.
// It is revisited: SearchLibrary.ToTop places the card after the
// shuffle, which is the whole clause — the card is a known quantity
// sitting on an unknown library, and it costs you a draw step to
// collect it.
//
// That card-disadvantage is what makes this a one-mana tutor instead
// of Demonic Tutor's three, so modelling it as a to-hand search was
// quietly printing a much better card.
//
// No reveal: Vampiric Tutor does not say "reveal it", so only the
// controller knows what is on top.
//
// #996: the card carried a caveat saying the found card "goes straight
// to your hand" for a sprint after ToTop made that false. Cleared; the
// test pins the card on top of the library, not in hand.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ededbdae-d9dc-4206-9335-d7158f2d7700",
		Name:         "Vampiric Tutor",
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, TutorsAnyCard: 1, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			// "You lose 2 life" comes after the search (CR 608.2c, #4155).
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.SearchLibrary{
					Player:  ctx.Controller(),
					Dest:    game.ZoneLibrary,
					ToTop:   true,
					Limit:   1,
					Reveal:  false,
					Shuffle: true,
					Reason:  "Vampiric Tutor — search your library for a card",
				}.Apply(ctx)
			}),
			effects.GainLife{Amount: -2},
		),
	})
}
