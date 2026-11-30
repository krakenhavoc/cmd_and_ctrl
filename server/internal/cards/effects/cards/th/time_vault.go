package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Time Vault — Artifact {2} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"This artifact enters tapped.
//	 This artifact doesn't untap during your untap step.
//	 If you would begin your turn while this artifact is tapped, you may skip
//	 that turn instead. If you do, untap this artifact.
//	 {T}: Take an extra turn after this one."
//
// Four clauses on the engine's seams: the entry replacement (SelfEntersTapped),
// Grim Monolith's untap-step restriction, the engine's optional turn skip
// (TurnSkipOffers, #6226, CR 614.10: the offer is asked of the controller as the
// turn is about to begin, and a yes untaps the Vault), and Time Walk's extra turn
// (YouTakeAnExtraTurn) as the {T} ability's whole effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "99d4d99d-cf56-45aa-aa39-a250695612f2",
		Name:                  "Time Vault",
		Completeness:          effects.CompletenessFull,
		Replacements:          []game.ReplacementEffect{effects.SelfEntersTapped()},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		TurnSkipOffers: []game.TurnSkipOffer{{
			WhileTapped: true,
			UntapSource: true,
			Label:       "If you would begin your turn while this artifact is tapped, you may skip that turn instead. If you do, untap this artifact.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Take an extra turn after this one.",
			Purpose: game.Purpose{ExtraTurns: 1, Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  effects.YouTakeAnExtraTurnEffect,
		}},
	})
}
