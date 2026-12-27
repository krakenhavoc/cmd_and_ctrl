package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soratami Savant — Creature — Moonfolk Wizard {2}{U}{U}, 2/2 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {3}, Return a land you control to its owner's hand: Counter target spell
//	 unless its controller pays {3}."
//
// Spiketail Drake's counter with Mindsweeper's cost.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "33cbb650-a756-4e06-8b18-6cc97b2340b4",
		Name:            "Soratami Savant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, Return a land you control to its owner's hand: Counter target spell unless its controller pays {3}.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.ReturnAPermanentToHand("a land you control", effects.Land())),
			Targets: effects.TargetSpell("target spell"),
			Effect:  effects.CounterTheTargetSpellUnlessPaid("Soratami Savant", "{3}"),
		}},
	})
}
