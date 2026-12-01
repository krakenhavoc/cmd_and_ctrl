package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sunglasses of Urza — Artifact {3} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"You may spend white mana as though it were red mana."
//
// The narrow spend-as-though static (CR 609.4b, #6202): white mana you
// have may pay a red part of a cost, for spells and abilities alike. It
// only widens what pays red; red mana still pays red, and white still pays
// white and generic costs.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "eea64b1f-d6a9-4f72-8612-efab4b124b63",
		Name:          "Sunglasses of Urza",
		Completeness:  effects.CompletenessFull,
		AnyColorSpend: effects.YouMaySpendColorAsColor("W", "R"),
	})
}
