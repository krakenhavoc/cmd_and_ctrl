package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Adorable Kitten — Host Creature — Cat {W}, 1/1 (Unstable, #6479 f152):
//
//	"When this creature enters, roll a six-sided die. You gain life equal
//	 to the result."
//
// A host (S7-09, game/augment.go): the enters trigger is its host
// ability. The roll goes through the engine's dice door, so a dice
// replacement applies and the life gain waits for it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "748d5353-b66c-4d7a-8c55-0d28fefb1e2a",
		Name:         "Adorable Kitten",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Adorable Kitten — roll a six-sided die. You gain life equal to the result",
				effects.Do(effects.RollDice{Sides: 6, N: 1, Then: adorableKittenLife}))),
		},
	})
}

// adorableKittenLife gains life equal to the d6's result.
var adorableKittenLife = effects.DiceTail("dice/adorable-kitten-life", func(ctx *effects.Context, rolls []int) error {
	return effects.GainLife{Amount: rolls[0]}.Apply(ctx)
})
