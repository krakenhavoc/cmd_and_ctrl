package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Then, Dreadmaws Ate Everyone — Sorcery {X}{4}{G}{G} (Unknown Event,
// S82 gap7 f171, #6479):
//
//	"Create X 6/6 green Dinosaur creature tokens with trample named
//	 Colossal Dreadmaw."
//
// A token named for a card is still the token its text describes: a 6/6
// green Dinosaur with trample whose name is Colossal Dreadmaw (CR 111.4),
// not a copy of the card, so it has no mana cost. X of zero makes none.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82f1e02b-7a1a-4771-b435-e00214a73e07",
		Name:         "Then, Dreadmaws Ate Everyone",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if ctx.X() <= 0 {
				return nil
			}
			return effects.CreateToken{Template: effects.TokenCard("6/6 green Dinosaur with trample named Colossal Dreadmaw"), N: ctx.X()}.Apply(ctx)
		},
	})
}
