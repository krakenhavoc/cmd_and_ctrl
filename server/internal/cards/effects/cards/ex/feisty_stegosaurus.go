package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feisty Stegosaurus — Host Creature — Dinosaur {4}{R}, 2/1 (Unstable, #6479
// f154):
//
//	"When this creature enters, roll a six-sided die. This creature deals
//	 damage equal to the result to target creature an opponent controls."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The target is chosen as the trigger goes on the stack, the die is rolled as
// it resolves, and the target rides the roll's tail; a target that has left
// or become illegal takes nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a693ec4c-14cf-4ad8-b58f-d21936bd72cb",
		Name:         "Feisty Stegosaurus",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Feisty Stegosaurus — roll a six-sided die; it deals damage equal to the result to target creature an opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.RollDice{Sides: 6, N: 1, Then: stegosaurusRolled, TailCarry: []uuid.UUID{target}}.Apply(ctx)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))),
		},
	})
}

// stegosaurusRolled is the damage: the roll's result from this creature to
// the carried target. An on-disk key.
var stegosaurusRolled = effects.CardTail("dice/feisty-stegosaurus", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if len(o.Rolls) == 0 || x <= 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	if !effects.OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: o.Tail.Carry[0], Amount: x}.Apply(ctx)
})
