package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Argivian Blacksmith — Creature — Human Artificer {1}{W}{W}, 2/2 (Antiquities,
// S82 OLD batch 884, #5640):
//
//	"{T}: Prevent the next 2 damage that would be dealt to target artifact
//	 creature this turn."
//
// Benevolent Ancestor's shield at two points (CR 615.7) on an artifact creature,
// the type read through the layers as the target is chosen and again as it
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "80240b6b-d20d-4dfb-a2c5-c272c3b43a70",
		Name:         "Argivian Blacksmith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Prevent the next 2 damage that would be dealt to target artifact creature this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target artifact creature", effects.Artifact()),
			Effect:  effects.PreventNextDamageToTheTarget("Argivian Blacksmith", 2),
		}},
	})
}
