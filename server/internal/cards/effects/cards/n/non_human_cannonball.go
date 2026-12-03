package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Non-Human Cannonball — Artifact Creature — Clown Robot {2}{R}, 4/3
// (Unfinity, S82 gap7 batch f024):
//
//	"When this creature dies, roll a six-sided die. If the result is 4 or
//	 less, this creature deals that much damage to you."
//
// The damage is dealt by the Cannonball as it last existed (CR 608.2h), to
// its controller as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4f3d013-d9e3-47bc-a615-b25f2c932b7c",
		Name:         "Non-Human Cannonball",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Non-Human Cannonball — roll a six-sided die; on a 4 or less it deals that much damage to you",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: nonHumanCannonballRolled}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var nonHumanCannonballRolled = effects.CardTail("dice/non-human-cannonball", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	if r := effects.DiceResult(o); r >= 1 && r <= 4 {
		return ctx.Game.DealDamageToPlayerForEffect(ctx.Source(), ctx.Controller(), r)
	}
	return nil
})
