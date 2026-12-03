package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Death's Legion — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons: Baldur's
// Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, create a 1/1 black Skeleton creature token."
//
// The token is the table's 1/1 black Skeleton.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "040cbd08-7c8c-46c4-9ab6-d7ec0c43f9d2",
		Name:         "Hag of Death's Legion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hag of Death's Legion — create a 1/1 black Skeleton creature token", effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black Skeleton"), N: 1})),
		},
	})
}
