package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chicken Egg — Creature — Egg {1}{R}, 0/1 (Unglued):
//
//	"At the beginning of your upkeep, roll a six-sided die. If you roll a
//	 6, sacrifice this creature and create a 4/4 red Giant Bird creature
//	 token."
//
// The roll goes through the dice door (so a replacement of it applies and
// "whenever you roll" sees it) and the rest waits for the result: on a 6
// the Egg is sacrificed, if it is still the permanent that rolled, and the
// Giant Bird is made either way (the two are separate instructions).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3593754d-df62-4ee0-80df-0c3fb057816a",
		Name:         "Chicken Egg",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Chicken Egg — roll a six-sided die", effects.Do(effects.RollDice{Sides: 6, N: 1, Then: chickenEggRolled})),
		},
	})
}

// chickenEggRolled is the clause after the die: a 6 hatches the Egg.
var chickenEggRolled = effects.DiceTail("dice/s82-old-f020-chicken-egg", func(ctx *effects.Context, rolls []int) error {
	if rolls[0] != 6 {
		return nil
	}
	if err := effects.SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item); err != nil {
		return err
	}
	return effects.CreateToken{Template: effects.TokenCard("4/4 red Giant Bird"), N: 1}.Apply(ctx)
})
