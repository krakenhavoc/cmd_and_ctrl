package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Numbing Jellyfish — Host Creature — Jellyfish {3}{U}, 2/3 (Unstable,
// #6479 f155):
//
//	"When this creature enters, roll a six-sided die. Target player mills X
//	 cards, where X is the result."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The player is chosen as the trigger goes on the stack and rides the roll's
// tail; a player who has left mills nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "24b056cf-e4f0-4fca-bbde-6e452ebd2036",
		Name:         "Numbing Jellyfish",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Numbing Jellyfish — roll a six-sided die; target player mills X cards, where X is the result",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					return effects.RollDice{Sides: 6, N: 1, Then: numbingJellyfishRolled, TailCarry: []uuid.UUID{p}}.Apply(ctx)
				}),
				effects.TargetPlayer("target player"))),
		},
	})
}

// numbingJellyfishRolled is the mill: X cards from the carried player's
// library. An on-disk key.
var numbingJellyfishRolled = effects.CardTail("dice/numbing-jellyfish", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if len(o.Rolls) == 0 || x <= 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	return effects.MillCards{Player: o.Tail.Carry[0], N: x}.Apply(ctx)
})
