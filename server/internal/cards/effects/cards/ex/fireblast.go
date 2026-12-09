package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fireblast — Instant {4}{R}{R}:
//
//	"You may sacrifice two Mountains rather than pay this spell's mana
//	 cost.
//	 Fireblast deals 4 damage to any target."
//
// A #1727 proof card: the sacrifice alternative cost paid from HAND,
// with no zone binding, which is the other half of the component
// Dread Return's flashback uses. The two Mountains are sacrificed with
// Fireblast already on the stack, so a countered Fireblast still costs
// them.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9dd7f27a-e862-47d7-9158-034cf4d353b8",
		Name:         "Fireblast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 4)), game.AnswerRemove),
		AlternativeCosts: []game.AlternativeCost{
			effects.SacrificeInstead(2, "two Mountains", 0, effects.HasSubtype("Mountain")),
		},
		OnResolve: effects.DamageToFirstTargetStep(4),
	})
}
