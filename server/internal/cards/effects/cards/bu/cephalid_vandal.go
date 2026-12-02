package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cephalid Vandal — Creature — Octopus Rogue {1}{U}, 1/1 (Torment, S82 gap d002,
// #5612):
//
//	"At the beginning of your upkeep, put a shred counter on this creature. Then
//	 mill a card for each shred counter on this creature."
//
// Roc Hatchling's upkeep counter, with the mill read after the counter is on.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f48dae33-ebf9-41ee-a61e-7573a2733db2",
		Name:         "Cephalid Vandal",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Cephalid Vandal — put a shred counter on this creature, then mill a card for each shred counter on it",
				effects.S82OldD002VandalUpkeep),
		},
	})
}
