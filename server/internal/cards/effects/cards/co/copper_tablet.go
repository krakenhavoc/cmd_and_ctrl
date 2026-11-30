package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Copper Tablet — Artifact {2} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"At the beginning of each player's upkeep, this artifact deals 1 damage to
//	 that player."
//
// Roiling Vortex's upkeep trigger for every player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "16d1023b-2162-4010-8bf4-218dbe7c99a0",
		Name:         "Copper Tablet",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.OldB900EachPlayersUpkeepDamage("Copper Tablet", 1)},
	})
}
