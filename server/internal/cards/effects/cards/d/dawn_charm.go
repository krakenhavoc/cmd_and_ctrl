package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dawn Charm — Instant {1}{W} (Commander Legends, S82 older-set gap c006, #5507):
//
//	"Choose one —
//	 • Prevent all combat damage that would be dealt this turn.
//	 • Regenerate target creature.
//	 • Counter target spell that targets you."
//
// Root Snare's prevention, a regeneration shield (CR 701.19a) on the target
// creature, and Psychic Rebuttal's "spell that targets you" clause (read from the
// candidate spell's announced targets) with a plain counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a8f5cfa7-4956-4182-8e44-acf3493239f0",
		Name:         "Dawn Charm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPrevent | game.AnswerSurvive | game.AnswerRemove, PreventsOnlyCombatDamage: true},
		Modes: effects.ChooseOne(
			effects.Mode("Prevent all combat damage that would be dealt this turn."),
			effects.Mode("Regenerate target creature.", effects.TargetCreature("target creature")),
			effects.Mode("Counter target spell that targets you.",
				effects.TargetSpell("target spell that targets you", effects.OldB318SpellTargetsYou)),
		),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.HasMode(0) {
					return nil
				}
				return effects.PreventAllCombatDamageThisTurn{Label: "Dawn Charm: prevent combat damage"}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.HasMode(1) {
					return nil
				}
				legal := ctx.LegalTargets()
				if len(legal) == 0 {
					return nil
				}
				return effects.Regenerate{Target: legal[0].ID}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.HasMode(2) {
					return nil
				}
				legal := ctx.LegalTargets()
				if len(legal) == 0 {
					return nil
				}
				return effects.CounterTarget{StackID: legal[0].ID}.Apply(ctx)
			}),
		),
	})
}
