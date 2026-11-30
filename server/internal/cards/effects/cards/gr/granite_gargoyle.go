package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Granite Gargoyle — Creature — Gargoyle {2}{R}, 2/2 (Limited Edition Alpha, S82
// OLD batch 903, #5642):
//
//	"Flying
//	 {R}: This creature gets +0/+1 until end of turn."
//
// Basalt Gargoyle's pump row without echo.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ef5248d4-4cd1-447c-bdcc-78a09a67d923",
		Name:            "Granite Gargoyle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gets +0/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Toughness: 1}},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(0, 1, "Granite Gargoyle — +0/+1 until end of turn"),
		}},
	})
}
