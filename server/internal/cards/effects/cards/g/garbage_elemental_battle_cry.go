package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Garbage Elemental (the Battle cry one) — Creature — Elemental {4}{R}, 3/2
// (Unstable, S82 gap7 f027):
//
//	"Battle cry
//	 When this creature enters, roll two six-sided dice. Create a number of
//	 1/1 red Goblin creature tokens equal to the difference between those
//	 results."
//
// Both dice are one roll through the one dice door; the difference is the
// larger kept result less the smaller, so a pair that shows the same number
// makes no Goblins.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f10e977-25b5-4505-a56c-65bf1dfca64a",
		Name:         "Garbage Elemental",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 5},
		Triggered: []game.TriggeredAbility{
			effects.BattleCry("Garbage Elemental"),
			effects.WhenThisEnters("Garbage Elemental — roll two six-sided dice; create Goblins equal to the difference",
				effects.Do(effects.RollDice{Sides: 6, N: 2, Then: garbageElementalBattleCryRolled})),
		},
	})
}

// garbageElementalBattleCryRolled makes the Goblins. An on-disk key.
var garbageElementalBattleCryRolled = effects.CardTail("dice/garbage-elemental-battle-cry-goblins", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) < 2 {
		return nil
	}
	n := o.Rolls[0] - o.Rolls[1]
	if n < 0 {
		n = -n
	}
	if n == 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: n}.Apply(ctx)
})
