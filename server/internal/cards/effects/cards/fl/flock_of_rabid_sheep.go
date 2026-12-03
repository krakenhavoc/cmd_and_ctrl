package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flock of Rabid Sheep — Sorcery {X}{G}{G} (Unglued, gap7 f047, #6479):
//
//	"Flip X coins. For each flip you win, create a 2/2 green Sheep creature
//	 token named Rabid Sheep."
//
// You call each of the X flips (CR 705, one call prompt for the set, the way
// Goblin Traprunner's three flips go), and each win is one token. With X = 0
// no coin is flipped and no token is made.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d3bb9cfe-08ec-4c32-846a-2c16b9675e97",
		Name:         "Flock of Rabid Sheep",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			ctx.Game.FlipCoinForEffect(game.CoinFlipSpec{
				Flipper:  item.Controller,
				Source:   item.SourceCardID,
				Question: "Flock of Rabid Sheep — call the coin flips",
				Coins:    x,
				ThenKey:  flockOfRabidSheepFlipped,
				Asked:    game.NewAskedItem(item),
			})
			return nil
		},
	})
}

// flockOfRabidSheepFlipped makes a Sheep for each flip won. An on-disk key:
// never renamed, never reused.
var flockOfRabidSheepFlipped = effects.CoinFlipThen("coin-flip/flock-of-rabid-sheep", func(ctx *effects.Context, r game.CoinFlipped) error {
	wins := 0
	for _, w := range r.Result.Won {
		if w {
			wins++
		}
	}
	return effects.CreateToken{Template: effects.TokenCard("2/2 green Sheep named Rabid Sheep"), N: wins}.Apply(ctx)
})
