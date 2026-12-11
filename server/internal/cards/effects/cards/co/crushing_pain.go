package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crushing Pain — Instant — Arcane {1}{R} (Champions of Kamigawa, S82 #5603):
//
//	"Crushing Pain deals 6 damage to target creature that was dealt damage
//	 this turn."
//
// The target clause carries "was dealt damage this turn" (Bitter Downfall's
// DealtDamageThisTurn predicate), judged at announce and again at
// resolution (CR 608.2b), so a creature that was never damaged is refused.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "34424168-1353-46a9-9e60-d09a344c3573",
		Name:         "Crushing Pain",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature that was dealt damage this turn", effects.DealtDamageThisTurn()),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 6)), game.AnswerRemove),
		OnResolve:    effects.DamageToFirstTargetStep(6),
	})
}
