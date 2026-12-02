package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Krazy Kow — Creature — Cow {3}{R}, 3/3 (Unglued):
//
//	"At the beginning of your upkeep, roll a six-sided die. If you a roll
//	 a 1, sacrifice this creature and it deals 3 damage to each creature
//	 and each player."
//
// On a 1 the Kow is sacrificed, if it is still the permanent that rolled,
// and then it deals 3 damage as one event to every creature and every
// player (the Kow's own controller included), as the Kow last existed
// (CR 113.7a, 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b0ae835-df89-4b02-9fe6-0ae2f66405bd",
		Name:         "Krazy Kow",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.AtYourUpkeep("Krazy Kow — roll a six-sided die", effects.Do(effects.RollDice{Sides: 6, N: 1, Then: krazyKowRolled})),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}}),
		},
	})
}

// krazyKowRolled is the clause after the die: a 1 sacrifices the Kow, which
// then deals its 3 damage.
var krazyKowRolled = effects.DiceTail("dice/s82-old-f020-krazy-kow", func(ctx *effects.Context, rolls []int) error {
	if rolls[0] != 1 {
		return nil
	}
	if err := effects.SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item); err != nil {
		return err
	}
	return effects.B23DamageEachCreatureAndEachPlayer(ctx, 3)
})
