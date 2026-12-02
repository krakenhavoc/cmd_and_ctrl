package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mistform Seaswift — Creature — Illusion {3}{U}, 3/1 (Legions, S82 OLD gap batch
// d035, #5609):
//
//	"Flying
//	 {1}: This creature becomes the creature type of your choice until end of
//	 turn.
//	 Morph {1}{U} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// The creature type is chosen as the ability resolves and replaces the Seaswift's
// creature types (CR 205.1a) until cleanup, the Illusion type included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "268f423e-b368-4561-ae24-db0f7ca775f4",
		Name:             "Mistform Seaswift",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: This creature becomes the creature type of your choice until end of turn.",
			Cost:    effects.ManaCost("{1}"),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.OldD035BecomesTypeOfYourChoice,
		}},
	})
}
