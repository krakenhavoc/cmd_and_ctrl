package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Growth Spurt — Instant {1}{G} (Unstable, S82 gap7 batch f022):
//
//	"Roll a six-sided die. Target creature gets +X/+X until end of turn,
//	 where X is the result."
//
// The die goes through the dice door; the target rides the tail
// (RollDice.TailCarry) and the boost reads the result as the tail runs. A
// target that is no longer a legal one makes the whole spell do nothing
// (CR 608.2b), so the die is never rolled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ed835f6-fb5c-45b6-906b-a5d36bcc3742",
		Name:         "Growth Spurt",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit}), game.AnswerPump),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.RollDice{Sides: 6, N: 1, Then: growthSpurtRolled, TailCarry: []uuid.UUID{item.Targets[0].ID}}.Apply(ctx)
		},
	})
}

var growthSpurtRolled = effects.CardTail("dice/growth-spurt", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if len(o.Rolls) == 0 || x == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, o.Tail.Carry[0]); !ok {
		return nil
	}
	return effects.BoostUntilEOT{Target: o.Tail.Carry[0], Power: x, Toughness: x, Label: "Growth Spurt — +X/+X until end of turn"}.Apply(ctx)
})
