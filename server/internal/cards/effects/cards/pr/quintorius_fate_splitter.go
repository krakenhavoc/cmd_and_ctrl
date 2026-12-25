package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quintorius, Fate Splitter — Legendary Planeswalker — Quintorius
// {3}{W}{U}, loyalty 5 (Alchemy, S82 GAP8 g056, S8-32, #6479):
//
//	"As long as Quintorius entered this turn, you may activate the
//	 loyalty abilities of planeswalkers you control twice this turn
//	 rather than only once.
//	 0: Proliferate. You gain 3 life.
//	 −1: Seek a non-Quintorius planeswalker card.
//	 −3: Create a 2/2 colorless Wizard Soldier creature token named
//	     Cadet. Then put a +1/+1 counter on each creature you control."
//
// The static is Oath of Teferi's (CR 606.3's limit is two for every
// planeswalker its controller controls, read live off the battlefield),
// gated on the turn tally's entry of this object: it holds through the
// turn Quintorius entered and not after, and a Quintorius that has left
// grants nothing. The −1 is a seek (S7-03) of a planeswalker card whose
// subtypes do not include Quintorius. The −3 makes the Cadet first, so
// it is among the creatures that get the counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "cfdfdcfa-af0f-44d9-938e-395de3e6cbd1",
		Name:            "Quintorius, Fate Splitter",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 5,
		YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn: true,
		Activated: []effects.ActivatedAbility{
			{
				Label:  "0: Proliferate. You gain 3 life.",
				Cost:   effects.LoyaltyCost(0),
				Effect: effects.Do(effects.Proliferate{}, effects.GainLife{Amount: 3}),
			},
			{
				Label: "−1: Seek a non-Quintorius planeswalker card.",
				Cost:  effects.LoyaltyCost(-1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					q := ctx.TextSubtype("Quintorius")
					return effects.Seek{N: 1, Match: func(c game.Card) bool {
						return c.IsPlaneswalker() && !c.HasSubtype(q)
					}}.Apply(ctx)
				},
			},
			{
				Label:   "−3: Create a 2/2 colorless Wizard Soldier creature token named Cadet. Then put a +1/+1 counter on each creature you control.",
				Cost:    effects.LoyaltyCost(-3),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2},
				Effect: effects.Do(
					effects.CreateToken{Template: effects.TokenCard("2/2 colorless Wizard Soldier named Cadet"), N: 1},
					effects.PutCounterOnEachMatching{Match: effects.And(effects.Creature(), effects.YouControl()), Kind: game.CounterPlusOne, N: 1},
				),
			},
		},
	})
}
