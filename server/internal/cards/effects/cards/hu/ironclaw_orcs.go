package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ironclaw Orcs — Creature — Orc {1}{R}, 2/2 (Limited Edition Alpha, S82 OLD
// batch 904, #5642):
//
//	"This creature can't block creatures with power 2 or greater."
//
// Goblin Mutant's block rule at power 2.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c645a616-0d7d-416c-b5f3-057b3a1666a0",
		Name:         "Ironclaw Orcs",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBlockAttackers(effects.OnSelf(), effects.OnMatching(effects.And(effects.Creature(), effects.PowerGE(2))),
				"it can't block creatures with power 2 or greater"),
		},
	})
}
