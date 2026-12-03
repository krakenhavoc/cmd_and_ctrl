package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Box of Free-Range Goblins — Sorcery {4}{R}{R} (Unstable, S82 gap7 f026):
//
//	"Roll a six-sided die. Create a number of 1/1 red Goblin creature tokens
//	 equal to the result."
//
// The d6 goes through the one dice door and the tokens are made in its tail,
// as many as the result (CR 706.2: the sum of the natural result and any
// modifier on the roll). A result of zero or less makes none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "017f1f83-18a8-4523-917d-98f6ca7838b7",
		Name:         "Box of Free-Range Goblins",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 6},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 1, Then: boxOfFreeRangeGoblinsRolled}.Apply(ctx)
		},
	})
}

// boxOfFreeRangeGoblinsRolled makes the Goblins. An on-disk key.
var boxOfFreeRangeGoblinsRolled = effects.CardTail("dice/box-of-free-range-goblins-tokens", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	n := effects.DiceResult(o)
	if n <= 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: n}.Apply(ctx)
})
