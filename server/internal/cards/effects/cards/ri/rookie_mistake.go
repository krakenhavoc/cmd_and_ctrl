package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rookie Mistake — Instant {U} (Core Set 2021, #5511):
//
//	"Until end of turn, target creature gets +0/+2 and another target
//	 creature gets -2/-0."
//
// Two clauses, the second Distinct from the first ("another"). Each is
// re-checked on its own as it resolves, so one that left in response
// doesn't stop the other.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e51680d1-3e6c-4d1b-9705-36f73d7328cf",
		Name:         "Rookie Mistake",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCreature("target creature"),
			effects.Distinct(effects.TargetCreature("another target creature")),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if t, ok := ctx.ClauseTarget(0); ok {
				if err := (effects.BoostUntilEOT{Target: t.ID, Toughness: 2, Label: "Rookie Mistake — +0/+2"}).Apply(ctx); err != nil {
					return err
				}
			}
			if t, ok := ctx.ClauseTarget(1); ok {
				return effects.BoostUntilEOT{Target: t.ID, Power: -2, Label: "Rookie Mistake — -2/-0"}.Apply(ctx)
			}
			return nil
		},
	})
}
