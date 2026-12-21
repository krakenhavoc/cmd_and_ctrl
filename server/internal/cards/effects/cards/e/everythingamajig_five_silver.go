package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Everythingamajig {5} — Artifact (Unstable, the 147b printing, S82 gap7 f167,
// #6479, oracle 03d38eac-5240-4ca3-bfc7-0ba2fecc2c93):
//
//	"{2}, {T}: Draw a card. Activate only if you have no cards in hand.
//	 {8}, {T}: You gain 10 life.
//	 {4}, {T}, Sacrifice this artifact: You may put a silver-bordered or acorn
//	 permanent card from your hand onto the battlefield."
//
// "Silver-bordered or acorn" reads the printing's border and security stamp
// (game.PrintedFacts, S7-10): a card whose printing has a silver border, or
// carries the acorn stamp. The put is a "you may" over the permanent cards in
// hand that qualify; a hand with none is never asked. The artifact is
// sacrificed as a cost, so it is gone before the put.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "03d38eac-5240-4ca3-bfc7-0ba2fecc2c93",
		Name:         "Everythingamajig",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:     "{2}, {T}: Draw a card. Activate only if you have no cards in hand.",
				Purpose:   game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:      effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
				Condition: effects.NoCardsInHand(),
				Effect:    effects.Do(effects.DrawCards{N: 1}),
			},
			{
				Label:   "{8}, {T}: You gain 10 life.",
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 10},
				Cost:    effects.Plus(effects.ManaCost("{8}"), effects.TapCost()),
				Effect:  effects.Do(effects.GainLife{Amount: 10}),
			},
			{
				Label:   "{4}, {T}, Sacrifice this artifact: You may put a silver-bordered or acorn permanent card from your hand onto the battlefield.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost(), effects.SacrificeThis()),
				Effect: effects.Do(effects.PutFromHandOntoBattlefield{
					Match:    effects.Or(effects.SilverBordered(), effects.AcornStamped()),
					Optional: true,
					Label:    "Everythingamajig — you may put a silver-bordered or acorn permanent card from your hand onto the battlefield",
				}),
			},
		},
	})
}
