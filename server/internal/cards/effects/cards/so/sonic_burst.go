package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sonic Burst — Instant {1}{R} (Exodus, #5626):
//
//	"As an additional cost to cast this spell, discard a card at random.
//	 Sonic Burst deals 4 damage to any target."
//
// The random discard is DiscardAtRandomCost (discard_cost_forms.go): the
// engine draws the card from the rest of the hand as the cast is paid,
// after every other cost (CR 701.9b, 601.2h), and a hand with no other
// card can't pay it (CR 118.3). It is paid even if the spell is
// countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "144d42b8-5c44-4a36-9028-75229047e56c",
		Name:           "Sonic Burst",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardAtRandomCost(),
		Targets:        effects.TargetAny(),
		Purpose:        game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 4)), Answers: game.AnswerRemove},
		OnResolve:      effects.DamageToFirstTargetStep(4),
	})
}
