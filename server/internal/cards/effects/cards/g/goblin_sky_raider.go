package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Sky Raider — Creature — Goblin Warrior {2}{R}, 1/2 (Onslaught):
// "Flying".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9e0ebf3b-9295-43a9-9b5c-4ffac6a6b630",
		Name:            "Goblin Sky Raider",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
