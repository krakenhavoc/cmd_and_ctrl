package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Daru Healer — Creature — Human Cleric {2}{W}, 1/2 (Onslaught, #5610):
//
//	"{T}: Prevent the next 1 damage that would be dealt to any target this turn.
//	 Morph {W}"
//
// Benevolent Ancestor's one-use shield of 1 on the target, until end of turn
// (CR 615.7), and the shared morph keyword. Face down the Healer has no ability
// (CR 708.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "630b1685-d0c9-4d94-97dc-70058fb52e5d",
		Name:             "Daru Healer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{W}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Prevent the next 1 damage that would be dealt to any target this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Effect:  effects.PreventNextOneDamageToTheTarget("Daru Healer"),
		}},
	})
}
