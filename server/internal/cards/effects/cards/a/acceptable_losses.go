package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Acceptable Losses — Sorcery {3}{R} (Odyssey, S82 gap batch d009, #5613):
//
//	"As an additional cost to cast this spell, discard a card at random.
//	 Acceptable Losses deals 5 damage to target creature."
//
// Sonic Burst's random discard (DiscardAtRandomCost, CR 701.9b, 601.2h) with a
// creature-only target and five damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "2b6d95b5-0680-43ae-9ff3-8e287a9eb837",
		Name:           "Acceptable Losses",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardAtRandomCost(),
		Targets:        effects.TargetCreature("target creature"),
		Purpose:        game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 5)), Answers: game.AnswerRemove},
		OnResolve:      effects.DamageToFirstTargetStep(5),
	})
}
