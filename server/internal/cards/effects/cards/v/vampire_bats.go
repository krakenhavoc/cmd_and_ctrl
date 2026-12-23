package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vampire Bats — Creature — Bat {B}, 0/1 (Legends, S82 OLD batch 872):
//
//	"Flying
//	 {B}: This creature gets +1/+0 until end of turn. Activate no more than twice
//	 each turn."
//
// Pit Imp's pump and its limit (AtMostNActivationsPerTurn: announcements this
// turn, CR 602.1b).
//
// No simplification.
func init() {
	const label = "{B}: This creature gets +1/+0 until end of turn. Activate no more than twice each turn."
	effects.Register(effects.Spec{
		OracleID:        "da66f1db-0fde-4112-ae8e-0e63fc686835",
		Name:            "Vampire Bats",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label: label,
			// passaudit9 (#7277): the body, so smart auto-pass reads a pump that
			// raises only this creature's power (#7194).
			Purpose:   game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Cost:      effects.ManaCost("{B}"),
			Condition: effects.AtMostNActivationsPerTurn(label, 2),
			Effect:    effects.ThisGetsUntilEndOfTurn(1, 0, "Vampire Bats — +1/+0 until end of turn"),
		}},
	})
}
