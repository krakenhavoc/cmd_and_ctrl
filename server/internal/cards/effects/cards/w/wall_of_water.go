package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Water — Creature — Wall {1}{U}{U}, 0/5 (Limited Edition Alpha, S82 OLD
// batch 903, #5642):
//
//	"Defender
//	 {U}: This creature gets +1/+0 until end of turn."
//
// Battlefield Percher's pump row (the shared ThisGetsUntilEndOfTurn body, ending
// in the cleanup step, CR 514.2) at +1/+0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "608cc65c-f99a-4ca3-be24-190d2556b411",
		Name:            "Wall of Water",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}: This creature gets +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Cost:    effects.ManaCost("{U}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Wall of Water — +1/+0 until end of turn"),
		}},
	})
}
