package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Garbage Elemental (the Cascade one) — Creature — Elemental {4}{R}, 3/3
// (Unstable, S82 gap7 f027):
//
//	"Cascade
//	 When this creature enters, roll a six-sided die. This creature deals
//	 damage equal to the result to target opponent or planeswalker."
//
// The target is chosen as the trigger goes on the stack, before the die is
// rolled; the die is the roll's tail's, and the damage is dealt by this
// creature (its last-known information if it has left, CR 608.2h) to the
// target if it is still legal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20593b29-2987-4b3b-8956-66f91dfe8a13",
		Name:         "Garbage Elemental",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Cascade(),
			effects.Targeting(effects.WhenThisEnters("Garbage Elemental — roll a six-sided die; it deals that much damage to target opponent or planeswalker",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: garbageElementalCascadeRolled}.Apply(effects.NewContext(g, item))
				}), effects.TargetOpponentOrPlaneswalker()),
		},
	})
}

// garbageElementalCascadeRolled deals the damage. An on-disk key.
var garbageElementalCascadeRolled = effects.CardTail("dice/garbage-elemental-cascade-damage", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	n := effects.DiceResult(o)
	for _, t := range ctx.LegalTargets() {
		return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: n}.Apply(ctx)
	}
	return nil
})
