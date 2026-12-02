package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fury Charm — Instant {1}{R} (Time Spiral, #5595, S82 gap batch d083):
//
//	"Choose one —
//	 • Destroy target artifact.
//	 • Target creature gets +1/+1 and gains trample until end of turn.
//	 • Remove two time counters from target permanent or suspended card."
//
// A Charm's modal bullets (Piracy Charm), each with its own target clause and
// reading its own occurrence's target while it is still legal (CR 608.2b). The
// third bullet's target is Clockspinning's "permanent or suspended card"; it
// takes two time counters off, or all it has when it has fewer, and a suspended
// card whose last one comes off is cast as suspend says.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b86b1878-65a9-48df-9727-1e80683d7e86",
		Name:         "Fury Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Destroy target artifact.",
				effects.TargetPermanent("target artifact", effects.Artifact()), effects.DestroyTheModesTarget),
				game.Purpose{Answers: game.AnswerRemove}),
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets +1/+1 and gains trample until end of turn.",
				effects.TargetCreature("target creature"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					if err := effects.BoostTheModesTarget(1, 1, "Fury Charm — +1/+1 until end of turn")(item, ctx, occ); err != nil {
						return err
					}
					return effects.PlcGrantTheModesTarget("Fury Charm — trample until end of turn", "trample")(item, ctx, occ)
				}), effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1, "trample"))),
			effects.ModeDoing("Remove two time counters from target permanent or suspended card.",
				effects.TargetPermanentOrSuspendedCard(), effects.RemoveTwoTimeCountersFromTheModesTarget),
		),
	})
}
