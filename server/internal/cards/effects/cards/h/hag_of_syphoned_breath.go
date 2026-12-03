package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Syphoned Breath — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons: Baldur's
// Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, each opponent loses 2 life and you gain 2 life."
//
// The drain is EachOpponentLosesLife then GainLife (Basilica Bell-Haunt's
// shape): each opponent loses 2 life and you gain 2 life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32a9dac0-247e-42d5-bfd3-465043515e12",
		Name:         "Hag of Syphoned Breath",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Syphoned Breath — each opponent loses 2 life and you gain 2 life", effects.Do(effects.EachOpponentLosesLife{N: 2}, effects.GainLife{Amount: 2})),
		},
	})
}
