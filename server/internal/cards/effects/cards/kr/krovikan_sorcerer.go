package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Krovikan Sorcerer — Creature — Human Wizard Sorcerer {2}{U}, 1/1 (Ice
// Age, #5636):
//
//	"{T}, Discard a nonblack card: Draw a card.
//	 {T}, Discard a black card: Draw two cards, then discard one of them."
//
// Each cost taps the Sorcerer and discards one card of the named colour
// from the hand, the colour read through the Sorcerer's own text so a
// text-changing effect reaches it (CR 612.2). "One of them"
// is one of the two cards just drawn, never a card that was already in
// hand, so the second discard is a pick over the drawn cards only
// (S82SeamSubsetDrawThenDiscardOneOfThem, Soldevi Sage's pick).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00e6808c-1f9e-4b6a-807c-83f433b81a41",
		Name:         "Krovikan Sorcerer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}, Discard a nonblack card: Draw a card.",
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost: effects.Plus(effects.TapCost(), effects.DiscardCardsMatching(1, "a nonblack card",
					func(c game.Card) bool { return !c.HasColorWord("B") })),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return g.DrawNForEffect(item.Controller, 1)
				},
			},
			{
				Label:   "{T}, Discard a black card: Draw two cards, then discard one of them.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 2},
				Cost: effects.Plus(effects.TapCost(), effects.DiscardCardsMatching(1, "a black card",
					func(c game.Card) bool { return c.HasColorWord("B") })),
				Effect: effects.S82SeamSubsetDrawThenDiscardOneOfThem(2, "Krovikan Sorcerer — discard one of the two cards you drew"),
			},
		},
	})
}
