package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ate-o'-Clock — Instant {2}{G} (Unknown Event, S82 gap batch f051, #6479):
//
//	"Populate. Proliferate. Investigate.
//	 Regenerate target creature.
//	 Replicate {2}{G} (When you cast this spell, copy it for each time you paid
//	 its replicate cost. You may choose new targets for the copy.)"
//
// Four instructions in order (CR 608.2c), each waiting for the answer of the
// one before: populate's pick of a creature token, proliferate's pick of
// permanents and players, a Clue, then the regeneration shield on the target.
// Replicate is the engine's: an optional repeatable cost and the copy trigger
// (Mists of Lórien's), and every copy runs all four.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "41236699-13c5-4d51-9265-2d24303bcc95",
		Name:          "Ate-o'-Clock",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerSurvive, Tokens: 1},
		Targets:       effects.TargetCreature("target creature"),
		OptionalCosts: []game.AdditionalCost{effects.ReplicateMana("{2}{G}", 20)},
		Triggered:     []game.TriggeredAbility{effects.Replicate()},
		OnResolve: effects.ResolveSteps(
			effects.Populate{},
			effects.Proliferate{},
			effects.Investigate{N: 1},
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.OldB808RegenerateTheTarget(ctx.Game, ctx.Item)
			}),
		),
	})
}
