package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Firebug — Creature — Goblin {1}{R}, 2/2 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"When this creature leaves the battlefield, sacrifice a land."
//
// Any exit triggers it (CR 603.6c): dying, bounce or exile. Its controller
// chooses which land to sacrifice as it resolves, and nothing happens with no
// land.
//
// No simplification.
func init() {
	const label = "Goblin Firebug — sacrifice a land"
	effects.Register(effects.Spec{
		OracleID:     "ee337677-d898-40a5-9453-405d07ec12b1",
		Name:         "Goblin Firebug",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.WhenThisLeaves(label, effects.OldD034SacrificeALand(label))},
	})
}
