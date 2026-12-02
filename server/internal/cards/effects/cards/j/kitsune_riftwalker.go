package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kitsune Riftwalker — Creature — Fox Wizard {1}{W}{W}, 2/1 (Champions of
// Kamigawa, #5603):
//
//	"Protection from Spirits and from Arcane"
//
// Two protection abilities (CR 702.16m): from sources that are Spirits, and
// from sources that are Arcane (an Arcane spell on the stack). Each makes the
// Riftwalker immune to damage, enchanting/equipping, blocking by, and
// targeting by such a source (DEBT), read through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "87e44296-6c79-4065-aa54-33e508293a79",
		Name:            "Kitsune Riftwalker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from Spirits", "protection from Arcane"},
	})
}
