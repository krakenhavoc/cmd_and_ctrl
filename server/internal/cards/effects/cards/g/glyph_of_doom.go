package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glyph of Doom — Instant {B} (Legends, S82 OLD batch 876, #5639):
//
//	"Choose target Wall creature. At this turn's next end of combat, destroy all
//	 creatures that were blocked by that creature this turn."
//
// Gaze of the Gorgon's delayed trigger (CR 603.7) for the blocked side only: scheduled for the
// next end of combat step of this turn, never firing if no end of combat is left, and reading
// this turn's block pairs as it resolves (OldB876GlyphOfDoomBody), so a creature the Wall blocked is
// destroyed even when the Wall has since left. An illegal target as the spell resolves does
// nothing (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3b3e02f-c75d-4cd6-8c57-d85ce00975fb",
		Name:         "Glyph of Doom",
		Completeness: effects.CompletenessFull,
		Targets:      effects.OnlyTargets("Wall", effects.TargetCreature("target Wall creature", effects.OfSubtype("Wall"))),
		Purpose:      effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}}, game.AnswerRemove),
		OnResolve: effects.ResolveSteps(effects.Instruction(func(ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			return effects.ScheduleDelayedTrigger{
				At:           game.StepEndCombat,
				Label:        "Glyph of Doom — destroy all creatures that were blocked by that creature this turn",
				Cards:        []uuid.UUID{t.ID},
				Body:         effects.OldB876GlyphOfDoomBody,
				Params:       game.EffectParams{Amount: effects.EndCombatsBegunThisTurn(ctx.Game)},
				EachThisTurn: true,
			}.Apply(ctx)
		})),
	})
}
