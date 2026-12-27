package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blazing Blade Askari — Creature — Human Knight {2}{R}, 2/2 (Time Spiral,
// S82 OLD gap batch d093, #5596):
//
//	"Flanking
//	 {2}: This creature becomes colorless until end of turn."
//
// Flanking is the engine keyword trigger, and the colour change is Ancient
// Kavu's shared layer-5 effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a298b2aa-02e3-422a-8804-861fd6bb1068",
		Name:            "Blazing Blade Askari",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flanking"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: This creature becomes colorless until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{2}"),
			Effect:  effects.S82OldB645ThisBecomesColorless("Blazing Blade Askari"),
		}},
	})
}
