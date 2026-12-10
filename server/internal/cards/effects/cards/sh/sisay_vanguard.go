package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sisay — Vanguard (Vanguard, hand -2, life -3):
//
//	"Whenever you tap a land for mana, add one mana of any type that land produced."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "63ddd795-b876-4546-a405-7154625d4b4c",
		Name:         "Sisay",
		Completeness: effects.CompletenessFull,
		ManaTriggers: []game.ManaTrigger{
			effects.WheneverYouTapALandForMana(
				"Sisay — add one mana of any type that land produced",
				effects.AddsOneManaOfAnyTypeProduced()),
		},
	})
}
