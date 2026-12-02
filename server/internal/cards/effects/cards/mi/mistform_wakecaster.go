package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mistform Wakecaster — Creature — Illusion {4}{U}, 2/3 (Legions, S82 OLD gap
// batch d035, #5609):
//
//	"Flying
//	 {1}: This creature becomes the creature type of your choice until end of
//	 turn.
//	 {2}{U}{U}, {T}: Choose a creature type. Each creature you control becomes
//	 that type until end of turn."
//
// The second ability sets the creature types (CR 205.1a) of every creature the
// controller has as it resolves, itself included (CR 611.2c), until cleanup.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7108f2a2-1541-4bbf-aeb8-2a892a6dc337",
		Name:            "Mistform Wakecaster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: This creature becomes the creature type of your choice until end of turn.",
				Cost:    effects.ManaCost("{1}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect:  effects.OldD035BecomesTypeOfYourChoice,
			},
			{
				Label:   "{2}{U}{U}, {T}: Choose a creature type. Each creature you control becomes that type until end of turn.",
				Cost:    effects.Plus(effects.ManaCost("{2}{U}{U}"), effects.TapCost()),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect:  effects.OldD035ChooseTypeYourCreaturesBecome,
			},
		},
	})
}
