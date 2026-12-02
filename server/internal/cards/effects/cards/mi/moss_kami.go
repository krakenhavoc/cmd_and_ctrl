package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moss Kami — Creature — Spirit {5}{G}, 5/5 (Champions of Kamigawa, S82 OLD
// gap batch d113, #5603):
//
//	"Trample"
//
// Trample is printed engine data; there is no other text.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3ddd58a3-85f6-40ba-812f-057c0c4417a7",
		Name:            "Moss Kami",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
	})
}
