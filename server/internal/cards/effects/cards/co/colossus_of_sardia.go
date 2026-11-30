package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Colossus of Sardia — Artifact Creature — Golem {9}, 9/9 (Antiquities, S82 OLD b885, #5640):
//
//	"Trample
//	 This creature doesn't untap during your untap step.
//	 {9}: Untap this creature. Activate only during your upkeep."
//
// Basalt Monolith's untap-step restriction with the untap tied to your own upkeep (DuringYourUpkeep).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "9be9625e-b98b-416b-aac4-9f7b2dfbd39d",
		Name:                  "Colossus of Sardia",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"trample"},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		Activated: []effects.ActivatedAbility{{
			UntapSelf: true,
			Label:     "{9}: Untap this creature. Activate only during your upkeep.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      effects.ManaCost("{9}"),
			Condition: effects.DuringYourUpkeep(),
			Effect:    effects.B31UntapSelf,
		}},
	})
}
