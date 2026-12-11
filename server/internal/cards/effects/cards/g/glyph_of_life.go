package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glyph of Life — Instant {W} (Legends, S82 OLD batch 880, #5639):
//
//	"Choose target Wall creature. Whenever that creature is dealt damage by an
//	 attacking creature this turn, you gain that much life."
//
// A delayed triggered ability (CR 603.7) that fires on every damage event this
// turn (Repeats) which reaches the Wall the spell chose, from a creature that
// is attacking as the damage is dealt, and gains the caster that damage's
// amount: two attackers' damage is two triggers. The Wall must be a legal
// target as the spell resolves (CR 608.2b); a Wall that is a new object later
// is another creature and does not count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec450179-35e0-4d72-b42f-b507cbce03ad",
		Name:         "Glyph of Life",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.OnlyTargets("Wall", effects.TargetCreature("target Wall creature", effects.HasSubtype("Wall"))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return effects.DelayedOnEvent{
				Label:     "Glyph of Life — you gain life equal to the damage dealt to that Wall",
				On:        []game.EventKind{game.EventDealDamage},
				Condition: effects.OldB880WallDealtDamageByAttacker,
				Cards:     []uuid.UUID{t.ID},
				Body:      effects.OldB880GainThatMuchLife,
				Repeats:   true,
			}.Apply(ctx)
		},
	})
}
