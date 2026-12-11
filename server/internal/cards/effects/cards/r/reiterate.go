package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reiterate — Instant {1}{R}{R} (Time Spiral, #5596):
//
//	"Buyback {3} (You may pay an additional {3} as you cast this spell. If you
//	 do, put this card into your hand as it resolves.)
//	 Copy target instant or sorcery spell. You may choose new targets for the
//	 copy."
//
// Twincast in red with Allay's buyback (the shared additional cost, CR 702.27a):
// the copy and the new-target choice are CmdrB21CopyTheTargetSpell. A countered
// Reiterate does not return to hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "38394ee3-6726-4f91-bc25-36bce0c6aab9",
		Name:          "Reiterate",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerValue},
		OptionalCosts: []game.AdditionalCost{effects.Buyback("{3}")},
		Targets:       effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve:     effects.CmdrB21CopyTheTargetSpell,
	})
}
