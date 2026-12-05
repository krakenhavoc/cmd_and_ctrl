package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thud-for-Duds — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, roll two six-sided dice. This
//	 Contraption deals damage to target creature equal to the difference
//	 between those results."
//
// The target is chosen as the trigger goes on the stack (CR 603.3d) and rides the roll's tail; the damage is the absolute difference of the two dice (no damage on a tie), dealt by this Contraption as it last existed if it has left (CR 608.2h). A target that has gone is dealt nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "47ae3ff3-9f10-4901-97c3-d1bb090382ab",
		Name:         "Thud-for-Duds",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Thud-for-Duds", thudForDudsResolve), effects.TargetCreature("target creature")),
		},
	})
}

func thudForDudsResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.RollDice{Sides: 6, N: 2, Then: thudForDudsRolled, TailCarry: []uuid.UUID{t.ID}}.Apply(ctx)
}

// thudForDudsRolled is the damage. An on-disk key: never renamed, never
// reused.
var thudForDudsRolled = effects.CardTail("dice/thud-for-duds-damage", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) < 2 || len(o.Tail.Carry) == 0 {
		return nil
	}
	amount := o.Rolls[0] - o.Rolls[1]
	if amount < 0 {
		amount = -amount
	}
	return effects.DealDamage{Source: ctx.Source(), Target: o.Tail.Carry[0], Amount: amount}.Apply(ctx)
})
