package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Frozen Shade — Creature — Shade {2}{B}, 0/1 (Limited Edition Alpha, S82 OLD
// batch 903, #5642):
//
//	"{B}: This creature gets +1/+1 until end of turn."
//
// Battlefield Percher's pump row at +1/+1 for {B}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f75f9006-217d-4ec8-9c35-ceefe1c5ae4e",
		Name:         "Frozen Shade",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}: This creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
			Cost:    effects.ManaCost("{B}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Frozen Shade — +1/+1 until end of turn"),
		}},
	})
}
