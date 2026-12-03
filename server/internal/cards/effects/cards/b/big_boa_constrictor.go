package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Big Boa Constrictor — Host Creature — Snake {3}{B}, 1/2 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, roll a six-sided die. Target opponent loses
//	 life equal to the result."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The opponent is chosen as the trigger goes on the stack and rides the roll's tail; a player who has left loses nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a0c78518-cc81-401b-87a1-b58af01a9aa6",
		Name:         "Big Boa Constrictor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Big Boa Constrictor — roll a six-sided die; target opponent loses life equal to the result", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				p, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				return effects.RollDice{Sides: 6, N: 1, Then: bigBoaRolled, TailCarry: []uuid.UUID{p}}.Apply(ctx)
			}),
				effects.TargetPlayer("target opponent", effects.Opponent()))),
		},
	})
}

// bigBoaRolled is the life loss. An on-disk key: never renamed, never
// reused.
var bigBoaRolled = effects.CardTail("dice/big-boa-constrictor-life-loss", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if x <= 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), o.Tail.Carry[0], -x)
})
