package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Super-Duper Death Ray — Instant {2}{R} (Unfinity, S82 GAP7 f177, #6479):
//
//	"Trample (This spell can deal excess damage to its target's controller.)
//	 Super-Duper Death Ray deals 4 damage to target creature."
//
// Trample on a spell is CR 702.19b's rule applied to the spell's damage, the
// way Toddler's Rage applies it to a blocker: lethal damage goes to the
// creature, taking into account damage already marked on it (CR 120.4a), and
// the rest goes to the creature's controller. Damage the creature is dealt is
// read before it lands, so a prevention shield on the creature does not turn
// into extra damage for its controller. The controller is read from the
// creature's last-known information, so a creature that left in response
// still sends all 4 to its controller (CR 608.2b makes the spell fizzle only
// if its one target is illegal, which this is not).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "741bddca-4b1f-48dd-b7f4-56984c2360f7",
		Name:         "Super-Duper Death Ray",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 4)), game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			_, err := effects.DamageExcessToControllerInstead(ctx, ctx.Source(), t.ID, 4)
			return err
		},
	})
}
