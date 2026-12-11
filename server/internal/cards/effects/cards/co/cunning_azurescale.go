package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cunning Azurescale // Divining Dive — Creature — Dragon {5}{U}, 5/5 //
// Instant — Omen {1}{U} (Alchemy: Tarkir: Dragonstorm, S82 GAP7 batch f112,
// #6479):
//
//	"Flash
//	 Flying
//	 When this creature enters, secretly choose land or nonland. Seek two
//	 cards of the chosen kind."
//	//
//	"Secretly choose land or nonland. Seek a card of the chosen kind."
//	 (Then shuffle this card into its owner's library.)
//
// The choice is a one-voter secret round (ADR 0180): no other seat learns it
// until it is revealed with the seek. The seek (seek.go, seam S7-03) takes
// two (the creature) or one (the Omen) different cards of that kind at
// random. The Omen half is an Omen spell (CR 720): it resolves into its
// owner's library, shuffled.
//
// No simplification.
func init() {
	const id = "fce450a6-1a17-4315-9b2a-d9e7abf65aa6"
	effects.Register(effects.Spec{
		OracleID:        id,
		Name:            "Cunning Azurescale",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Purpose:         game.Purpose{Tutors: 2, Answers: game.AnswerMakesBlocker},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Cunning Azurescale — secretly choose land or nonland, then seek two cards of the chosen kind",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.S82F112SecretLandOrNonland(ctx, "Cunning Azurescale — secretly choose land or nonland", azurescaleChosen)
				}))),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     id + "#1",
		Name:         "Divining Dive",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.S82F112SecretLandOrNonland(ctx, "Divining Dive — secretly choose land or nonland", diveChosen)
		},
	})
}

var azurescaleChosen = effects.VoteResultThen("secret/cunning-azurescale", func(ctx *effects.Context, r game.VoteResult) error {
	land, ok := effects.S82F112ChoseLand(r)
	if !ok {
		return nil
	}
	return effects.Seek{N: 2, Match: effects.S82F112LandOrNonland(land)}.Apply(ctx)
})

var diveChosen = effects.VoteResultThen("secret/divining-dive", func(ctx *effects.Context, r game.VoteResult) error {
	land, ok := effects.S82F112ChoseLand(r)
	if !ok {
		return nil
	}
	return effects.Seek{N: 1, Match: effects.S82F112LandOrNonland(land)}.Apply(ctx)
})
