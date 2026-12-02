package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aboshan, Cephalid Emperor — Legendary Creature — Octopus Noble {4}{U}{U}, 3/3
// (Odyssey, S82 gap batch d009, #5613):
//
//	"Tap an untapped Octopus you control: Tap target permanent.
//	 {U}{U}{U}: Tap all creatures without flying."
//
// The first cost taps any untapped Octopus, Aboshan included (it is not
// "another"; and a tap-symbol-free cost needs no haste, CR 302.6 covers only
// the {T} symbol). The second taps every creature without flying as it
// resolves, Aboshan's own included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4d44264-b276-4bd7-8fbe-6af292b08773",
		Name:         "Aboshan, Cephalid Emperor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Tap an untapped Octopus you control: Tap target permanent.",
				Cost:    effects.TapAnUntapped("an untapped Octopus you control", effects.OfCreatureType("Octopus")),
				Targets: effects.TargetPermanent("target permanent"),
				Effect:  effects.TapEachLegalTarget,
			},
			{
				Label:   "{U}{U}{U}: Tap all creatures without flying.",
				Purpose: game.Purpose{Answers: game.AnswerRestrict},
				Cost:    effects.ManaCost("{U}{U}{U}"),
				Effect:  effects.OldD009TapAllCreaturesWithoutFlying,
			},
		},
	})
}
