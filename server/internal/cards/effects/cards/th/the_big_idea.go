package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Big Idea — Legendary Creature — Brainiac Villain {4}{R}{R}, 4/4
// (Unstable, S82 GAP9 h010, seam S9-03, #6479):
//
//	"{2}{B/R}{B/R}, {T}: Roll a six-sided die. Create a number of 1/1 red
//	 Brainiac creature tokens equal to the result.
//	 Tap three untapped Brainiacs you control: The next time you would roll
//	 a six-sided die, instead roll two six-sided dice and use the total of
//	 those results."
//
// The first ability's d6 goes through the one dice door, and its tail makes
// as many Brainiacs as the result (CR 706.2). The second is TapOthers with a
// count (not the {T} symbol, so Brainiacs that arrived this turn may pay,
// CR 302.6), and The Big Idea is a Brainiac itself, so it may be one of the
// three. It writes S9-03's one-use replacement (game.ModRollTwoSummedNext):
// the next roll of one or more d6 by its controller has one d6 rolled as two
// and the total used as that die's result (CR 614.1a). It has no "this
// turn", so it waits for that roll (CR 611.2a), and activating it twice
// waits two such dice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "976fb4c7-f330-4b8b-8f87-e6839d9a2880",
		Name:         "The Big Idea",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}{B/R}{B/R}, {T}: Roll a six-sided die. Create that many 1/1 red Brainiac tokens.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 6},
				Cost:    effects.Plus(effects.ManaCost("{2}{B/R}{B/R}"), effects.TapCost()),
				Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1, Then: theBigIdeaBrainiacs}),
			},
			{
				Label:   "Tap three untapped Brainiacs you control: The next time you would roll a six-sided die, instead roll two and use the total.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
					Count:  3,
					Filter: effects.TargetPermanent("three untapped Brainiacs you control", effects.OfSubtype("Brainiac")),
					Label:  "three untapped Brainiacs you control",
				}},
				Effect: func(g *game.Game, item *game.StackItem) error {
					g.RollTwoSummedNextTimeForEffect(item.SourceCardID, item.Controller,
						"The Big Idea — your next six-sided die is two six-sided dice, totalled")
					return nil
				},
			},
		},
	})
}

// theBigIdeaBrainiacs makes the Brainiacs. An on-disk key.
var theBigIdeaBrainiacs = effects.CardTail("dice/the-big-idea-brainiacs", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	n := effects.DiceResult(o)
	if n <= 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 red Brainiac"), N: n}.Apply(ctx)
})
