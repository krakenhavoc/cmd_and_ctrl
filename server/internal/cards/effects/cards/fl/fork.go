package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fork — Instant {R}{R} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Copy target instant or sorcery spell, except that the copy is red. You
//	 may choose new targets for the copy."
//
// Reverberate's copy under the caster's control with the new-targets prompt
// (CR 707.10c), the "except that the copy is red" being a copiable-values
// edit (CR 707.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50c53ae0-51ba-4046-ac74-87c65e688032",
		Name:         "Fork",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			return effects.CopySpell{
				StackID:          item.Targets[0].ID,
				Controller:       ctx.Controller(),
				ChooseNewTargets: true,
				Except:           func(v *game.PrintedValues) { v.Colors = []string{"R"} },
			}.Apply(ctx)
		},
	})
}
