package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Warrior — Creature — Elf Warrior {G}{G}, 2/3 (Onslaught): a
// vanilla creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da587161-da7e-48ae-8af6-7f02ee71afd8",
		Name:         "Elvish Warrior",
		Completeness: effects.CompletenessFull,
	})
}
