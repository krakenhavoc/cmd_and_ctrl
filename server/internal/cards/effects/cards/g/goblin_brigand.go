package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Brigand — Creature — Goblin Warrior {1}{R}, 2/2 (Scourge, S82 older-set
// gap d028, #5608):
//
//	"This creature attacks each combat if able."
//
// Alpine Guide's attack requirement.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22134489-efce-4903-9f14-37a2248e8546",
		Name:         "Goblin Brigand",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttacksEachCombat()},
	})
}
