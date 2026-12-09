package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sonic Seizure — Instant {R} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard a card at random.
//	 Sonic Seizure deals 3 damage to any target."
//
// Sonic Burst's cost (DiscardAtRandomCost: the engine draws the card as the
// cast is paid, CR 701.9b, 601.2h; a hand with no other card can't pay it)
// and Lightning Bolt's body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "f43c68f1-97ac-47a4-82d3-a41277259388",
		Name:           "Sonic Seizure",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardAtRandomCost(),
		Targets:        effects.TargetAny(),
		Purpose:        effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 3)), game.AnswerRemove),
		OnResolve:      effects.DamageToFirstTargetStep(3),
	})
}
