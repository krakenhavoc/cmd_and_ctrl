package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gift Horse — Artifact — Contraption (Unstable, S82 GAP7 f146, #6479):
//
//	"Whenever you crank this Contraption, roll two six-sided dice. Create a
//	 number of 1/1 red Goblin creature tokens equal to the difference
//	 between those results."
//
// The roll goes through the engine's dice door, so a replacement of the
// roll applies; the difference is the two kept results' (CR 706.2). Equal
// results make no token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fb3cb294-597b-48cd-8cae-3422f4cc0233",
		Name:         "Gift Horse",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Gift Horse", effects.Do(effects.RollDice{Sides: 6, N: 2, Then: giftHorseRolled})),
		},
	})
}

// giftHorseRolled makes the Goblins. An on-disk key.
var giftHorseRolled = effects.DiceTail("dice/s82-gap7-f146-gift-horse", func(ctx *effects.Context, rolls []int) error {
	if len(rolls) < 2 {
		return nil
	}
	n := max(rolls[0], rolls[1]) - min(rolls[0], rolls[1])
	if n <= 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: n}.Apply(ctx)
})
