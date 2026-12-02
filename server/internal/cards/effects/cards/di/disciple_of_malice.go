package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Disciple of Malice — Creature — Human Cleric {1}{B}, 1/2 (Onslaught):
//
//	"Protection from white
//	 Cycling {2}"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "63d92baf-0007-4519-a5bc-d189448ea126",
		Name:            "Disciple of Malice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from white"},
		Activated:       []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
