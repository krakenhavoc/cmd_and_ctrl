package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Remnants of Beleren — Artifact {1}{U} (Alchemy: Reality Fracture, Arena;
// S82 GAP10 batch j001, #6479):
//
//	"If you would empower Jace, you may instead put that many loyalty
//	 counters on a Jace you control.
//	 {T}: Empower Jace 1.
//	 {1}{U}, {T}: Draft a card from the Beleren Spellbook."
//
// The replacement is EmpowerJace's own (empower_jace.go,
// RegisterEmpowerJaceInstead): every Empower Jace its controller would
// perform — this card's, or any other card's — first asks whether the
// counters go on a Jace they control (a Jace planeswalker card or token)
// instead; choosing none empowers Jace as printed. The spellbook is the
// published list (spellbooks.go).
//
// No simplification.
func init() {
	const oracleID = "39979a38-49c2-4cb7-bb31-9c31a8ca1ed1"
	effects.RegisterEmpowerJaceInstead(oracleID)
	effects.Register(effects.Spec{
		OracleID:     oracleID,
		Name:         "Remnants of Beleren",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Empower Jace 1.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect:  effects.Do(effects.EmpowerJace{N: 1}),
			},
			{
				Label:   "{1}{U}, {T}: Draft a card from the Beleren Spellbook.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.TapCost()),
				Effect:  effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Remnants of Beleren")}),
			},
		},
	})
}
