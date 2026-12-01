package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Glowrider — Creature — Human Cleric {2}{W}, 2/1 (Secret Lair Drop):
//
//	"Noncreature spells cost {1} more to cast."
//
// Thalia, Guardian of Thraben's tax: a cost increase on every noncreature spell
// any player casts, its own controller's included, for as long as Glowrider is on
// the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aaf825b0-af0f-47a0-8b00-85f0614cef5d",
		Name:         "Glowrider",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsMore(1, "Noncreature spells cost {1} more to cast.", effects.NoncreatureSpell()),
		},
	})
}
