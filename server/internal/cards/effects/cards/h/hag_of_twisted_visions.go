package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Twisted Visions — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons: Baldur's
// Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, scry 2."
//
// Scry 2 is the engine's keyed scry; the controller puts any number of the two on the bottom and the rest back on top in any order (CR 701.22).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c28fcb1c-3234-4a2a-b43c-737b81219dc8",
		Name:         "Hag of Twisted Visions",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Twisted Visions — scry 2", effects.Do(effects.Scry{N: 2})),
		},
	})
}
