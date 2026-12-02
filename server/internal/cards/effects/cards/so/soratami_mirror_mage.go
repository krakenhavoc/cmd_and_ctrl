package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soratami Mirror-Mage — Creature — Moonfolk Wizard {3}{U}, 2/1 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {3}, Return three lands you control to their owner's hand: Return target
//	 creature to its owner's hand."
//
// Mindsweeper's cost with a count of three, paid as the ability is activated.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "03e1cdd5-b687-4dc0-967e-244b70f5ed15",
		Name:            "Soratami Mirror-Mage",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, Return three lands you control to their owner's hand: Return target creature to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.ReturnNToHand(3, "three lands you control", effects.Land())),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldD118BounceTheTarget,
		}},
	})
}
