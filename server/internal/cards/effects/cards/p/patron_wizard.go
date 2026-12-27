package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patron Wizard — Creature — Human Wizard {U}{U}{U}, 2/2 (Secret Lair Drop):
//
//	"Tap an untapped Wizard you control: Counter target spell unless its controller
//	 pays {1}."
//
// Azami's cost (a tap of any untapped Wizard its controller controls, itself and a
// summoning-sick one included, CR 302.6; it does not target) with the Spiketail
// Drakes' ability body: the spell's controller is asked to pay {1} as the ability
// resolves; a spell that has left the stack by then makes the ability do nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d70b4fe-7aaf-4ffd-920c-023b44707e1f",
		Name:         "Patron Wizard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped Wizard you control: Counter target spell unless its controller pays {1}.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
			Cost:    effects.TapAnUntapped("an untapped Wizard you control", effects.HasSubtype("Wizard")),
			Targets: effects.TargetSpell("target spell"),
			Effect:  effects.CounterTheTargetSpellUnlessPaid("Patron Wizard", "{1}"),
		}},
	})
}
