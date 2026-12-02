package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Keeneye Aven — Creature — Bird Soldier {3}{U}, 2/3 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"Flying
//	 Cycling {2} ({2}, Discard this card: Draw a card.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "86b7ff68-0bd9-4fc9-9803-fde2d4a2f59b",
		Name:            "Keeneye Aven",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
