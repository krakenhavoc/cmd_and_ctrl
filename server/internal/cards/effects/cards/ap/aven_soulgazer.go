package cardsap

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Aven Soulgazer — Creature — Bird Cleric {3}{W}{W}, 3/3 (Onslaught, #5610):
//
//	"Flying
//	 {2}{W}: Look at target face-down creature."
//
// Flying is a printed keyword; the look is Smoke Teller's: a face-down creature
// anywhere on the battlefield, re-checked as the ability resolves (CR 608.2b),
// seen privately by the activator.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e7ac8c1d-d298-4d57-8e0e-c60c7e61b247",
		Name:            "Aven Soulgazer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}: Look at target face-down creature.",
			Cost:    effects.ManaCost("{2}{W}"),
			Targets: effects.TargetCreature("target face-down creature", effects.FaceDown()),
			Effect:  effects.OldD039LookAtTargetFaceDownCreature,
		}},
	})
}
