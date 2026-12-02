package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Battle Strain — Enchantment {1}{R} (Odyssey, S82 gap batch d010, #5613):
//
//	"Whenever a creature blocks, this enchantment deals 1 damage to that
//	 creature's controller."
//
// One trigger per creature that blocks; the damage goes to the blocking
// creature's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c4d49ecc-8650-4e91-9a39-a4a25213a5f7",
		Name:         "Battle Strain",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, effects.AnyPlayer, "Battle Strain — 1 damage to that creature's controller", effects.OldD010BattleStrainPing),
		},
	})
}
