package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sauron's Ransom — Instant {3}{U}{B}:
//
//	"Choose an opponent. They look at the top four cards of your
//	 library and separate them into a face-down pile and a face-up
//	 pile. Put one pile into your hand and the other into your
//	 graveyard. The Ring tempts you."
//
// The first card on the face-down-pile split (face_down_piles.go): the
// chosen opponent is the only seat that sees all four cards, the
// face-up pile is revealed when they answer, and the caster picks a
// pile knowing only the face-up cards and the face-down pile's size.
// An empty pile is a legal split. The Ring tempts you runs after the
// piles have moved, and still runs when the library was empty.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe04a81b-413c-4bc8-bb83-29978da9a43d",
		Name:         "Sauron's Ransom",
		Purpose:      game.Purpose{RingTempts: 1, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			// Keyed (#4253 slice 10b): the opponent named, the split and the
			// pick are each a restore point.
			return effects.ChoosePlayer{
				Among:    effects.Opponents,
				Question: "Sauron's Ransom — choose an opponent to separate the top four cards of your library",
				Decides:  true,
				ThenKey:  sauronsRansomSplitter,
			}.Apply(ctx)
		},
	})
}

// sauronsRansomTake settles the piles and then tempts. A package-level
// function so the continuation survives an undo.
// sauronsRansomSplitter is the opponent named. An on-disk key: never
// renamed, never reused.
var sauronsRansomSplitter = effects.ChoosePlayerThen("option-pick/saurons-ransom-splitter", func(ctx *effects.Context, splitter uuid.UUID, _ []uuid.UUID) error {
	if splitter == uuid.Nil {
		// Nobody to separate them: no piles move, the rest of the sentence
		// still happens.
		return effects.TheRingTemptsYou{}.Apply(ctx)
	}
	return effects.OpponentSeparatesFaceDownPiles(ctx, "Sauron's Ransom", 4, splitter, sauronsRansomTakeTail)
})

// sauronsRansomTakeTail is sauronsRansomTake as the split's keyed rest. An
// on-disk key: never renamed, never reused.
var sauronsRansomTakeTail = effects.PileTail("then/saurons-ransom-take", func(ctx *effects.Context, taken, left []uuid.UUID, _ game.TailOutcome) error {
	return sauronsRansomTake(ctx, taken, left)
})

func sauronsRansomTake(ctx *effects.Context, taken, left []uuid.UUID) error {
	if err := effects.FaceDownPilesToHand(ctx, taken, left); err != nil {
		return err
	}
	return effects.TheRingTemptsYou{}.Apply(ctx)
}
