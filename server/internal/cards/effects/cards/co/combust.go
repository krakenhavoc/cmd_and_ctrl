package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Combust — Instant {1}{R}:
//
//	"This spell can't be countered.
//	 Combust deals 5 damage to target white or blue creature. The damage
//	 can't be prevented."
//
// Both riders are the spell's own: CantBeCountered, and its damage's
// "can't be prevented" (Spec.SpellDamageCantBePrevented, ADR 0107 §5),
// which the stack chip shows and the prevention gate reads as the
// damage is dealt.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "f1ba56e3-3d09-4610-88e7-8681b5736105",
		Name:                       "Combust",
		Completeness:               effects.CompletenessFull,
		CantBeCountered:            true,
		SpellDamageCantBePrevented: effects.Always(),
		Targets:                    effects.TargetCreature("target white or blue creature", effects.Or(effects.OfColor("W"), effects.OfColor("U"))),
		Purpose:                    effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 5)), game.AnswerRemove),
		OnResolve:                  effects.DamageToFirstTargetStep(5),
	})
}
