package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Molten Firebird — Creature — Phoenix {4}{R}, 2/2 (Time Spiral, #5595, S82 gap
// batch d083):
//
//	"Flying
//	 When this creature dies, return it to the battlefield under its owner's
//	 control at the beginning of the next end step and you skip your next draw
//	 step.
//	 {4}{R}: Exile this creature."
//
// Ivory Gargoyle's pair of abilities in red: the delayed return and the skipped
// draw step are one dies trigger, and the exile is an ordinary activated
// ability (the creature that has left, or come back as a new object, is not
// exiled, CR 400.7).
//
// No simplification.
func init() {
	const name = "Molten Firebird"
	effects.Register(effects.Spec{
		OracleID:        "e91ed165-b86f-45e8-95b4-bce79da4ab5a",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies(name+" — return it to the battlefield at the beginning of the next end step and you skip your next draw step",
				effects.OldB814ReturnItAtTheNextEndStepAndSkipYourNextDrawStep(name)),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}{R}: Exile this creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{4}{R}"),
			Effect:  effects.OldB814ExileThisCreature,
		}},
	})
}
