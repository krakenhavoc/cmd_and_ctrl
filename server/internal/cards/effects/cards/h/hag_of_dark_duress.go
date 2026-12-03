package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Dark Duress — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons: Baldur's
// Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, each opponent discards a card."
//
// Ripclaw Wrangler's each-opponent discard: every opponent still in the game chooses and discards one card (CR 701.9), in APNAP order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "484e8e49-e604-4721-95a4-dd69eb11d4c6",
		Name:         "Hag of Dark Duress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Dark Duress — each opponent discards a card", effects.EachOpponentDiscardsOne),
		},
	})
}
