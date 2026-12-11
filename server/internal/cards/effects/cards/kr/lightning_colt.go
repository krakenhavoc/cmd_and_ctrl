package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lightning Colt — Instant Creature — Horse {3}{R}{R}, 3/3 (Mystery Booster 2
// playtest, S82 gap7 f040, #6479):
//
//	"When Lightning Colt enters, it deals 3 damage to any target."
//
// A card that is both an instant and a creature: it is cast at instant speed
// (CR 304.5 / 601.3a read the Instant type), resolves onto the battlefield as a
// creature, and its enters trigger is Idol of the Deep King's with 3.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "93bc4e17-bd0e-4516-af6f-09a25712a323",
		Name:         "Lightning Colt",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Lightning Colt — 3 damage to any target", effects.SourceDealsDamageToEachLegalTarget(3)), effects.TargetAny()),
				effects.ForTargets(effects.DamageToTarget(0, 3))),
		},
	})
}
